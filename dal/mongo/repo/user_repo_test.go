package repo

import (
	"context"
	db "paper_tool_server/dal/mongo/db"
	"paper_tool_server/dal/mongo/model"
	"testing"
	"time"
)

func TestUserRepo_GetByRecordUUID(t *testing.T) {
	initDAL(t)
	defer db.Close()

	repo := GetUserRepo()
	ctx := context.Background()
	recordUUID := "user_68baee91d4b4c71c5ea15c36"

	userList, err := repo.GetListByRecordUUID(ctx, recordUUID)
	if err != nil {
		t.Fatal(err)
	}
	if userList == nil {
		t.Fatal("userList is nil")
	}
}

func TestUserRepo_InsertList(t *testing.T) {
	initDAL(t)
	defer db.Close()

	repo := GetUserRepo()
	ctx := context.Background()
	userList := []*model.UserPO{
		{
			Username:   "test",
			Password:   "123456",
			RecordUUID: (&model.UserPO{}).NewRecordUUID(),
			AccountID:  "123456",
			Age:        18,
			CreatedAt:  time.Now().Unix(),
			UpdatedAt:  time.Now().Unix(),
			DeletedAt:  0,
		},
	}
	err := repo.InsertList(ctx, userList)
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserRepo_UpdateListByRecordUUID(t *testing.T) {
	initDAL(t)
	defer db.Close()
	repo := GetUserRepo()
	ctx := context.Background()
	accountID := "123456"
	// 先查
	userList, err := repo.GetListByAccountID(ctx, accountID, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if userList == nil {
		t.Fatal("userList is nil")
	}
	// 改
	userList[0].Username = "test@@@2"
	err = repo.UpdateOneByRecordUUID(ctx, userList[0].RecordUUID, userList[0])
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserRepo_DeleteListByRecordUUID(t *testing.T) {
	initDAL(t)
	defer db.Close()
	repo := GetUserRepo()
	ctx := context.Background()
	accountID := "123456"
	// 先查
	userList, err := repo.GetListByAccountID(ctx, accountID, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if userList == nil {
		t.Fatal("userList is nil")
	}
	err = repo.DeleteListByRecordUUID(ctx, userList[0].RecordUUID)
	if err != nil {
		t.Fatal(err)
	}
}

func initDAL(t *testing.T) {
	// 测试环境配置（可从环境变量或测试配置文件读取）
	testCfg := db.Config{
		URI:         "mongodb://%s:%s@10.37.15.137:27017/?authSource=admin&retryWrites=true&directConnection=true",
		Username:    "admin",
		Password:    "123456",
		Database:    "test",
		DialTimeout: 10,
		MaxPool:     10,
		MinPool:     10,
	}

	// 初始化连接
	db.InitDAL(&testCfg)

}
