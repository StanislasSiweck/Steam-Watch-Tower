package monitor

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"

	"watch_tower/pkg/utils"
	"watch_tower/pkg/vars"
)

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
