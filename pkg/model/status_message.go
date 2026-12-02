package model

import "time"

type StatusMessage struct {
	GuildID   string `gorm:"primaryKey;size:20"`
	ChannelID string `gorm:"size:20;not null"`
	MessageID string `gorm:"size:20;not null"`
	Offset    int    `gorm:"not null"`
	UpdatedAt time.Time
}
