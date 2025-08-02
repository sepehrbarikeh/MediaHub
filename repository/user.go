package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/pkg/errs"
	"gorm.io/gorm"
)

// CreateUser: ساخت کاربر جدید
func (p PostgresDB) CreateUser(user *User) error {

	p.DB.Table("users")

	err := p.DB.Create(user).Error
	if err != nil {
		// ✅ هندل conflict (تکراری بودن ایمیل)
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return errs.Conflict("email is exist", err)
		}
		return errs.Internal(constant.Internal, err)
	}

	return nil
}


// GetUSerByEmail گرقتن یک کاربر بار Email
func (p PostgresDB) GetUserByEmail(email string) (*User, error) {
	var user User
	err := p.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.Unauthorized("Email or password is incorrect", err)
		}
		return nil, errs.Internal(constant.Internal, err)
	}

	return &user, nil // ✅ هیچ اروری نیست پس err باید nil باشه
}

// GetUserByID: گرفتن یک کاربر با ID
func (p PostgresDB) GetUserByID(id uint) (*User, error) {
	var user User
	err := p.DB.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NotFound(constant.NotFound, err)
		}
		return nil, errs.Internal(constant.Internal, err)
	}
	return &user, nil
}

// UpdateUser: ویرایش کاربر
func (p PostgresDB) UpdateUser(id uint, user dto.UpdateReq) error {
	result := p.DB.Model(&User{}).Where("id = ?", id).Updates(user)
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

// DeleteUser: حذف کاربر
func (p PostgresDB) DeleteUser(id uint) error {
	result := p.DB.Delete(&User{}, id) // soft delete
	//result := p.DB.Unscoped().Delete(&User{}, id) // hard delete

	if result.Error != nil {
		return errs.Internal(constant.Internal, result.Error)
	}

	if result.RowsAffected == 0 {
		return errs.NotFound(constant.NotFound, nil)
	}

	return nil
}

func (p PostgresDB) GetRoleByName(name string) (*Role, error) {
	var role Role
	if err := p.DB.Where("name = ?", name).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}
