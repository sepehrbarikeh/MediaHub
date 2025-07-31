package mediaservice

import (
	"context"

	"github.com/sepehr/mediahub/dto"
)

type Repository interface {
	CreateMedia(ctx context.Context, media *dto.Media) error
	DeleteMedia(id uint) error
	UpdateMedia(ctx context.Context,id uint, media dto.Media) error
	FindByID(id uint) (*dto.Media, error)
	ListAll(ctx context.Context) ([]dto.Media, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) Service {
	return Service{
		repo: repo,
	}
}

func (s *Service) UploadMedia(ctx context.Context, media dto.UploadMedia, userID uint) error {
	newMedia := dto.Media{
		Title:       media.Title,
		Description: media.Description,
		FileName:    media.FileName,
		FilePath:    media.FilePath,
		MimeType:    media.MimeType,
		UserID:      userID,
	}
	return s.repo.CreateMedia(ctx, &newMedia)
}

func (s *Service) UpdateMedia(ctx context.Context, media dto.UploadMedia, userID uint) error {
	return nil
}

func (s *Service) DeleteMedia(ctx context.Context, userID uint) error {
	return nil
}

func (s *Service) GetAll(ctx context.Context, media dto.UploadMedia, userID uint) error {
	return nil
}
