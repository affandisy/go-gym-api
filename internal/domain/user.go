package domain

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email    string  `gorm:"not null;unique" json:"email"`
	FullName string  `gorm:"not null" json:"full_name"`
	Password string  `gorm:"not null" json:"-"`
	Weight   float64 `gorm:"not null" json:"weight"`
	Height   float64 `gorm:"not null" json:"height"`

	Workouts []Workout `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"workouts,omitempty"`
}
