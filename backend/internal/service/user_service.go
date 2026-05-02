package service

import (
	"airtitip/internal/repository"
	"errors"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUserByID(id uint) (*repository.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) GetUserByEmail(email string) (*repository.User, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) GetUserByPhone(phone string) (*repository.User, error) {
	user, err := s.repo.FindByPhone(phone)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) CreateUser(name, email, phone, password, role string) (*repository.User, error) {
	// Check if email already exists
	if _, err := s.repo.FindByEmail(email); err == nil {
		return nil, errors.New("email already registered")
	}

	// Check if phone already exists
	if _, err := s.repo.FindByPhone(phone); err == nil {
		return nil, errors.New("phone already registered")
	}

	user := &repository.User{
		Name:     name,
		Email:    email,
		Phone:    phone,
		Role:     role,
		Password: password,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

func (s *UserService) UpdateProfile(id uint, name, email, phone, avatar string) (*repository.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	user.Name = name
	user.Email = email
	user.Phone = phone
	user.Avatar = avatar

	if err := s.repo.Update(user); err != nil {
		return nil, errors.New("failed to update profile")
	}

	return user, nil
}

func (s *UserService) UpdateBalance(id uint, amount float64) error {
	return s.repo.UpdateBalance(id, amount)
}
