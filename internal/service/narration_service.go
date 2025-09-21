package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"backend/internal/model"
	"backend/internal/repository"
)

var ErrInvalidJsonPath = errors.New("invalid json path")
var ErrInvalidAudioPath = errors.New("invalid audio file path")

type NarrationService interface {
	Create(ctx context.Context, json_path string, audio_path string) (*model.Narration, error)
	GetByID(ctx context.Context, id uint) (*model.Narration, error)
	List(ctx context.Context, limit, offset int) ([]model.Narration, error)
}

type narrationService struct {
	repo repository.NarrationRepository
}

func NewNarrationService(repo repository.NarrationRepository) NarrationService {
	return &narrationService{repo: repo}
}

func (s *narrationService) Create(ctx context.Context, jsonPath string, audioPath string) (*model.Narration, error) {
	jsonPath = strings.TrimSpace(jsonPath)
	audioPath = strings.TrimSpace(audioPath)

	// Basic empty checks
	if jsonPath == "" {
		return nil, ErrInvalidJsonPath
	}
	if audioPath == "" {
		return nil, ErrInvalidAudioPath
	}

	// File existence checks
	if _, err := os.Stat(jsonPath); err != nil {
		if os.IsNotExist(err) {
			return nil, ErrInvalidJsonPath
		}
		return nil, fmt.Errorf("failed to access json file: %w", err)
	}

	if _, err := os.Stat(audioPath); err != nil {
		if os.IsNotExist(err) {
			return nil, ErrInvalidAudioPath
		}
		return nil, fmt.Errorf("failed to access audio file: %w", err)
	}

	narration := &model.Narration{
		NarrationJsonPath:  jsonPath,
		NarrationAudioPath: audioPath,
	}

	if err := s.repo.Create(ctx, narration); err != nil {
		return nil, err
	}

	return narration, nil
}

func (s *narrationService) GetByID(ctx context.Context, id uint) (*model.Narration, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *narrationService) List(ctx context.Context, limit, offset int) ([]model.Narration, error) {
	return s.repo.List(ctx, limit, offset)
}
