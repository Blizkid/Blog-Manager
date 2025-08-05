package model

import "gorm.io/gorm"

type Comment struct {
	gorm.Model
	Content string `gorm:"not null"`
	PostID  uint
	UserID  uint // 外键

	RelatedPostID Post `gorm:"foreignKey:PostID;references:ID"`
	AccountId     User `gorm:"foreignKey:UserID;references:ID"`
}
