package model

import "time"

type ServerInfo struct {
	Online     bool
	Name       string
	Map        string
	Gamemode   string
	Players    int
	MaxPlayers int
	Bots       int  // included in Players
	Password   bool // "Visibility" field of A2S_INFO
	VAC        bool
	Version    string
	Tags       []string
	Latency    time.Duration
	QueriedAt  time.Time
}
