package database

import (
	"blog-management/database/model"
	"blog-management/logger"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDb() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/myblog?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{}) // 去掉了冒号(:)，直接赋值给全局变量
	if err != nil {
		panic("failed to connect database")
	}

	err = DB.AutoMigrate(&model.User{}, &model.Post{}, &model.Comment{})
	if err != nil {
		logger.Logger.Error("failed to migrate", zap.Error(err))
		return
	}
}
