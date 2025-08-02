package adminservice

import (
	"context"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/pkg/errs"
	"github.com/sepehr/mediahub/repository"
)

type Repository interface {
	AllUsers() ([]repository.User, error)
	GetUser(userID string) (*repository.User, error)
	EditUser(userID string, user dto.UpdateReq) error
	DeleteUser(id uint) error
	ChangeRole(userID string, roleID uint) error
	DeleteMediaAdmin(ctx context.Context, mediaID string) error
	FineByIDAdmin(ctx context.Context, mediaID string) (dto.Media, error)
	UpdateMediaAdmin(ctx context.Context, mediaID string, media dto.UpdateMedia) error
	ListAll(ctx context.Context, userID uint) ([]dto.Media, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) Service {
	return Service{
		repo: repo,
	}
}

func (s *Service) AllUsers() ([]repository.User, error) {
	users, err := s.repo.AllUsers()
	if err != nil {
		return []repository.User{}, err
	}
	return users, nil

}

func (s *Service) GetUser(userId string) (dto.ProfileRes, error) {
	user, err := s.repo.GetUser(userId)
	if err != nil {
		return dto.ProfileRes{}, err
	}
	newUser := dto.ProfileRes{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
	return newUser, nil

}

func (s *Service) EditUser(userID string, user dto.UpdateReq) error {
	err := s.repo.EditUser(userID, user)
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) DeleteUser(userID uint) error {
	err := s.repo.DeleteUser(userID)
	if err != nil {
		return err
	}
	file, err := s.repo.ListAll(context.Background(), userID)
	if err != nil {
		return nil
	}
	for _, f := range file {
		strID := strconv.FormatUint(uint64(f.ID), 10)
		err = s.repo.DeleteMediaAdmin(context.Background(), strID)
		if err != nil {
			log.Println("❌ deleteing user media from db error :", err)
		}
		err = os.Remove(f.FilePath)
		if err != nil {
			log.Println("❌ deleteing user media from storage error :", err)
		}
	}
	return nil
}

func (s *Service) ChangeRole(userID string, roleID uint) error {
	err := s.repo.ChangeRole(userID, roleID)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) DeleteMedia(ctx context.Context, mediaID string) error {
	fmt.Println(mediaID)
	file, err := s.repo.FineByIDAdmin(ctx, mediaID)
	if err != nil {
		return err
	}
	err = s.repo.DeleteMediaAdmin(ctx, mediaID)
	if err != nil {
		return err
	}
	err = os.Remove(file.FilePath)
	if err != nil {
		return errs.Internal(constant.Internal, err)
	}
	return nil
}

func (s *Service) UpdateMedia(ctx context.Context, c *fiber.Ctx, media dto.UploadMedia, fileHeader *multipart.FileHeader, mediaID string) error {
	newMedia := dto.UpdateMedia{
		Title:       media.Title,
		Description: media.Description,
		FileName:    media.FileName,
		FilePath:    media.FilePath,
		MimeType:    media.MimeType,
	}
	lastFile, err := s.repo.FineByIDAdmin(ctx, mediaID)
	if err != nil {
		return err
	}
	os.Remove(lastFile.FilePath)
	err = s.repo.UpdateMediaAdmin(ctx, mediaID, newMedia)
	if err != nil {
		return err
	}
	if err = c.SaveFile(fileHeader, newMedia.FilePath); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, constant.Internal)
	}
	return nil
}
