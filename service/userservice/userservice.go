package userservice

import (

	"github.com/sepehr/mediahub/authentication"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/pkg/errs"
	"github.com/sepehr/mediahub/repository"

	"golang.org/x/crypto/bcrypt"
)

type Repository interface {
	CreateUser(user *repository.User) error
	GetUserByEmail(email string) (*repository.User, error)
	GetUserByID(id uint) (*repository.User, error)
	UpdateUser(id uint, user dto.UpdateReq) error 
	DeleteUser(id uint) error
	GetRoleByName(name string) (*repository.Role, error)
}

type Service struct {
	repo Repository
	authService authentication.Token
}

func New(repo Repository,authService authentication.Token) Service {
	return Service{
		repo: repo,
		authService: authService,
	}
}


func (s *Service) Register(user dto.RegisterReq) error {
	// گرفتن نقش پیش‌فرض "user"
	userRole, err := s.repo.GetRoleByName("user")
	if err != nil {
		return errs.Internal("نقش پیش‌فرض یافت نشد", err)
	}

	// هش کردن پسورد
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return errs.Internal("خطا در هش کردن پسورد", err)
	}

	// ساختن کاربر
	createdUser := repository.User{
		Name:     user.Name,
		Email:    user.Email,
		Password: string(hashedPass),
		RoleID:   userRole.ID,
	}

	// ذخیره در دیتابیس
	if err := s.repo.CreateUser(&createdUser); err != nil {
		return err
	}

	return nil
}



func (s Service) Login(loginReq dto.LoginReq) (dto.LoginRes, error) {
	dbUser, err := s.repo.GetUserByEmail(loginReq.Email)
	if err != nil {
		return dto.LoginRes{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(loginReq.Password))
	if err != nil {
		return dto.LoginRes{}, errs.Unauthorized("Email or password is incorrect",err)
	}

	token,err := s.authService.GenerateJWT(int64(dbUser.ID))
	if err != nil {
		return dto.LoginRes{},errs.Internal(constant.Internal,err)
	}

	res := dto.LoginRes{
		Name:  dbUser.Name,
		Email: dbUser.Email,
		Token: token,
	}
	return res, nil
}

func (s *Service) Profile(id uint) (dto.ProfileRes, error) {
	user, err := s.repo.GetUserByID(id)
	if err != nil {
		return dto.ProfileRes{}, err
	}
	return dto.ProfileRes{
		Name:  user.Name,
		Email: user.Email,
		ID: user.ID,
	}, nil
}

func (s *Service) UpdateUser(id uint,user dto.UpdateReq) error {
	err := s.repo.UpdateUser(id,user)
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) DeleteUser(id uint) error {
	err := s.repo.DeleteUser(id)
	if err != nil {
		return err
	}
	return nil
}
