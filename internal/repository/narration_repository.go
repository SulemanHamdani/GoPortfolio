package repository

import (
	"context"

	"backend/internal/model"

	"gorm.io/gorm"
)

type NarrationRepository interface {
	Create(ctx context.Context, n *model.Narration) error
	GetByID(ctx context.Context, id uint) (*model.Narration, error)
	List(ctx context.Context, limit, offset int) ([]model.Narration, error)
}

type narrationRepository struct {
	db *gorm.DB
}

func NewNarrationRepository(db *gorm.DB) NarrationRepository {
	return &narrationRepository{db: db}
}

func (r *narrationRepository) Create(ctx context.Context, n *model.Narration) error {
	return r.db.WithContext(ctx).Create(n).Error
}

func (r *narrationRepository) GetByID(ctx context.Context, id uint) (*model.Narration, error) {
	var narration model.Narration
	if err := r.db.WithContext(ctx).First(&narration, id).Error; err != nil {
		return nil, err
	}

	return &narration, nil
}

func (r *narrationRepository) List(ctx context.Context, limit, offset int) ([]model.Narration, error) {
	var narrations []model.Narration
	q := r.db.WithContext(ctx).Order("id DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if offset > 0 {
		q = q.Offset(offset)
	}
	if err := q.Find(&narrations).Error; err != nil {
		return nil, err
	}
	return narrations, nil
}
