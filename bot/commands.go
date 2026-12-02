package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"

	"github.com/bwmarrin/discordgo"

	"watch_tower/monitor"
	"watch_tower/pkg/model"
	"watch_tower/pkg/reply"
	"watch_tower/pkg/utils"
	"watch_tower/pkg/vars"
	gormrepo "watch_tower/repository/gorm"
)

func (b *Bot) handleServerCommand(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ApplicationCommandData()
	if data.Name != "server" || len(data.Options) == 0 {
		return
	}

	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})
	if err != nil {
		log.Printf("bot: deferred response: %v", err)
		return
	}

	sub := data.Options[0]
	options := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(sub.Options))
	for _, o := range sub.Options {
		options[o.Name] = o
	}

	var embed *discordgo.MessageEmbed
	switch sub.Name {
	case "add":
		embed = b.addServer(ctx, i, options)
	case "remove":
		embed = b.removeServer(ctx, i, options)
	case "channel":
		embed = b.setStatusChannel(ctx, s, i, options["channel"].ChannelValue(nil).ID)
	default:
		embed = reply.Failure("Unknown subcommand.")
	}

	edit := &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}}
	if _, err := s.InteractionResponseEdit(i.Interaction, edit); err != nil {
		log.Printf("bot: reply to /server %s: %v", sub.Name, err)
	}
}

func (b *Bot) addServer(ctx context.Context, i *discordgo.InteractionCreate, options map[string]*discordgo.ApplicationCommandInteractionDataOption) *discordgo.MessageEmbed {
	host, port, err := parseAddress(options)
	if err != nil {
		return reply.Failure("%s", err)
	}
	if i.Member == nil || i.Member.User == nil {
		return reply.Failure("Member not found")
	}

	server := &model.Server{GuildID: i.GuildID, Host: host, Port: port, AddedBy: i.Member.User.ID}
	err = b.repos.Server.Create(ctx, server)
	if errors.Is(err, gormrepo.ErrServerExists) {
		return reply.Notice("`%s` is already monitored.", server.Address())
	}
	if err != nil {
		log.Printf("bot: add %s: %v", server.Address(), err)
		return reply.Failure("Failed to save the server.")
	}

	entry := monitor.Entry{Server: *server}
	if info, err := b.repos.ServerInfo.GetInfo(host, port); err == nil {
		entry.Info = *info
	}
	name, value := entry.Field()

	embed := reply.Success("Server added to monitoring.")
	embed.Fields = []*discordgo.MessageEmbedField{{
		Name:  utils.Truncate(name, vars.MaxFieldName),
		Value: utils.Truncate(value, vars.MaxFieldValue),
	}}

	if msg, err := b.repos.StatusMessage.Get(ctx, i.GuildID); err == nil && msg == nil {
		reply.WithHint(embed, "Tip: use /server channel to choose where the status is displayed.")
	}
	return embed
}

func (b *Bot) removeServer(ctx context.Context, i *discordgo.InteractionCreate, options map[string]*discordgo.ApplicationCommandInteractionDataOption) *discordgo.MessageEmbed {
	host, port, err := parseAddress(options)
	if err != nil {
		return reply.Failure("%s", err)
	}
	addr := model.Server{Host: host, Port: port}.Address()

	deleted, err := b.repos.Server.Delete(ctx, i.GuildID, host, port)
	if err != nil {
		log.Printf("bot: remove %s: %v", addr, err)
		return reply.Failure("Failed to remove the server.")
	}
	if !deleted {
		return reply.Notice("`%s` is not monitored.", addr)
	}
	return reply.WithHint(reply.Success("`%s` removed from monitoring.", addr), "It will disappear from the status at the next refresh.")
}

func parseAddress(options map[string]*discordgo.ApplicationCommandInteractionDataOption) (string, uint16, error) {
	host := options["host"].StringValue()
	port := vars.DefaultPort

	if h, p, err := net.SplitHostPort(host); err == nil {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return "", 0, fmt.Errorf("invalid port: `%s`", p)
		}
		host, port = h, n
	}
	if opt, ok := options["port"]; ok {
		port = int(opt.IntValue())
	}

	return host, uint16(port), nil
}
