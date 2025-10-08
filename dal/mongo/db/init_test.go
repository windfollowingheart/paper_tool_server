package db

import (
	"testing"

	"github.com/stretchr/testify/assert" // 推荐使用testify简化断言
)

// TestInit 测试数据库连接初始化
func TestInitDAL(t *testing.T) {
	// 测试环境配置（可从环境变量或测试配置文件读取）
	testCfg := Config{
		URI:         "mongodb://%s:%s@10.37.15.137:27017/?authSource=admin&retryWrites=true&directConnection=true",
		Username:    "admin",
		Password:    "123456",
		Database:    "feilian_dlp",
		DialTimeout: 10,
		MaxPool:     10,
		MinPool:     10,
	}

	// 初始化连接
	InitDAL(&testCfg)

	// 验证连接是否有效
	client := GetMongoClient()
	assert.NotNil(t, client, "MongoDB客户端未初始化")

	// 验证数据库实例是否正确
	db := GetMongoDB()
	assert.NotNil(t, db, "数据库实例未初始化")
	assert.Equal(t, testCfg.Database, db.Name(), "数据库名不匹配")
}
