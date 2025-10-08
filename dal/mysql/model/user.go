package model

import (
	"time"

	"gorm.io/gorm"
)

// User 对应数据库users表
type User struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	Username  string `gorm:"size:50;uniqueIndex;not null"`
	Password  string `gorm:"size:100;not null"`
	Age       int    `gorm:"default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"` // 软删除
}

// TableName 自定义表名
func (User) TableName() string {
	return "users"
}
