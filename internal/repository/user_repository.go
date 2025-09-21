package repository

import (
    "context"

    "backend/internal/model"
    "gorm.io/gorm"
)

type UserRepository interface {
    Create(ctx context.Context, u *model.User) error
    GetByID(ctx context.Context, id uint) (*model.User, error)
    List(ctx context.Context, limit, offset int) ([]model.User, error)
}

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, u *model.User) error {
    return r.db.WithContext(ctx).Create(u).Error
}

func (r *userRepository) GetByID(ctx context.Context, id uint) (*model.User, error) {
    var u model.User
    if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
        return nil, err
    }
    return &u, nil
}

func (r *userRepository) List(ctx context.Context, limit, offset int) ([]model.User, error) {
    var users []model.User
    q := r.db.WithContext(ctx).Order("id DESC")
    if limit > 0 {
        q = q.Limit(limit)
    }
    if offset > 0 {
        q = q.Offset(offset)
    }
    if err := q.Find(&users).Error; err != nil {
        return nil, err
    }
    return users, nil
}

