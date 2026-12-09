package bot

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/bwmarrin/discordgo"

	"watch_tower/config"
	"watch_tower/monitor"
	"watch_tower/pkg/vars"
	"watch_tower/repository"
)

//go:generate go tool mockgen -source=bot.go -destination=mocks/discord.go -package=mocks

// Discord is the part of *discordgo.Session used by the bot.
type Discord interface {
	AddHandler(handler any) func()
	Application(appID string) (*discordgo.Application, error)
	InteractionRespond(interaction *discordgo.Interaction, resp *discordgo.InteractionResponse, options ...discordgo.RequestOption) error
	InteractionResponseEdit(interaction *discordgo.Interaction, newresp *discordgo.WebhookEdit, options ...discordgo.RequestOption) (*discordgo.Message, error)
	ChannelMessage(channelID, messageID string, options ...discordgo.RequestOption) (*discordgo.Message, error)
	ChannelMessageSendComplex(channelID string, data *discordgo.MessageSend, options ...discordgo.RequestOption) (*discordgo.Message, error)
	ChannelMessageEditComplex(m *discordgo.MessageEdit, options ...discordgo.RequestOption) (*discordgo.Message, error)
	ChannelMessageDelete(channelID, messageID string, options ...discordgo.RequestOption) error
	ApplicationCommandBulkOverwrite(appID string, guildID string, commands []*discordgo.ApplicationCommand, options ...discordgo.RequestOption) (createdCommands []*discordgo.ApplicationCommand, err error)
	Open() error
	Close() error
}

type Bot struct {
	discord Discord
	cfg     *config.Config
	repos   *repository.Repositories
	monitor monitor.Monitor

	guildLocks sync.Map // guildID -> *sync.Mutex: serializes edits of the status message
}

// New builds the bot on a Discord session (not connected yet) and registers its event handlers.
func New(cfg *config.Config, repos *repository.Repositories, moni monitor.Monitor, discord Discord) *Bot {
	b := &Bot{
		discord: discord,
		cfg:     cfg,
		repos:   repos,
		monitor: moni,
	}
	discord.AddHandler(b.onReady)
	discord.AddHandler(b.onInteraction)
	return b
}

func (b *Bot) Open() error {
	if err := b.discord.Open(); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	app, err := b.discord.Application("@me")
	if err != nil {
		return fmt.Errorf("get application: %w", err)
	}
	// Empty DiscordGuildID = global registration.
	if _, err := b.discord.ApplicationCommandBulkOverwrite(app.ID, b.cfg.DiscordGuildID, vars.Commands); err != nil {
		return fmt.Errorf("register commands: %w", err)
	}
	return nil
}

func (b *Bot) Close() error {
	return b.discord.Close()
}

// Refresh updates the status message of every guild, querying only
// the servers of the displayed page. This is the method called by the cron.
func (b *Bot) Refresh(ctx context.Context) {
	msgs, err := b.repos.StatusMessage.ListAll(ctx)
	if err != nil {
		log.Printf("bot: list status messages: %v", err)
		return
	}

	sem := make(chan struct{}, vars.MaxConcurrentGuilds)
	var wg sync.WaitGroup
	for _, msg := range msgs {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			b.updateStatusMessage(ctx, msg.GuildID)
		})
	}
	wg.Wait()
}

func (b *Bot) onReady(_ *discordgo.Session, r *discordgo.Ready) {
	log.Printf("bot: logged in as %s (%d guild(s))", r.User.String(), len(r.Guilds))
}

func (b *Bot) onInteraction(_ *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.GuildID == "" {
		return // the bot only works inside a guild
	}

	ctx, cancel := context.WithTimeout(context.Background(), vars.InteractionTimeout)
	defer cancel()

	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		b.handleServerCommand(ctx, i)
	case discordgo.InteractionMessageComponent:
		if i.MessageComponentData().CustomID == vars.PlayersSelectID {
			b.handlePlayersSelect(ctx, i)
			return
		}
		b.handlePageButton(ctx, i)
	case discordgo.InteractionModalSubmit:
		b.handlePageJumpModal(ctx, i)
	}
}
