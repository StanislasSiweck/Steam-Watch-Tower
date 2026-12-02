package monitor

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"

	"watch_tower/pkg/model"
	"watch_tower/pkg/utils"
	"watch_tower/pkg/vars"
	gormrepo "watch_tower/repository/gorm"
	"watch_tower/repository/steam"
)

type Entry struct {
	Server model.Server
	Info   model.ServerInfo
}

type Entries []Entry

func (entries Entries) StatusColor() int {
	if len(entries) == 0 {
		return vars.ColorEmpty
	}
	online := 0
	for _, e := range entries {
		if e.Info.Online {
			online++
		}
	}
	switch online {
	case len(entries):
		return vars.ColorOK
	case 0:
		return vars.ColorDown
	default:
		return vars.ColorWarning
	}
}

func (e *Entry) Field() (name, value string) {
	addr := "`" + e.Server.Address() + "`"
	if !e.Info.Online {
		return "🔴 " + e.Server.Address(), addr + " · offline"
	}

	info := e.Info

	title := info.Name
	if title == "" {
		title = e.Server.Address()
	}
	if info.Password {
		title = "🔒 " + title
	}
	full := info.MaxPlayers > 0 && info.Players >= info.MaxPlayers
	if full {
		title = "🟠 " + title
	} else {
		title = "🟢 " + title
	}

	players := "👥 " + strconv.Itoa(info.Players-info.Bots) + "/" + strconv.Itoa(info.MaxPlayers)
	if full {
		players += " · full"
	}
	parts := []string{addr, players}
	if info.Bots > 0 {
		parts = append(parts, fmt.Sprintf("🤖 %d", info.Bots))
	}
	if info.Map != "" {
		parts = append(parts, "🗺️ "+info.Map)
	}
	if info.Gamemode != "" {
		parts = append(parts, "🎮 "+info.Gamemode)
	}
	parts = append(parts, fmt.Sprintf("📶 %d ms", info.Latency.Milliseconds()))
	value = strings.Join(parts, " · ")

	// Secondary line in small grey text: technical details.
	var extras []string
	if info.VAC {
		extras = append(extras, "🛡️ VAC")
	}
	if info.Version != "" {
		extras = append(extras, "v"+info.Version)
	}
	if len(info.Tags) > 0 {
		extras = append(extras, "🏷️ "+strings.Join(info.Tags, ", "))
	}
	if len(extras) > 0 {
		value += "\n-# " + strings.Join(extras, " · ")
	}

	return title, value
}

type Page struct {
	Entries     Entries
	Offset      int
	Limit       int
	Total       int
	RefreshedAt time.Time
}

func (p *Page) PageNumber() int { return p.Offset/p.Limit + 1 }

func (p *Page) PageCount() int { return max(1, (p.Total+p.Limit-1)/p.Limit) }

func (p *Page) Header() string {
	if p.Total == 0 {
		return "## 📡 Steam Watch Tower\nNo servers monitored. Add one with `/server add`."
	}
	return fmt.Sprintf("## 📡 Steam Watch Tower — %d servers", p.Total)
}

// RenderStatus builds the status message (Components V2).
func (p *Page) RenderStatus(connectURL string) []discordgo.MessageComponent {
	header := p.Header()
	footer := fmt.Sprintf("-# Updated <t:%d:R> · Page %d/%d", p.RefreshedAt.Unix(), p.PageNumber(), p.PageCount())

	components := []discordgo.MessageComponent{discordgo.TextDisplay{Content: header}}
	if len(p.Entries) > 0 {
		budget := vars.TextCharBudget - utf8.RuneCountInString(header+footer)
		if connectURL != "" {
			// No separator under the title: 10 servers × 3 components must fit in the 40 allowed.
			components = append(components, p.entrySections(budget, connectURL)...)
		} else {
			components = append(components, separator(), discordgo.TextDisplay{Content: p.entriesText(budget)})
		}
	}
	if menu, ok := p.playersSelect(); ok {
		components = append(components, menu)
	}
	if buttons, ok := p.pageButtons(); ok {
		components = append(components, buttons)
	}
	components = append(components, separator(), discordgo.TextDisplay{Content: footer})

	color := p.Entries.StatusColor()
	return []discordgo.MessageComponent{discordgo.Container{AccentColor: &color, Components: components}}
}

// entriesText groups the servers into a single text (one component, whatever the page size)
// by splitting budget characters between them.
func (p *Page) entriesText(budget int) string {
	perEntry := budget/len(p.Entries) - 2 // "\n\n" between two servers

	blocks := make([]string, 0, len(p.Entries))
	for _, e := range p.Entries {
		blocks = append(blocks, e.text(perEntry))
	}
	return strings.Join(blocks, "\n\n")
}

// entrySections returns one Section per server: its text, with the "Connect" button on the right
// (disabled if the server is offline).
func (p *Page) entrySections(budget int, connectURL string) []discordgo.MessageComponent {
	perEntry := budget / len(p.Entries)

	sections := make([]discordgo.MessageComponent, 0, len(p.Entries))
	for _, e := range p.Entries {
		sections = append(sections, discordgo.Section{
			Components: []discordgo.MessageComponent{discordgo.TextDisplay{Content: e.text(perEntry)}},
			Accessory: discordgo.Button{
				Label:    "Connect",
				Style:    discordgo.LinkButton,
				URL:      strings.ReplaceAll(connectURL, vars.ConnectAddrPlaceholder, url.QueryEscape(e.Server.Address())),
				Disabled: !e.Info.Online,
			},
		})
	}
	return sections
}

// text formats a server ("**name**\ndetails") in at most limit characters.
func (e *Entry) text(limit int) string {
	name, value := e.Field()
	name = utils.Truncate(name, min(vars.MaxFieldName, limit/3))
	value = utils.Truncate(value, limit-utf8.RuneCountInString(name)-5) // "**" + "**\n"
	return "**" + name + "**\n" + value
}

// playersSelect returns the "View players" menu listing the servers of the page (at most 25: PAGE_LIMIT limit),
// or false if the page is empty. A single component, whatever the number of servers.
func (p *Page) playersSelect() (discordgo.ActionsRow, bool) {
	if len(p.Entries) == 0 {
		return discordgo.ActionsRow{}, false
	}

	options := make([]discordgo.SelectMenuOption, 0, len(p.Entries))
	for _, e := range p.Entries {
		label, status, emoji := e.Server.Address(), "offline", "🔴"
		if e.Info.Online {
			if e.Info.Name != "" {
				label = e.Info.Name
			}
			status = fmt.Sprintf("%s · 👥 %d/%d", e.Server.Address(), e.Info.Players-e.Info.Bots, e.Info.MaxPlayers)
			emoji = "🟢"
		}
		options = append(options, discordgo.SelectMenuOption{
			Label:       utils.Truncate(label, vars.MaxSelectLabel),
			Value:       strconv.FormatUint(uint64(e.Server.ID), 10),
			Description: utils.Truncate(status, vars.MaxSelectLabel),
			Emoji:       &discordgo.ComponentEmoji{Name: emoji},
		})
	}

	return discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.SelectMenu{
			MenuType:    discordgo.StringSelectMenu,
			CustomID:    vars.PlayersSelectID,
			Placeholder: "👥 View the players of a server…",
			Options:     options,
		},
	}}, true
}

func separator() discordgo.Separator {
	divider := true
	return discordgo.Separator{Divider: &divider}
}

// pageButtons returns the ◀ x/y ▶ row, or false if everything fits on one page.
func (p *Page) pageButtons() (discordgo.ActionsRow, bool) {
	if p.Total <= p.Limit {
		return discordgo.ActionsRow{}, false
	}
	return discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{
			Label:    "◀",
			Style:    discordgo.SecondaryButton,
			CustomID: vars.PrevButtonID,
			Disabled: p.Offset == 0,
		},
		discordgo.Button{
			Label:    fmt.Sprintf("%d/%d", p.PageNumber(), p.PageCount()),
			Style:    discordgo.SecondaryButton,
			CustomID: vars.PageJumpButtonID, // opens the "Go to page" modal
		},
		discordgo.Button{
			Label:    "▶",
			Style:    discordgo.SecondaryButton,
			CustomID: vars.NextButtonID,
			Disabled: p.Offset+p.Limit >= p.Total,
		},
	}}, true
}

type Monitor struct {
	servers    gormrepo.ServerRepository
	serverInfo steam.ServerInfoRepository
	timeout    time.Duration
}

func New(servers gormrepo.ServerRepository, serverInfo steam.ServerInfoRepository, timeout time.Duration) *Monitor {
	return &Monitor{
		servers:    servers,
		serverInfo: serverInfo,
		timeout:    timeout,
	}
}

// GuildPage reads from the DB only the limit servers starting at offset and queries only those.
func (m *Monitor) GuildPage(ctx context.Context, guildID string, offset, limit int) (*Page, error) {
	total, err := m.servers.CountByGuild(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("count servers: %w", err)
	}

	offset = max(min(offset, total-1), 0)
	offset = offset - offset%limit

	servers, err := m.servers.ListPage(ctx, guildID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("list servers: %w", err)
	}

	return &Page{
		Entries:     m.queryAll(servers),
		Offset:      offset,
		Limit:       limit,
		Total:       total,
		RefreshedAt: time.Now(),
	}, nil
}

// queryAll queries the servers in parallel (at most vars.MaxConcurrentQueries at a time)
func (m *Monitor) queryAll(servers []model.Server) Entries {
	entries := make(Entries, len(servers))
	sem := make(chan struct{}, vars.MaxConcurrentQueries)

	var wg sync.WaitGroup
	for i, server := range servers {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			entries[i] = m.query(server)
		})
	}
	wg.Wait()

	return entries
}

func (m *Monitor) query(server model.Server) Entry {
	info, err := m.serverInfo.GetInfo(server.Host, server.Port)
	if err != nil {
		return Entry{Server: server, Info: model.ServerInfo{Online: false, QueriedAt: time.Now()}}
	}
	return Entry{Server: server, Info: *info}
}
