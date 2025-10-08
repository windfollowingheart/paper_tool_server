package model

import (
	"paper_tool_server/dal/mongo/constant"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User 对应数据库users表
type UserPO struct {
	ObjectID   primitive.ObjectID `bson:"_id,omitempty"`
	RecordUUID string             `bson:"record_uuid,omitempty"`
	AccountID  string             `bson:"account_id,omitempty"`
	Username   string             `bson:"username,omitempty"`
	Password   string             `bson:"password,omitempty"`
	Age        int                `bson:"age,omitempty"`
	CreatedAt  int64              `bson:"created_at,omitempty"`
	UpdatedAt  int64              `bson:"updated_at,omitempty"`
	DeletedAt  int64              `bson:"deleted_at"` // 软删除
}

// CollectionName 自定义表名
func (u *UserPO) CollectionName() string {
	return constant.UserCollectionName
}

// 生成RecordUUID
func (u *UserPO) NewRecordUUID() string {
	return constant.UserCollectionPrefix + primitive.NewObjectID().Hex()
}
