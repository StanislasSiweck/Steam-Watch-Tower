package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"

	"github.com/bwmarrin/discordgo"

	"watch_tower/pkg/model"
	"watch_tower/pkg/reply"
	"watch_tower/pkg/utils"
	"watch_tower/pkg/vars"
)

func (b *Bot) handlePageButton(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.MessageComponentData().CustomID {
	case vars.PrevButtonID:
		b.changePage(ctx, s, i, pageTarget{relative: true, pages: -1})
	case vars.NextButtonID:
		b.changePage(ctx, s, i, pageTarget{relative: true, pages: 1})
	case vars.PageJumpButtonID:
		b.openPageJumpModal(ctx, s, i)
	}
}

func (b *Bot) updateStatusMessage(ctx context.Context, guildID string) {
	lock := b.guildLock(guildID)
	lock.Lock()
	defer lock.Unlock()

	msg, err := b.repos.StatusMessage.Get(ctx, guildID)
	if err != nil || msg == nil {
		return
	}

	components, _, err := b.renderGuild(ctx, guildID, msg.Offset)
	if err != nil {
		log.Printf("bot: render status (guild %s): %v", guildID, err)
		return
	}

	err = b.editStatusMessage(ctx, msg, components)
	switch {
	case err == nil:
	case utils.IsDiscordError(err, discordgo.ErrCodeUnknownMessage):
		log.Printf("bot: status message deleted (guild %s), publishing a new one", guildID)
		if _, err := b.publishStatusMessage(ctx, guildID, msg.ChannelID, msg.Offset); err != nil {
			log.Printf("bot: republish status (guild %s): %v", guildID, err)
		}
	case utils.IsDiscordError(err, discordgo.ErrCodeUnknownChannel):
		log.Printf("bot: status channel not found (guild %s), reference deleted", guildID)
		if err := b.repos.StatusMessage.Delete(ctx, guildID); err != nil {
			log.Printf("bot: delete reference (guild %s): %v", guildID, err)
		}
	case b.isLegacyEmbedMessage(ctx, msg):
		log.Printf("bot: legacy embed status message (guild %s), publishing a new one", guildID)
		if _, err := b.publishStatusMessage(ctx, guildID, msg.ChannelID, msg.Offset); err != nil {
			log.Printf("bot: republish status (guild %s): %v", guildID, err)
			return
		}
		_ = b.session.ChannelMessageDelete(msg.ChannelID, msg.MessageID, discordgo.WithContext(ctx))
	default:
		log.Printf("bot: edit status (guild %s): %v", guildID, err)
	}
}

// handlePageJumpModal displays the page entered in the "Go to page" modal.
func (b *Bot) handlePageJumpModal(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ModalSubmitData()
	if data.CustomID != vars.PageJumpModalID {
		return
	}

	page, err := strconv.Atoi(strings.TrimSpace(modalValue(data, vars.PageJumpInputID)))
	if err != nil || page < 1 {
		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Embeds: []*discordgo.MessageEmbed{reply.Failure("Invalid page number: enter a number starting from 1.")},
				Flags:  discordgo.MessageFlagsEphemeral,
			},
		})
		if err != nil {
			log.Printf("bot: reply to page modal (guild %s): %v", i.GuildID, err)
		}
		return
	}

	b.changePage(ctx, s, i, pageTarget{pages: page})
}

func (b *Bot) setStatusChannel(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, channelID string) *discordgo.MessageEmbed {
	lock := b.guildLock(i.GuildID)
	lock.Lock()
	defer lock.Unlock()

	previous, err := b.repos.StatusMessage.Get(ctx, i.GuildID)
	if err != nil {
		log.Printf("bot: get status (guild %s): %v", i.GuildID, err)
		return reply.Failure("Failed to read the configuration.")
	}

	msg, err := b.publishStatusMessage(ctx, i.GuildID, channelID, 0)
	if err != nil {
		log.Printf("bot: publish status (guild %s): %v", i.GuildID, err)
		var restErr *discordgo.RESTError
		if errors.As(err, &restErr) {
			return reply.WithHint(reply.Failure("Cannot post in <#%s>.", channelID),
				"Check my permissions: view channel, send messages, embed links.")
		}
		return reply.Failure("Failed to prepare the status.")
	}

	if previous != nil && previous.MessageID != msg.MessageID {
		_ = s.ChannelMessageDelete(previous.ChannelID, previous.MessageID, discordgo.WithContext(ctx))
	}
	return reply.Success("The server status is now displayed in <#%s>.", channelID)
}

// editStatusMessage replaces the content of the status message. Always goes through MessageEdit.
func (b *Bot) editStatusMessage(ctx context.Context, msg *model.StatusMessage, components []discordgo.MessageComponent) error {
	edit := discordgo.NewMessageEdit(msg.ChannelID, msg.MessageID)
	edit.Components = &components
	edit.Flags = discordgo.MessageFlagsIsComponentsV2

	_, err := b.session.ChannelMessageEditComplex(edit, discordgo.WithContext(ctx))
	return err
}

// isLegacyEmbedMessage reports whether the status message still exists without the Components V2 flag.
func (b *Bot) isLegacyEmbedMessage(ctx context.Context, msg *model.StatusMessage) bool {
	m, err := b.session.ChannelMessage(msg.ChannelID, msg.MessageID, discordgo.WithContext(ctx))
	return err == nil && m.Flags&discordgo.MessageFlagsIsComponentsV2 == 0
}

func (b *Bot) publishStatusMessage(ctx context.Context, guildID, channelID string, offset int) (*model.StatusMessage, error) {
	components, offset, err := b.renderGuild(ctx, guildID, offset)
	if err != nil {
		return nil, fmt.Errorf("render status: %w", err)
	}

	sent, err := b.session.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
		Components: components,
		Flags:      discordgo.MessageFlagsIsComponentsV2,
	}, discordgo.WithContext(ctx))
	if err != nil {
		return nil, err
	}

	msg := &model.StatusMessage{GuildID: guildID, ChannelID: channelID, MessageID: sent.ID, Offset: offset}
	if err := b.repos.StatusMessage.Upsert(ctx, msg); err != nil {
		return nil, fmt.Errorf("save message: %w", err)
	}
	return msg, nil
}

// openPageJumpModal opens the "Go to page" modal ("2/4" button).
func (b *Bot) openPageJumpModal(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) {
	label := "Page number"
	if total, err := b.repos.Server.CountByGuild(ctx, i.GuildID); err == nil {
		label = fmt.Sprintf("Page number (1 to %d)", max(1, (total+b.cfg.PageLimit-1)/b.cfg.PageLimit))
	}

	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: vars.PageJumpModalID,
			Title:    "Go to page",
			Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.TextInput{
					CustomID:    vars.PageJumpInputID,
					Label:       label,
					Style:       discordgo.TextInputShort,
					Placeholder: "e.g. 3",
					Required:    true,
					MaxLength:   5,
				},
			}}},
		},
	})
	if err != nil {
		log.Printf("bot: open page modal (guild %s): %v", i.GuildID, err)
	}
}

// modalValue returns the value of the customID field of a submitted modal.
func modalValue(data discordgo.ModalSubmitInteractionData, customID string) string {
	for _, c := range data.Components {
		row, ok := c.(*discordgo.ActionsRow)
		if !ok {
			continue
		}
		for _, rc := range row.Components {
			if input, ok := rc.(*discordgo.TextInput); ok && input.CustomID == customID {
				return input.Value
			}
		}
	}
	return ""
}

// changePage displays the target page of the status message.
func (b *Bot) changePage(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, target pageTarget) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	})
	if err != nil {
		log.Printf("bot: acknowledge click (guild %s): %v", i.GuildID, err)
		return
	}

	lock := b.guildLock(i.GuildID)
	lock.Lock()
	defer lock.Unlock()

	msg, err := b.repos.StatusMessage.Get(ctx, i.GuildID)
	if err != nil {
		log.Printf("bot: get status (guild %s): %v", i.GuildID, err)
		return
	}
	if msg == nil || msg.MessageID != i.Message.ID {
		return
	}
	components, offset, err := b.renderGuild(ctx, i.GuildID, target.offset(msg.Offset, b.cfg.PageLimit))
	if err != nil {
		log.Printf("bot: render page (guild %s): %v", i.GuildID, err)
		return
	}

	if err := b.editStatusMessage(ctx, msg, components); err != nil {
		log.Printf("bot: change page (guild %s): %v", i.GuildID, err)
		return
	}

	if err := b.repos.StatusMessage.SetOffset(ctx, i.GuildID, offset); err != nil {
		log.Printf("bot: save offset (guild %s): %v", i.GuildID, err)
	}
}

// renderGuild queries only the servers [offset, offset+limit) then builds the message.
func (b *Bot) renderGuild(ctx context.Context, guildID string, offset int) ([]discordgo.MessageComponent, int, error) {
	p, err := b.monitor.GuildPage(ctx, guildID, offset, b.cfg.PageLimit)
	if err != nil {
		return nil, 0, err
	}
	return p.RenderStatus(b.cfg.ConnectURL), p.Offset, nil
}

// guildLock returns the mutex of a guild.
func (b *Bot) guildLock(guildID string) *sync.Mutex {
	lock, _ := b.guildLocks.LoadOrStore(guildID, &sync.Mutex{})
	return lock.(*sync.Mutex)
}

// pageTarget describes the page to display:
//   - relative: number of pages to move from the page stored in the DB (-1 = ◀, 1 = ▶);
//   - absolute: page number, starting at 1 ("Go to page" modal).
type pageTarget struct {
	relative bool
	pages    int
}

func (t pageTarget) offset(current, limit int) int {
	if t.relative {
		return current + t.pages*limit
	}
	return (t.pages - 1) * limit
}
