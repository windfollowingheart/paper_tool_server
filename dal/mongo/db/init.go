package db

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	Client   *mongo.Client   // MongoDB客户端
	Database *mongo.Database // 数据库实例
)

// Init 初始化MongoDB连接
func InitDAL(cfg *Config) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.DialTimeout)*time.Second)
	defer cancel()

	// 配置客户端选项
	uri := "mongodb://localhost:27017/"
	clientOpts := options.Client().ApplyURI(uri)
	clientOpts.SetMaxPoolSize(uint64(cfg.MaxPool))
	clientOpts.SetMinPoolSize(uint64(cfg.MinPool))
	clientOpts.SetTimeout(time.Duration(cfg.DialTimeout) * time.Second) // 设置 DialTimeout

	// 创建客户端
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		panic(err)
	}

	// 验证连接
	if err := client.Ping(ctx, nil); err != nil {
		panic(err)
	}

	// 保存客户端和数据库实例
	Client = client
	Database = client.Database(cfg.Database)
}

// Close 关闭MongoDB连接
func Close() error {
	if Client != nil {
		return Client.Disconnect(context.Background())
	}
	return nil
}

func GetMongoClient() *mongo.Client {
	return Client
}

func GetMongoDB() *mongo.Database {
	return Database
}
