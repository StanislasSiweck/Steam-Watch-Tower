package bot

import "github.com/bwmarrin/discordgo"

func NewSession(token string) *discordgo.Session {
	// I don't know why but New don't use err
	session, _ := discordgo.New("Bot " + token)

	// Slash commands and buttons only need the Guilds intent.
	session.Identify.Intents = discordgo.IntentsGuilds
	return session
}
