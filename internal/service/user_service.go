package service

import (
	"errors"
	"graded-challenge-p2w3/internal/domain"
	"graded-challenge-p2w3/internal/repository"
	"strconv"

	"gorm.io/gorm"
)

type UserService interface {
	FindUserById(id string) (*domain.User, error)
	GetBMI(id uint) (*domain.BMI, error)
}

type userService struct {
	userRepo repository.UserRepository
	bmiRepo  repository.BMIRepository
}

func NewUserService(userRepo repository.UserRepository, bmiRepo repository.BMIRepository) UserService {
	return &userService{
		userRepo: userRepo,
		bmiRepo:  bmiRepo,
	}
}

func (s *userService) FindUserById(id string) (*domain.User, error) {
	userID, err := strconv.ParseInt(id, 10, 32)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	user, err := s.userRepo.FindByID(uint(userID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}

		return nil, errors.New("internal database error")
	}

	return user, nil
}

func (s *userService) GetBMI(id uint) (*domain.BMI, error) {

	user, err := s.userRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to verify user")
	}

	if user.Weight <= 0 || user.Height <= 0 {
		return nil, errors.New("weight and height must be greater than 0")
	}

	bmi, err := s.bmiRepo.CalculateBMI(*user)
	if err != nil {
		return nil, err
	}

	return bmi, nil
}
