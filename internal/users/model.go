package users

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	// Real Data
	FullName   string `gorm:"size:150" json:"full_name"`
	Biography  string `gorm:"type:text" json:"biography"`
	Photograph string `gorm:"size:255" json:"photograph"`
	BloodType  string `gorm:"size:3" json:"blood_type"`
	Age        int8   `gorm:"unsigned" json:"age"`

	// Social
	Nickname string `gorm:"size:50;uniqueIndex" json:"nickname"`
	Email    string `gorm:"size:150;uniqueIndex;not null" json:"email"`
	Password string `gorm:"size:255;not null" json:"-"`

	// Location
	City    string `gorm:"size:100" json:"city"`
	State   string `gorm:"size:100" json:"state"`
	Country string `gorm:"size:100" json:"country"`
	Team    string `gorm:"size:100" json:"team"`

	// Technical data
	Role string `gorm:"size:20;not null;default:user;index" json:"role"`
}
