package model

import "time"

type Player struct {
	Name     string // empty while the player is still connecting
	Score    int
	Duration time.Duration
}
