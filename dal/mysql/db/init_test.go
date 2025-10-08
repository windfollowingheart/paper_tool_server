package mysql

import (
	"testing"

	"github.com/stretchr/testify/assert" // 推荐使用testify简化断言
)

// TestInit 测试数据库连接初始化
func TestInit(t *testing.T) {
	// 测试环境配置（可从环境变量或测试配置文件读取）
	testCfg := Config{
		Host:         "localhost",
		Port:         "3306",
		Username:     "test_user",
		Password:     "test_pass",
		Database:     "test_db",
		MaxIdleConns: 10,
		MaxOpenConns: 100,
	}

	// 初始化连接
	err := InitDAL(testCfg)
	assert.NoError(t, err, "数据库初始化失败")

	// 验证连接是否有效
	sqlDB, err := DB.DB()
	assert.NoError(t, err, "获取SQL DB实例失败")

	err = sqlDB.Ping()
	assert.NoError(t, err, "数据库连接不通")
}
