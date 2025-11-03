package service

import (
	"errors"
	"graded-challenge-p2w3/internal/domain"
	"graded-challenge-p2w3/internal/repository"
	"strconv"

	"gorm.io/gorm"
)

type ExerciseLogsService interface {
	CreateExerciseLogs(exerciseLogs *domain.ExerciseLogs) error
	FindAllExerciseLogsByUser(userId string) ([]domain.ExerciseLogs, error)
}

type exerciseLogsService struct {
	exerciseLogsRepo repository.ExerciseLogsRepository
	userRepo         repository.UserRepository
	exerciseRepo     repository.ExerciseRepository
}

func NewExerciseLogsService(exlogRepo repository.ExerciseLogsRepository, userRepo repository.UserRepository, exerciseRepo repository.ExerciseRepository) ExerciseLogsService {
	return &exerciseLogsService{
		exerciseLogsRepo: exlogRepo,
		userRepo:         userRepo,
		exerciseRepo:     exerciseRepo,
	}
}

func (s *exerciseLogsService) FindAllExerciseLogsByUser(userId string) ([]domain.ExerciseLogs, error) {
	id, err := strconv.ParseUint(userId, 10, 32)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	if _, err := s.userRepo.FindByID(uint(id)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to verify user")
	}

	workoutLogs, err := s.exerciseLogsRepo.FindAll(uint(id))
	if err != nil {
		return nil, errors.New("failed to retrieve exercise logs")
	}

	return workoutLogs, nil
}

func (s *exerciseLogsService) CreateExerciseLogs(exerciseLogs *domain.ExerciseLogs) error {
	if _, err := s.userRepo.FindByID(exerciseLogs.UserID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return errors.New("failed to verify user")
	}

	if _, err := s.exerciseRepo.FindById(exerciseLogs.ExerciseID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("exercise not found")
		}
		return errors.New("failed to verify exercise")
	}

	if err := s.exerciseLogsRepo.Create(exerciseLogs); err != nil {
		return errors.New("failed to create exercise log")
	}

	return nil
}
