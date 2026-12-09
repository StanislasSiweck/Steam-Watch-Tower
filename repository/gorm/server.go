package gorm

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"watch_tower/pkg/model"
)

var ErrServerExists = errors.New("server already exists")

//go:generate go tool mockgen -source=server.go -destination=../mocks/server.go -package=mocks

type ServerRepository interface {
	Create(ctx context.Context, server *model.Server) error
	Get(ctx context.Context, guildID string, id uint) (*model.Server, error)
	Delete(ctx context.Context, guildID, host string, port uint16) (bool, error)
	CountByGuild(ctx context.Context, guildID string) (int, error)
	ListPage(ctx context.Context, guildID string, offset, limit int) ([]model.Server, error)
}

type serverRepository struct {
	db *gorm.DB
}

func NewServerRepository(db *gorm.DB) ServerRepository {
	return &serverRepository{db: db}
}

func (r *serverRepository) Create(ctx context.Context, server *model.Server) error {
	err := r.db.WithContext(ctx).Create(server).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrServerExists
	}
	return err
}

func (r *serverRepository) Delete(ctx context.Context, guildID, host string, port uint16) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("guild_id = ? AND host = ? AND port = ?", guildID, host, port).
		Delete(&model.Server{})
	return res.RowsAffected > 0, res.Error
}

func (r *serverRepository) CountByGuild(ctx context.Context, guildID string) (int, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Server{}).Where("guild_id = ?", guildID).Count(&n).Error
	return int(n), err
}

func (r *serverRepository) ListPage(ctx context.Context, guildID string, offset, limit int) ([]model.Server, error) {
	var servers []model.Server
	err := r.db.WithContext(ctx).
		Where("guild_id = ?", guildID).
		Order("id").
		Offset(offset).
		Limit(limit).
		Find(&servers).Error
	return servers, err
}

func (r *serverRepository) Get(ctx context.Context, guildID string, id uint) (*model.Server, error) {
	var server model.Server
	err := r.db.WithContext(ctx).Where("guild_id = ? AND id = ?", guildID, id).Take(&server).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &server, nil
}
