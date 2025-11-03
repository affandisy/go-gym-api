package service

import (
	"errors"
	"graded-challenge-p2w3/internal/domain"
	"graded-challenge-p2w3/internal/repository"
	"strconv"

	"gorm.io/gorm"
)

type ExerciseService interface {
	CreateExercise(exercise *domain.Exercise) error
	DeleteExercise(id string) error
}

type exerciseService struct {
	exerciseRepo repository.ExerciseRepository
	workoutRepo  repository.WorkoutRepository
}

func NewExerciseService(exerciseRepo repository.ExerciseRepository, workoutRepo repository.WorkoutRepository) ExerciseService {
	return &exerciseService{
		exerciseRepo: exerciseRepo,
		workoutRepo:  workoutRepo,
	}
}

func (s *exerciseService) CreateExercise(exercise *domain.Exercise) error {
	if _, err := s.workoutRepo.FindById(exercise.WorkoutID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("workout not found")
		}
		return errors.New("failed to verify workout")
	}

	if err := s.exerciseRepo.Create(exercise); err != nil {
		return errors.New("failed to create exercise")
	}

	return nil
}

func (s *exerciseService) DeleteExercise(id string) error {
	parsedId, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}

	if _, err := s.exerciseRepo.FindById(uint(parsedId)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("exercise not found")
		}
		return errors.New("failed to retrieve exercise")
	}

	if err := s.exerciseRepo.Delete(uint(parsedId)); err != nil {
		return errors.New("failed to delete exercise")
	}

	return nil
}
