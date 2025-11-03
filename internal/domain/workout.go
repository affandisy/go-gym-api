package domain

import "gorm.io/gorm"

type Workout struct {
	gorm.Model
	UserID      uint   `gorm:"not null" json:"user_id"`
	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description,omitempty"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}
