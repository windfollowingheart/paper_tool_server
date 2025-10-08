package repo

import (
	"context"
	db "paper_tool_server/dal/mysql/db"
	"paper_tool_server/dal/mysql/model"
)

// UserRepo 用户仓库（封装用户相关数据库操作）
type UserRepo struct{}

// NewUserRepo 创建仓库实例
func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

// GetByID 根据ID查询用户
func (r *UserRepo) GetByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	result := db.DB.WithContext(ctx).First(&user, id)
	return &user, result.Error
}

// Create 创建用户
func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	return db.DB.WithContext(ctx).Create(user).Error
}

// UpdateAge 更新用户年龄
func (r *UserRepo) UpdateAge(ctx context.Context, id int64, age int) error {
	return db.DB.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", id).
		Update("age", age).
		Error
}
