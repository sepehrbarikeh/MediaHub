package adminservice

import (
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/repository"
)

type Repository interface {
	AllUsers() ([]repository.User, error)
	GetUser(userID string) (*repository.User, error)
	EditUser(userID string, user dto.UpdateReq) error
	DeleteUser(id uint) error
	ChangeRole(userID string,roleID uint ) error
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
		ID: user.ID,
		Name: user.Name,
		Email: user.Email,
	}
	return newUser, nil

}

func (s *Service) EditUser(userID string,user dto.UpdateReq) error {
	err := s.repo.EditUser(userID,user)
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
	return nil
}


func (s *Service) ChangeRole(userID string,roleID uint) error {
	err := s.repo.ChangeRole(userID,roleID)
	if err != nil {
		return err
	}

	return nil
}