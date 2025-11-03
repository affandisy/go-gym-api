package service

import (
	"errors"
	"graded-challenge-p2w3/internal/domain"
	"graded-challenge-p2w3/internal/repository"
	"strconv"

	"gorm.io/gorm"
)

type WorkoutService interface {
	FindAllWorkoutByUser(userId string) ([]domain.Workout, error)
	FindById(id string) (*domain.Workout, error)
	CreateWorkout(workout *domain.Workout) error
	UpdateWorkout(workout *domain.Workout) error
	DeleteWorkout(id string) error
}

type workoutService struct {
	workoutRepo repository.WorkoutRepository
	userRepo    repository.UserRepository
}

func NewWorkoutService(workoutRepo repository.WorkoutRepository, userRepo repository.UserRepository) WorkoutService {
	return &workoutService{
		workoutRepo: workoutRepo,
		userRepo:    userRepo,
	}
}

func (s *workoutService) FindAllWorkoutByUser(userId string) ([]domain.Workout, error) {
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

	workouts, err := s.workoutRepo.FindAllByUser(uint(id))
	if err != nil {
		return nil, errors.New("failed to retrieve workouts")
	}

	return workouts, nil
}

func (s *workoutService) FindById(id string) (*domain.Workout, error) {
	parsedId, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	workout, err := s.workoutRepo.FindById(uint(parsedId))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("workout not found")
		}
		return nil, errors.New("failed to retrieve workout")
	}

	return workout, nil
}

func (s *workoutService) CreateWorkout(workout *domain.Workout) error {
	if _, err := s.userRepo.FindByID(workout.UserID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return errors.New("failed to verify user")
	}

	if err := s.workoutRepo.Create(workout); err != nil {
		return errors.New("failed to create workout")
	}

	return nil
}

func (s *workoutService) UpdateWorkout(workout *domain.Workout) error {
	existingWorkout, err := s.workoutRepo.FindById(workout.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("workout not found")
		}
		return errors.New("failed to retrieve workout")
	}

	if existingWorkout.UserID != workout.UserID {
		return errors.New("unauthorized to update this workout")
	}

	if err := s.workoutRepo.Update(workout); err != nil {
		return errors.New("failed to update workout")
	}

	return nil
}

func (s *workoutService) DeleteWorkout(id string) error {
	parsedId, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}

	if _, err := s.workoutRepo.FindById(uint(parsedId)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("workout not found")
		}
		return errors.New("failed to retrieve workout")
	}

	if err := s.workoutRepo.Delete(uint(parsedId)); err != nil {
		return errors.New("failed to delete workout")
	}

	return nil
}
