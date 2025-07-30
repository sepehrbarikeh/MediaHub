package service

import (
	"fmt"

	"github.com/sepehr/mediahub/authentication"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/repository"

	"golang.org/x/crypto/bcrypt"
)

type Repository interface {
	CreateUser(user *repository.User) error
	GetAllUsers() ([]repository.User, error)
	GetUSerByEmail(email string) (*repository.User, error)
	GetUserByID(id uint) (*repository.User, error)
	UpdateUser(id uint, user dto.UpdateReq) error 
	DeleteUser(id uint) error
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
	pass := []byte(user.Password)
	hashedPass, _ := bcrypt.GenerateFromPassword(pass, 0)

	createdUser := repository.User{
		Name:     user.Name,
		Email:    user.Email,
		Password: string(hashedPass),
	}

	err := s.repo.CreateUser(&createdUser)
	if err != nil {
		return fmt.Errorf("unexpected error")
	}

	return nil
}

func (s Service) Login(loginReq dto.LoginReq) (dto.LoginRes, error) {
	dbUser, err := s.repo.GetUSerByEmail(loginReq.Email)
	if err != nil {
		return dto.LoginRes{}, fmt.Errorf("username or password is incorrect")
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(loginReq.Password))
	if err != nil {
		return dto.LoginRes{}, fmt.Errorf("username or password is incorrect")
	}

	token,err := s.authService.GenerateJWT(int64(dbUser.ID))
	if err != nil {
		return dto.LoginRes{},fmt.Errorf("unexpected error")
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
		return dto.ProfileRes{}, fmt.Errorf("unexpected error")
	}
	return dto.ProfileRes{
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func (s *Service) UpdateUser(id uint,user dto.UpdateReq) error {
	err := s.repo.UpdateUser(id,dto.UpdateReq{
		Name:  user.Name,
		Email: user.Email,
	})
	if err != nil {
		return fmt.Errorf("unexpected error")
	}
	return nil
}

func (s *Service) DeleteUser(id uint) error {
	err := s.repo.DeleteUser(id)
	if err != nil {
		return fmt.Errorf("unexpected error")
	}
	return nil
}
