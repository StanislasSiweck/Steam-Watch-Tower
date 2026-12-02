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

type Bot struct {
	session *discordgo.Session
	cfg     *config.Config
	repos   *repository.Repositories
	monitor *monitor.Monitor

	guildLocks sync.Map // guildID -> *sync.Mutex: serializes edits of the status message
}

// New prepares the Discord session (without connecting) and builds the monitor.
func New(cfg *config.Config, repos *repository.Repositories) (*Bot, error) {
	session, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		return nil, err
	}
	// Slash commands and buttons only need the Guilds intent.
	session.Identify.Intents = discordgo.IntentsGuilds

	b := &Bot{
		session: session,
		cfg:     cfg,
		repos:   repos,
		monitor: monitor.New(repos.Server, repos.ServerInfo, cfg.QueryTimeout),
	}
	session.AddHandler(b.onReady)
	session.AddHandler(b.onInteraction)
	return b, nil
}

func (b *Bot) Open() error {
	if err := b.session.Open(); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	// Empty DiscordGuildID = global registration.
	_, err := b.session.ApplicationCommandBulkOverwrite(b.session.State.User.ID, b.cfg.DiscordGuildID, vars.Commands)
	if err != nil {
		return fmt.Errorf("register commands: %w", err)
	}
	return nil
}

func (b *Bot) Close() error {
	return b.session.Close()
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

func (b *Bot) onInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.GuildID == "" {
		return // the bot only works inside a guild
	}

	ctx, cancel := context.WithTimeout(context.Background(), vars.InteractionTimeout)
	defer cancel()

	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		b.handleServerCommand(ctx, s, i)
	case discordgo.InteractionMessageComponent:
		if i.MessageComponentData().CustomID == vars.PlayersSelectID {
			b.handlePlayersSelect(ctx, s, i)
			return
		}
		b.handlePageButton(ctx, s, i)
	case discordgo.InteractionModalSubmit:
		b.handlePageJumpModal(ctx, s, i)
	}
}

// guildLock returns the mutex of a guild.
func (b *Bot) guildLock(guildID string) *sync.Mutex {
	lock, _ := b.guildLocks.LoadOrStore(guildID, &sync.Mutex{})
	return lock.(*sync.Mutex)
}
