package repository

import (
	"time"

	"gorm.io/gorm"

	gormrepo "watch_tower/repository/gorm"
	"watch_tower/repository/steam"
)

type Repositories struct {
	Server        gormrepo.ServerRepository
	StatusMessage gormrepo.StatusMessageRepository
	ServerInfo    steam.ServerInfoRepository
}

func New(db *gorm.DB, queryTimeout time.Duration) *Repositories {
	return &Repositories{
		Server:        gormrepo.NewServerRepository(db),
		StatusMessage: gormrepo.NewStatusMessageRepository(db),
		ServerInfo:    steam.NewServerInfoRepository(queryTimeout),
	}
}
