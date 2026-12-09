package vars

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
)

// Version and Commit identify the build.
var (
	Version = "dev"
	Commit  = "unknown"
)

const (
	// InteractionTimeout bounds the handling of a command or a click.
	InteractionTimeout = 15 * time.Second

	// MaxConcurrentGuilds limits the number of guilds refreshed in parallel.
	// Each guild already queries its page in parallel in the monitor.
	MaxConcurrentGuilds = 5

	// MaxConcurrentQueries limits the number of simultaneous A2S queries for a page.
	MaxConcurrentQueries = 10

	// A2SPlayerAttempts: number of A2S_PLAYER attempts for servers that send several challenges.
	A2SPlayerAttempts = 3

	// MaxPageLimit is the maximum value of PAGE_LIMIT (Discord: 25 options per select menu).
	MaxPageLimit = 25

	// MaxPageLimitWithConnect is the maximum value of PAGE_LIMIT with the "Connect" buttons (CONNECT_URL):
	// each server costs 3 components (Section + text + button), Discord allows 40 per message.
	MaxPageLimitWithConnect = 10
)

// ConnectAddrPlaceholder is replaced with "host:port" (encoded) in CONNECT_URL.
const ConnectAddrPlaceholder = "{addr}"

const DefaultPort = 27015

// TestMySQLDSN is the database of the gorm repository integration tests (created by database/testdata/setup_test_db.sql).
const TestMySQLDSN = "watch_tower_test:watch_tower_test@tcp(127.0.0.1:3306)/watch_tower_test?charset=utf8mb4&parseTime=True&loc=Local"

const (
	PrevButtonID     = "wt:prev"       // ◀ button: previous page (offset read from the DB)
	NextButtonID     = "wt:next"       // ▶ button: next page (offset read from the DB)
	PageJumpButtonID = "wt:page"       // "2/4" button: opens the "Go to page" modal
	PageJumpModalID  = "wt:page_modal" // "Go to page" modal
	PageJumpInputID  = "page"          // page number field of the modal

	PlayersSelectID  = "wt:players" // "View players" menu: value = server ID
	MaxSelectLabel   = 100          // Discord limit: label and description of a menu option
	PlayersListChars = 4000         // Discord limit: 4096 characters of embed description (margin included)

	TextCharBudget = 3900 // Discord limit: 4000 text characters per Components V2 message (margin included)
	MaxFieldName   = 100  // Discord limit: 256
	MaxFieldValue  = 1024 // Discord limit: 1024

	ColorOK      = 0x2ECC71 // all online
	ColorWarning = 0xF39C12 // some offline
	ColorDown    = 0xE74C3C // all offline
	ColorEmpty   = 0x95A5A6 // no servers
	ColorInfo    = 0x3498DB // informative reply (nothing changed)
)

var (
	manageGuild int64 = discordgo.PermissionManageGuild
	minPort           = 1.0
	hostMinLen        = 1
	hostOption        = &discordgo.ApplicationCommandOption{
		Type:        discordgo.ApplicationCommandOptionString,
		Name:        "host",
		Description: "IP or domain name (host:port accepted)",
		Required:    true,
		MinLength:   &hostMinLen,
		MaxLength:   261, // 255 (FQDN) + ":" + 5 (port)
	}
	portOption = &discordgo.ApplicationCommandOption{
		Type:        discordgo.ApplicationCommandOptionInteger,
		Name:        "port",
		Description: fmt.Sprintf("Server port (default: %d)", DefaultPort),
		MinValue:    &minPort,
		MaxValue:    65535,
	}
)

// Commands is the list of slash commands registered at startup.
var Commands = []*discordgo.ApplicationCommand{{
	Name:                     "server",
	Description:              "Manage the monitored servers",
	DefaultMemberPermissions: &manageGuild,
	Contexts:                 &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild},
	Options: []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionSubCommand,
			Name:        "add",
			Description: "Add a server to monitor",
			Options:     []*discordgo.ApplicationCommandOption{hostOption, portOption},
		},
		{
			Type:        discordgo.ApplicationCommandOptionSubCommand,
			Name:        "remove",
			Description: "Remove a monitored server",
			Options:     []*discordgo.ApplicationCommandOption{hostOption, portOption},
		},
		{
			Type:        discordgo.ApplicationCommandOptionSubCommand,
			Name:        "channel",
			Description: "Choose the channel of the status message",
			Options: []*discordgo.ApplicationCommandOption{{
				Type:         discordgo.ApplicationCommandOptionChannel,
				Name:         "channel",
				Description:  "Channel where the server status is posted",
				Required:     true,
				ChannelTypes: []discordgo.ChannelType{discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews},
			}},
		},
	},
}}
