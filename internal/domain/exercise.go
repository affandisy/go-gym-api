package domain

import "gorm.io/gorm"

type Exercise struct {
	gorm.Model
	WorkoutID   uint   `gorm:"not null" json:"workout_id"`
	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description,omitempty"`

	Workout Workout `gorm:"foreignKey:WorkoutID;constraint:OnDelete:CASCADE" json:"workout"`
}
