package service

import (
    "context"
    "errors"
    "strings"

    "backend/internal/model"
    "backend/internal/repository"
)

var (
    ErrInvalidEmail = errors.New("invalid email")
    ErrInvalidName  = errors.New("invalid name")
)

type UserService interface {
    Create(ctx context.Context, name, email string) (*model.User, error)
    GetByID(ctx context.Context, id uint) (*model.User, error)
    List(ctx context.Context, limit, offset int) ([]model.User, error)
}

type userService struct {
    repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
    return &userService{repo: repo}
}

func (s *userService) Create(ctx context.Context, name, email string) (*model.User, error) {
    name = strings.TrimSpace(name)
    email = strings.TrimSpace(strings.ToLower(email))
    if name == "" {
        return nil, ErrInvalidName
    }
    if !strings.Contains(email, "@") || len(email) < 6 {
        return nil, ErrInvalidEmail
    }
    u := &model.User{Name: name, Email: email}
    if err := s.repo.Create(ctx, u); err != nil {
        return nil, err
    }
    return u, nil
}

func (s *userService) GetByID(ctx context.Context, id uint) (*model.User, error) {
    return s.repo.GetByID(ctx, id)
}

func (s *userService) List(ctx context.Context, limit, offset int) ([]model.User, error) {
    return s.repo.List(ctx, limit, offset)
}

