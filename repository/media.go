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

func (p *PostgresDB) CreateMedia(ctx context.Context, media *dto.Media) error {
	newMedia := Media{
		Title: media.Title,
		Description: media.Description,
		FileName: media.FileName,
		FilePath: media.FilePath,
		MimeType: media.MimeType,
		UserID: media.UserID,
	}
	err := p.DB.WithContext(ctx).Create(&newMedia).Error
	if err != nil {
		// ✅ هندل conflict (تکراری بودن ایمیل)
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {

			return errs.Conflict("file is exist", err)
		}
		return errs.Internal(constant.Internal, err)
	}

	return nil
}

func (p *PostgresDB) DeleteMedia(ctx context.Context,id string,userID uint) error {
	result := p.DB.WithContext(ctx).Model(&Media{}).Where("id = ? AND user_id = ?", id, userID).Delete(&Media{})


	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}
	return nil
}

func (p *PostgresDB) UpdateMedia(ctx context.Context, id string, media dto.UpdateMedia,userID uint)  error {
	newMedia := Media{
		Title: media.Title,
		Description: media.Description,
		FileName: media.FileName,
		FilePath: media.FilePath,
		MimeType: media.MimeType,
		UserID: userID,
	}
	result := p.DB.WithContext(ctx).Model(&Media{}).Where("id = ? AND user_id = ?", id, userID).Updates(newMedia)
	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}
	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return  errs.NotFound(constant.NotFound, nil)
	}

	return nil
}

func (p *PostgresDB) FindByID(ctx context.Context,id string,userID uint) (*dto.Media, error) {
	var media dto.Media

	err := p.DB.WithContext(ctx).Where("user_id = ?",userID).First(&media, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NotFound(constant.NotFound, err)
		}
		return nil, errs.Internal(constant.Internal, err)
	}
	return &media, nil
}

func (p *PostgresDB) ListAll(ctx context.Context,userID uint) ([]dto.Media, error) {
	var media []Media
	err := p.DB.WithContext(ctx).Where("user_id = ?",userID).Order("created_at DESC").Find(&media).Error
	if err != nil {
		return nil, errs.Internal(constant.Internal, err)
	}
	// اگر خالی بودن داده رو هم ارور بدونی:
	if len(media) == 0 {
		return []dto.Media{}, errs.NotFound(constant.NotFound, nil)
	}

	result := []dto.Media{}

	for _, m := range media {
		result = append(result,dto.Media{
			ID: m.ID,
			Title: m.Title,
			Description: m.Description,
			FileName: m.FileName,
			FilePath: m.FilePath,
			MimeType: m.MimeType,
			UserID: m.UserID,
		})
	}
	return result, nil
}
