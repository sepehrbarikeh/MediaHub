package mediaservice

import (
	"context"
	"mime/multipart"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/pkg/errs"
)

type Repository interface {
	CreateMedia(ctx context.Context, media *dto.Media) error
	DeleteMedia(ctx context.Context,id string,userID uint) error
	UpdateMedia(ctx context.Context, id string, media dto.UpdateMedia,userID uint)  error
	FindByID(ctx context.Context,id string,userID uint) (*dto.Media, error)
	ListAll(ctx context.Context,userID uint) ([]dto.Media, error)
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

func (s *Service) UpdateMedia(ctx context.Context, c *fiber.Ctx,media dto.UploadMedia,fileHeader *multipart.FileHeader, id string, userID uint) error {
	newMedia := dto.UpdateMedia{
		Title:       media.Title,
		Description: media.Description,
		FileName:    media.FileName,
		FilePath:    media.FilePath,
		MimeType:    media.MimeType,
	}
	lastFile,err := s.repo.FindByID(ctx,id,userID)
	if err != nil {
		return err
	}
	err = s.repo.UpdateMedia(ctx, id, newMedia, userID)
	if err != nil {
		return err
	}
	err = os.Remove(lastFile.FilePath)
	if err != nil {
		return errs.Internal(constant.Internal, err)
	}
	// save new file
	err = c.SaveFile(fileHeader, media.FilePath)
	if err != nil {
		return errs.Internal(constant.Internal, err)
	}
	return nil
}

func (s *Service) DeleteMedia(ctx context.Context, id string,userID uint) error {
	lastFile,err:= s.repo.FindByID(ctx,id,userID)
	if err != nil {
		return err
	}
	err = s.repo.DeleteMedia(ctx,id,userID)
	if err != nil {
		return err
	}
	err = os.Remove(lastFile.FilePath)
	if err != nil {
		return errs.Internal(constant.Internal, err)
	}
	return nil
}

func (s *Service) GetAll(ctx context.Context, userID uint) ([]dto.Media, error) {

	media, err := s.repo.ListAll(ctx, userID)
	if err != nil{
		return []dto.Media{},err
	}

	return media,nil
}

func (s *Service) Download(ctx context.Context,medID string,userID uint) (dto.Media,error) {
	file,err := s.repo.FindByID(ctx,medID,userID)
	if err != nil {
		return dto.Media{},err
	}
	return *file,nil
}