package repo

import (
	"context"
	"paper_tool_server/dal/mongo/model"
	"time"

	db "paper_tool_server/dal/mongo/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// UserRepo 用户仓库（封装用户相关数据库操作）
type UserRepo struct {
	collection *mongo.Collection
}

var (
	UserRepoInstance *UserRepo
)

// NewUserRepo 创建仓库实例
func GetUserRepo() *UserRepo {
	if UserRepoInstance == nil {
		UserRepoInstance = &UserRepo{}
		UserRepoInstance.collection = db.GetMongoDB().Collection((&model.UserPO{}).CollectionName())
	}
	return UserRepoInstance
}

func (r *UserRepo) GetListByRecordUUID(ctx context.Context, recordUUID string) ([]*model.UserPO, error) {
	var user []*model.UserPO
	// 不包含已删除的
	cur, err := r.collection.Find(ctx, bson.M{"record_uuid": recordUUID, "deleted_at": 0})
	if err != nil {
		return nil, err
	}
	if err := cur.All(ctx, &user); err != nil {
		return nil, err
	}
	return user, nil
}

// 分页查询
func (r *UserRepo) GetListByAccountID(ctx context.Context, accountID string, page, pageSize int) ([]*model.UserPO, error) {
	var user []*model.UserPO
	// 不包含已删除的
	cur, err := r.collection.Find(ctx, bson.M{"account_id": accountID, "deleted_at": 0},
		options.Find().SetLimit(int64(pageSize)).SetSkip(int64(page-1)).SetSort(bson.M{"update_at": -1}))
	if err != nil {
		return nil, err
	}
	if err := cur.All(ctx, &user); err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepo) InsertList(ctx context.Context, userPOList []*model.UserPO) error {
	// 将 []*model.UserPO 转换为 []interface{}
	docs := make([]interface{}, len(userPOList))
	for i, v := range userPOList {
		docs[i] = v
	}
	_, err := r.collection.InsertMany(ctx, docs)
	if err != nil {
		return err
	}
	return nil
}

func (r *UserRepo) UpdateOneByRecordUUID(ctx context.Context, recordUUID string, userPO *model.UserPO) error {

	update := bson.M{
		"$set": bson.M{
			"username":   userPO.Username,
			"password":   userPO.Password,
			"age":        userPO.Age,
			"updated_at": userPO.UpdatedAt,
		},
	}
	_, err := r.collection.UpdateOne(ctx, bson.M{"record_uuid": recordUUID}, update)
	if err != nil {
		return err
	}
	return nil
}

func (r *UserRepo) DeleteListByRecordUUID(ctx context.Context, recordUUID string) error {
	// 软删除
	update := bson.M{
		"$set": bson.M{
			"deleted_at": time.Now().Unix(),
		},
	}
	_, err := r.collection.UpdateMany(ctx, bson.M{"record_uuid": recordUUID}, update)
	if err != nil {
		return err
	}
	return nil
}
