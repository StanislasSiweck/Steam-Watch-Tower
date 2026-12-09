package bot

import (
	"errors"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"go.uber.org/mock/gomock"

	botmocks "watch_tower/bot/mocks"
	"watch_tower/config"
	"watch_tower/monitor"
	monitormocks "watch_tower/monitor/mocks"
	"watch_tower/repository"
	repomocks "watch_tower/repository/mocks"
)

const (
	testGuild   = "g1"
	testUser    = "u1"
	testChannel = "c1"
	testMessage = "m1"
)

var errFake = errors.New("fake error")

// testBot is a Bot whose dependencies are all mocks.
type testBot struct {
	*Bot
	serverRepo  *repomocks.MockServerRepository
	statusRepo  *repomocks.MockStatusMessageRepository
	infoRepo    *repomocks.MockServerInfoRepository
	monitorMock *monitormocks.MockMonitor
	discordMock *botmocks.MockDiscord
}

func newTestBot(t *testing.T) *testBot {
	t.Helper()
	ctrl := gomock.NewController(t)
	tb := &testBot{
		serverRepo:  repomocks.NewMockServerRepository(ctrl),
		statusRepo:  repomocks.NewMockStatusMessageRepository(ctrl),
		infoRepo:    repomocks.NewMockServerInfoRepository(ctrl),
		monitorMock: monitormocks.NewMockMonitor(ctrl),
		discordMock: botmocks.NewMockDiscord(ctrl),
	}
	repos := &repository.Repositories{
		Server:        tb.serverRepo,
		StatusMessage: tb.statusRepo,
		ServerInfo:    tb.infoRepo,
	}

	// New registers the ready and interaction handlers.
	tb.discordMock.EXPECT().AddHandler(gomock.Any()).Return(func() {}).Times(2)
	tb.Bot = New(&config.Config{PageLimit: 10}, repos, tb.monitorMock, tb.discordMock)
	return tb
}

// expectPage makes the monitor return an empty page at offset, for a guild of total servers.
func (tb *testBot) expectPage(requested, offset, total int) {
	tb.monitorMock.EXPECT().GuildPage(gomock.Any(), testGuild, requested, 10).
		Return(&monitor.Page{Offset: offset, Limit: 10, Total: total, RefreshedAt: time.Now()}, nil)
}

// captureRespond expects one InteractionRespond and stores its response in *resp.
func (tb *testBot) captureRespond(resp **discordgo.InteractionResponse, err error) {
	tb.discordMock.EXPECT().InteractionRespond(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ *discordgo.Interaction, r *discordgo.InteractionResponse, _ ...discordgo.RequestOption) error {
			*resp = r
			return err
		})
}

// captureEdit expects one InteractionResponseEdit and stores the edited embed in *embed.
func (tb *testBot) captureEdit(embed **discordgo.MessageEmbed) {
	tb.discordMock.EXPECT().InteractionResponseEdit(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ *discordgo.Interaction, e *discordgo.WebhookEdit, _ ...discordgo.RequestOption) (*discordgo.Message, error) {
			*embed = (*e.Embeds)[0]
			return &discordgo.Message{}, nil
		})
}

func restError(code int) error {
	return &discordgo.RESTError{Message: &discordgo.APIErrorMessage{Code: code}}
}

func interaction(typ discordgo.InteractionType, data discordgo.InteractionData) *discordgo.InteractionCreate {
	return &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		Type:    typ,
		GuildID: testGuild,
		Data:    data,
		Member:  &discordgo.Member{User: &discordgo.User{ID: testUser}},
		Message: &discordgo.Message{ID: testMessage},
	}}
}

// serverCommand builds a "/server <sub>" interaction.
func serverCommand(sub string, options ...*discordgo.ApplicationCommandInteractionDataOption) *discordgo.InteractionCreate {
	return interaction(discordgo.InteractionApplicationCommand, discordgo.ApplicationCommandInteractionData{
		Name: "server",
		Options: []*discordgo.ApplicationCommandInteractionDataOption{{
			Name:    sub,
			Type:    discordgo.ApplicationCommandOptionSubCommand,
			Options: options,
		}},
	})
}

func click(customID string, values ...string) *discordgo.InteractionCreate {
	return interaction(discordgo.InteractionMessageComponent, discordgo.MessageComponentInteractionData{
		CustomID: customID,
		Values:   values,
	})
}

func modalSubmit(customID, page string) *discordgo.InteractionCreate {
	return interaction(discordgo.InteractionModalSubmit, discordgo.ModalSubmitInteractionData{
		CustomID: customID,
		Components: []discordgo.MessageComponent{&discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			&discordgo.TextInput{CustomID: "page", Value: page},
		}}},
	})
}

func hostOption(host string) *discordgo.ApplicationCommandInteractionDataOption {
	return &discordgo.ApplicationCommandInteractionDataOption{Name: "host", Type: discordgo.ApplicationCommandOptionString, Value: host}
}

func portOption(port int) *discordgo.ApplicationCommandInteractionDataOption {
	return &discordgo.ApplicationCommandInteractionDataOption{Name: "port", Type: discordgo.ApplicationCommandOptionInteger, Value: float64(port)}
}

func channelOption(id string) *discordgo.ApplicationCommandInteractionDataOption {
	return &discordgo.ApplicationCommandInteractionDataOption{Name: "channel", Type: discordgo.ApplicationCommandOptionChannel, Value: id}
}

// optionMap indexes options by name, like handleServerCommand does.
func optionMap(options ...*discordgo.ApplicationCommandInteractionDataOption) map[string]*discordgo.ApplicationCommandInteractionDataOption {
	m := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
	for _, o := range options {
		m[o.Name] = o
	}
	return m
}
