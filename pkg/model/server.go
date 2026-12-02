// Package model holds the persisted entities and the domain structures.
package model

import (
	"net"
	"strconv"
	"time"
)

type Server struct {
	ID        uint   `gorm:"primaryKey"`
	GuildID   string `gorm:"size:20;not null;uniqueIndex:idx_guild_host_port,priority:1"`
	Host      string `gorm:"size:255;not null;uniqueIndex:idx_guild_host_port,priority:2"`
	Port      uint16 `gorm:"not null;uniqueIndex:idx_guild_host_port,priority:3"`
	AddedBy   string `gorm:"size:20"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (s Server) Address() string {
	return net.JoinHostPort(s.Host, strconv.Itoa(int(s.Port)))
}
