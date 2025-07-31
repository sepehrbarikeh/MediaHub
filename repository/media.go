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
	err := p.DB.WithContext(ctx).Create(media).Error
	if err != nil {
		// ✅ هندل conflict (تکراری بودن ایمیل)
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {

			return errs.Conflict("file is exist", err)
		}
		return errs.Internal(constant.Internal, err)
	}

	return nil
}

func (p *PostgresDB) DeleteMedia(id uint) error {
	result := p.DB.Delete(&Media{}, id)

	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}
	return nil
}

func (p *PostgresDB) UpdateMedia(ctx context.Context, id uint, media dto.Media) error {
	result := p.DB.WithContext(ctx).Model(&Media{}).Where("id = ?", id).Updates(media)
	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}

	return nil
}

func (p *PostgresDB) FindByID(id uint) (*dto.Media, error) {
	var media dto.Media

	err := p.DB.First(&media, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NotFound(constant.NotFound, err)
		}
		return nil, errs.Internal(constant.Internal, err)
	}
	return &media, nil
}

func (p *PostgresDB) ListAll(ctx context.Context) ([]dto.Media, error) {
	var media []dto.Media
	err := p.DB.WithContext(ctx).Order("uploaded_at desc").Find(&media).Error
	if err != nil {
		return nil, errs.Internal(constant.Internal, err)
	}

	// اگر خالی بودن داده رو هم ارور بدونی:
	if len(media) == 0 {
		return []dto.Media{}, errs.NotFound(constant.NotFound, nil)
	}

	return media, nil
}
