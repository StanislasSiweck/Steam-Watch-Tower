package bot

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"

	"watch_tower/pkg/model"
	"watch_tower/pkg/reply"
	"watch_tower/pkg/utils"
	"watch_tower/pkg/vars"
)

// handlePlayersSelect replies ephemerally (visible only to the user) with the player list
// of the server picked in the "View players" menu. The A2S_PLAYER query is only made at that point.
func (b *Bot) handlePlayersSelect(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	values := i.MessageComponentData().Values
	if len(values) == 0 {
		return
	}
	id, err := strconv.ParseUint(values[0], 10, 64)
	if err != nil {
		return
	}

	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})
	if err != nil {
		log.Printf("bot: acknowledge players menu (guild %s): %v", i.GuildID, err)
		return
	}

	embed := b.playersList(ctx, i.GuildID, uint(id))
	edit := &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}}
	if _, err := s.InteractionResponseEdit(i.Interaction, edit); err != nil {
		log.Printf("bot: reply to players menu (guild %s): %v", i.GuildID, err)
	}
}

// playersList queries the server and builds the player list embed, sorted by connection time.
func (b *Bot) playersList(ctx context.Context, guildID string, id uint) *discordgo.MessageEmbed {
	server, err := b.repos.Server.Get(ctx, guildID, id)
	if err != nil {
		log.Printf("bot: get server %d (guild %s): %v", id, guildID, err)
		return reply.Failure("Failed to read the server.")
	}
	if server == nil {
		return reply.Notice("This server is no longer monitored.")
	}

	players, err := b.repos.ServerInfo.GetPlayers(server.Host, server.Port)
	if err != nil {
		return reply.Failure("`%s` is not responding.", server.Address())
	}

	title := server.Address()
	if info, err := b.repos.ServerInfo.GetInfo(server.Host, server.Port); err == nil && info.Name != "" {
		title = info.Name
	}

	if len(players) == 0 {
		return reply.Notice("No players connected on **%s**.", title)
	}

	slices.SortFunc(players, func(a, b model.Player) int { return cmp.Compare(b.Duration, a.Duration) })

	embed := reply.Embed(vars.ColorInfo, "%s", playerLines(players))
	embed.Title = utils.Truncate(fmt.Sprintf("👥 %d player(s) · %s", len(players), title), vars.MaxFieldName)
	embed.Footer = &discordgo.MessageEmbedFooter{Text: server.Address()}
	return embed
}

// playerLines formats one line per player, stopping before the embed character limit.
func playerLines(players []model.Player) string {
	var sb strings.Builder
	for n, p := range players {
		name := p.Name
		if name == "" {
			name = "*(connecting)*"
		}
		line := fmt.Sprintf("`%2d.` %s · ⏱️ %s", n+1, name, utils.FormatDuration(p.Duration))
		if p.Score != 0 {
			line += fmt.Sprintf(" · %d pts", p.Score)
		}
		line += "\n"

		if utf8.RuneCountInString(sb.String()+line) > vars.PlayersListChars-30 {
			_, _ = fmt.Fprintf(&sb, "*… and %d more*", len(players)-n)
			break
		}
		sb.WriteString(line)
	}
	return sb.String()
}
