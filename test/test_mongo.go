package main

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// 连接字符串
	uri := "mongodb://localhost:27017/"

	// 设置连接选项，包括超时时间
	clientOptions := options.Client().ApplyURI(uri)
	clientOptions.SetTimeout(10 * time.Second) // 设置 DialTimeout

	// 连接到 MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}

	// 验证连接
	err = client.Ping(ctx, nil)
	if err != nil {
		fmt.Printf("验证连接失败: %v\n", err)
		return
	}

	fmt.Println("成功连接到 MongoDB")

	// 获取数据库引用
	db := client.Database("paper_agent")
	fmt.Printf("已选择数据库: %s\n", db.Name())

	// 在这里可以进行后续的数据库操作...

	// 关闭连接
	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()
}
