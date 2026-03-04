package user

import (
	"errors"

	"github.com/google/uuid"
)

type UserRepository interface {
	FindByID(id uuid.UUID) (*User, error)
	Create(u *User) (*User, error)
	FindByEmail(email string) (*User, error)
	SearchByName(name string) ([]*User, error)
	SearchByEmail(email string) ([]*User, error)
	Update(u *User) error
}

type Service struct {
	repo UserRepository
}

func NewService(repo UserRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetProfile(userID uuid.UUID) (*User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *Service) GetByEmail(email string) (*User, error) {
	return s.repo.FindByEmail(email)
}

func (s *Service) Create(email, name, pass string) (*User, error) {
	u := &User{
		Email:        email,
		Name:         name,
		PasswordHash: pass,
	}

	return s.repo.Create(u)
}

func (s *Service) UpdateProfile(userID uuid.UUID, name string) (*User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	user.Name = name
	if err := s.repo.Update(user); err != nil {
		return nil, errors.New("failed to update profile")
	}

	return user, nil
}

func (s *Service) SearchByName(name string) ([]*User, error) {
	if len(name) < 2 {
		return nil, errors.New("search query too short (minimum 2 characters)")
	}
	if len(name) > 256 {
		return nil, errors.New("search query too long (maximum 255 characters)")
	}
	return s.repo.SearchByName(name)
}

func (s *Service) SearchByEmail(email string) ([]*User, error) {
	err := validateEmail(email)
	if err != nil {
		return nil, errors.New("search query is invalid")
	}
	return s.repo.SearchByEmail(email)
}
