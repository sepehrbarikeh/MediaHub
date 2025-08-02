package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/pkg/errs"
	"gorm.io/gorm"
)

func (p PostgresDB) AllUsers() ([]User, error) {

	users := []User{}
	err := p.DB.Find(&users).Error
	if err != nil {
		return nil, errs.Internal(constant.Internal, err)
	}

	return users, nil

}

func (p PostgresDB) GetUser(userID string) (*User, error) {
	var user User
	err := p.DB.First(&user, userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NotFound(constant.NotFound, err)
		}
		return nil, errs.Internal(constant.Internal, err)
	}
	return &user, nil
}

func (p PostgresDB) EditUser(userID string, user dto.UpdateReq) error {
	result := p.DB.Model(&User{}).Where("id = ?", userID).Updates(user)
	if pgErr, ok := result.Error.(*pgconn.PgError); ok && pgErr.Code == "23505" {
		return errs.Conflict("email is exist", result.Error)
	}

	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}

	return nil
}

func (p PostgresDB) ChangeRole(userID string, roleID uint) error {
	result := p.DB.Model(&User{}).Where("id = ?", userID).Update("role_id", roleID)

	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}
	return nil
}

func (p PostgresDB) FineByIDAdmin(ctx context.Context, mediaID string) (dto.Media, error) {
	var media dto.Media

	err := p.DB.WithContext(ctx).Where("id = ?", mediaID).First(&media).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.Media{}, errs.NotFound(constant.NotFound, err)
		}
		return dto.Media{}, errs.Internal(constant.Internal, err)
	}
	return media, nil
}

func (p PostgresDB) DeleteMediaAdmin(ctx context.Context, mediaID string) error {

	result := p.DB.WithContext(ctx).Model(&Media{}).Where("id = ?", mediaID).Delete(&Media{})

	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}
	return nil
}

func (p PostgresDB) UpdateMediaAdmin(ctx context.Context, mediaID string, media dto.UpdateMedia) error {
	newMedia := Media{
		Title:       media.Title,
		Description: media.Description,
		FileName:    media.FileName,
		FilePath:    media.FilePath,
		MimeType:    media.MimeType,
	}
	result := p.DB.WithContext(ctx).Model(&Media{}).Where("id = ?", mediaID).Updates(newMedia)
	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}
	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}

	return nil
}
