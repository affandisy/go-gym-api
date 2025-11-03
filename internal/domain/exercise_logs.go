package domain

import "gorm.io/gorm"

type ExerciseLogs struct {
	gorm.Model
	ExerciseID uint    `gorm:"not null" json:"exercise_id"`
	UserID     uint    `gorm:"not null" json:"user_id"`
	SetCount   int     `gorm:"not null" json:"set_count"`
	RepCount   int     `gorm:"not null" json:"rep_count"`
	Weight     float64 `gorm:"not null" json:"weight"`

	User     User     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Exercise Exercise `gorm:"foreignKey:ExerciseID;constraint:OnDelete:CASCADE" json:"exercise,omitempty"`
}
