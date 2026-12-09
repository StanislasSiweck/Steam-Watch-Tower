package monitor

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"watch_tower/pkg/model"
	"watch_tower/pkg/utils"
	"watch_tower/pkg/vars"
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

// text formats a server ("**name**\ndetails") in at most limit characters.
func (e *Entry) text(limit int) string {
	name, value := e.Field()
	name = utils.Truncate(name, min(vars.MaxFieldName, limit/3))
	value = utils.Truncate(value, limit-utf8.RuneCountInString(name)-5) // "**" + "**\n"
	return "**" + name + "**\n" + value
}
