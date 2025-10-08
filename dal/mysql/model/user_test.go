package model

import (
	db "paper_tool_server/dal/mysql/db"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUserTable 测试User模型的表结构映射
func TestUserTable(t *testing.T) {
	// 假设已初始化测试数据库连接（可在TestMain中全局初始化）
	if db.DB == nil {
		t.Skip("数据库连接未初始化，跳过测试")
	}

	// 自动迁移创建表（测试环境）
	err := db.DB.AutoMigrate(&User{})
	assert.NoError(t, err, "创建User表失败")

	// 验证表名是否正确
	var tableName string
	err = db.DB.Raw("SELECT table_name FROM information_schema.tables WHERE table_name = 'users'").Scan(&tableName).Error
	assert.NoError(t, err)
	assert.Equal(t, "users", tableName, "表名映射错误")

	// 可进一步验证字段类型、索引等（根据数据库类型编写SQL）
}
