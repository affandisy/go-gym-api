package repository

import (
	"graded-challenge-p2w3/internal/domain"

	"gorm.io/gorm"
)

type ExerciseLogsRepository interface {
	Create(exerciseLogs *domain.ExerciseLogs) error
	FindById(id uint) (*domain.ExerciseLogs, error)
	FindAll(userId uint) ([]domain.ExerciseLogs, error)
}

type exerciseLogsRepository struct {
	DB *gorm.DB
}

func NewExerciseLogsRepository(db *gorm.DB) ExerciseLogsRepository {
	return &exerciseLogsRepository{DB: db}
}

func (r *exerciseLogsRepository) Create(exerciseLogs *domain.ExerciseLogs) error {
	return r.DB.Create(exerciseLogs).Error
}

func (r *exerciseLogsRepository) FindById(id uint) (*domain.ExerciseLogs, error) {
	var exerciseLogs domain.ExerciseLogs

	if err := r.DB.Where("id = ?", id).First(&exerciseLogs).Error; err != nil {
		return nil, err
	}

	return &exerciseLogs, nil
}

func (r *exerciseLogsRepository) FindAll(userId uint) ([]domain.ExerciseLogs, error) {
	var exerciseLogs []domain.ExerciseLogs

	err := r.DB.Where("user_id = ?", userId).Find(&exerciseLogs).Error
	if err != nil {
		return nil, err
	}

	return exerciseLogs, nil
}
