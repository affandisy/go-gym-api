package repository

import (
	"graded-challenge-p2w3/internal/domain"

	"gorm.io/gorm"
)

type WorkoutRepository interface {
	FindAllByUser(userId uint) ([]domain.Workout, error)
	FindById(id uint) (*domain.Workout, error)
	Create(workout *domain.Workout) error
	Update(workout *domain.Workout) error
	Delete(id uint) error
}

type workoutRepository struct {
	DB *gorm.DB
}

func NewWorkoutRepository(db *gorm.DB) WorkoutRepository {
	return &workoutRepository{DB: db}
}

func (r *workoutRepository) FindAllByUser(userId uint) ([]domain.Workout, error) {
	var workouts []domain.Workout

	err := r.DB.Where("user_id = ?", userId).Find(&workouts).Error
	if err != nil {
		return nil, err
	}

	return workouts, nil
}

func (r *workoutRepository) FindById(id uint) (*domain.Workout, error) {
	var workout domain.Workout

	if err := r.DB.Where("id = ?", id).First(&workout).Error; err != nil {
		return nil, err
	}

	return &workout, nil
}

func (r *workoutRepository) Create(workout *domain.Workout) error {
	return r.DB.Create(workout).Error
}

func (r *workoutRepository) Update(workout *domain.Workout) error {
	return r.DB.Save(workout).Error
}

func (r *workoutRepository) Delete(id uint) error {
	return r.DB.Delete(&domain.Workout{}, "id = ?", id).Error
}
