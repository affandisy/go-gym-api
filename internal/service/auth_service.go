package service

import (
	"errors"
	"graded-challenge-p2w3/internal/domain"
	"graded-challenge-p2w3/internal/repository"
	"graded-challenge-p2w3/pkg/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
)

type AuthService interface {
	Register(fullname, email, password string, weight, height float64) (*domain.User, error)
	Login(email, password string) (string, *domain.User, error)
}

type authService struct {
	userRepo repository.UserRepository
	validate *validator.Validate
}

func NewAuthService(userRepo repository.UserRepository, validate *validator.Validate) AuthService {
	return &authService{
		userRepo: userRepo,
		validate: validate,
	}
}

func (s *authService) Register(fullname, email, password string, weight, height float64) (*domain.User, error) {
	if err := s.validate.Var(email, "required,email"); err != nil {
		return nil, errors.New("invalid email format")
	}

	if err := s.validate.Var(password, "required,min=6"); err != nil {
		return nil, errors.New("password must be at least 6 characters")
	}

	if err := s.validate.Var(weight, "required"); err != nil {
		return nil, errors.New("weight must be required")
	}

	if err := s.validate.Var(height, "required"); err != nil {
		return nil, errors.New("height must be required")
	}

	if _, err := s.userRepo.FindByEmail(email); err == nil {
		return nil, errors.New("email already registered")
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &domain.User{
		FullName: fullname,
		Email:    email,
		Password: hash,
		Weight:   weight,
		Height:   height,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(email, password string) (string, *domain.User, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", nil, errors.New("user not found")
	}

	userID := strconv.Itoa(int(user.ID))

	if !utils.CheckPassword(password, user.Password) {
		return "", nil, errors.New("incorrect password")
	}

	token, err := utils.GenerateJWT(userID, user.Email)
	if err != nil {
		return "", nil, errors.New("failed to generate token")
	}

	return token, user, nil
}
