package reply

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"watch_tower/pkg/vars"
)

func Success(format string, a ...any) *discordgo.MessageEmbed {
	return Embed(vars.ColorOK, "✅ "+format, a...)
}

func Failure(format string, a ...any) *discordgo.MessageEmbed {
	return Embed(vars.ColorDown, "❌ "+format, a...)
}

func Notice(format string, a ...any) *discordgo.MessageEmbed {
	return Embed(vars.ColorInfo, "ℹ️ "+format, a...)
}

func WithHint(embed *discordgo.MessageEmbed, hint string) *discordgo.MessageEmbed {
	embed.Footer = &discordgo.MessageEmbedFooter{Text: hint}
	return embed
}

func Embed(color int, format string, a ...any) *discordgo.MessageEmbed {
	return &discordgo.MessageEmbed{Description: fmt.Sprintf(format, a...), Color: color}
}
