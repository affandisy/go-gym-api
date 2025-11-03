package repository

import (
	"graded-challenge-p2w3/internal/domain"

	"gorm.io/gorm"
)

type ExerciseRepository interface {
	Create(exercise *domain.Exercise) error
	Delete(id uint) error
	FindById(id uint) (*domain.Exercise, error)
}

type exerciseRepository struct {
	DB *gorm.DB
}

func NewExerciseRepository(db *gorm.DB) ExerciseRepository {
	return &exerciseRepository{DB: db}
}

func (r *exerciseRepository) Create(exercise *domain.Exercise) error {
	return r.DB.Create(exercise).Error
}

func (r *exerciseRepository) Delete(id uint) error {
	return r.DB.Delete(&domain.Exercise{}, "id = ?", id).Error
}

func (r *exerciseRepository) FindById(id uint) (*domain.Exercise, error) {
	var exercise domain.Exercise

	if err := r.DB.Where("id = ?", id).First(&exercise).Error; err != nil {
		return nil, err
	}

	return &exercise, nil
}
