package model

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title   string `gorm:"not null"`
	Content string `gorm:"not null"`
	UserID  uint   // 外键

	AccountId User `gorm:"foreignKey:UserID;references:ID"`
}
