package gorm

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"watch_tower/pkg/model"
)

//go:generate go tool mockgen -source=status_message.go -destination=../mocks/status_message.go -package=mocks

type StatusMessageRepository interface {
	Get(ctx context.Context, guildID string) (*model.StatusMessage, error)
	Upsert(ctx context.Context, msg *model.StatusMessage) error
	SetOffset(ctx context.Context, guildID string, offset int) error
	Delete(ctx context.Context, guildID string) error
	ListAll(ctx context.Context) ([]model.StatusMessage, error)
}

type statusMessageRepository struct {
	db *gorm.DB
}

func NewStatusMessageRepository(db *gorm.DB) StatusMessageRepository {
	return &statusMessageRepository{db: db}
}

func (r *statusMessageRepository) Get(ctx context.Context, guildID string) (*model.StatusMessage, error) {
	var msg model.StatusMessage
	err := r.db.WithContext(ctx).First(&msg, "guild_id = ?", guildID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (r *statusMessageRepository) Upsert(ctx context.Context, msg *model.StatusMessage) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "guild_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"channel_id", "message_id", "offset", "updated_at"}),
		}).
		Create(msg).Error
}

func (r *statusMessageRepository) SetOffset(ctx context.Context, guildID string, offset int) error {
	return r.db.WithContext(ctx).
		Model(&model.StatusMessage{}).
		Where("guild_id = ?", guildID).
		Update("offset", offset).Error
}

func (r *statusMessageRepository) Delete(ctx context.Context, guildID string) error {
	return r.db.WithContext(ctx).Delete(&model.StatusMessage{}, "guild_id = ?", guildID).Error
}

func (r *statusMessageRepository) ListAll(ctx context.Context) ([]model.StatusMessage, error) {
	var msgs []model.StatusMessage
	err := r.db.WithContext(ctx).Find(&msgs).Error
	return msgs, err
}
