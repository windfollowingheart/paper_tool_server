package repo

import (
	"context"
	"errors"
	"paper_tool_server/dal/mongo/model"
	"time"

	db "paper_tool_server/dal/mongo/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// AgentTaskRepo 用户仓库（封装用户相关数据库操作）
type AgentTaskRepo struct {
	collection *mongo.Collection
}

type ExtractKnowledgeGraphInput struct {
	Content string `bson:"content" json:"content"`
}

var (
	AgentTaskRepoInstance *AgentTaskRepo
)

// NewUserRepo 创建仓库实例
func GetAgentTaskRepo() *AgentTaskRepo {
	if AgentTaskRepoInstance == nil {
		AgentTaskRepoInstance = &AgentTaskRepo{}
		AgentTaskRepoInstance.collection = db.GetMongoDB().Collection((&model.AgentTaskPO{}).CollectionName())
	}
	return AgentTaskRepoInstance
}

func (r *AgentTaskRepo) GetListByRecordUUID(ctx context.Context, recordUUID string, accountID string) ([]*model.AgentTaskPO, error) {
	var user []*model.AgentTaskPO
	// 不包含已删除的
	cur, err := r.collection.Find(ctx, bson.M{"record_uuid": recordUUID, "deleted_at": 0, "account_id": accountID})
	if err != nil {
		return nil, err
	}
	if err := cur.All(ctx, &user); err != nil {
		return nil, err
	}
	if len(user) > 1 {
		return nil, errors.New("record_uuid not unique")
	}
	if len(user) == 0 {
		return nil, nil
	}
	return user, nil
}

func (r *AgentTaskRepo) GetListByTaskID(ctx context.Context, taskID string) ([]*model.AgentTaskPO, error) {
	var user []*model.AgentTaskPO
	// 不包含已删除的
	cur, err := r.collection.Find(ctx, bson.M{"record_uuid": taskID, "deleted_at": 0})
	if err != nil {
		return nil, err
	}
	if err := cur.All(ctx, &user); err != nil {
		return nil, err
	}
	if len(user) > 1 {
		return nil, errors.New("record_uuid not unique")
	}
	if len(user) == 0 {
		return nil, nil
	}
	return user, nil
}

// 分页查询
func (r *AgentTaskRepo) GetListByAccountID(ctx context.Context, accountID string, page, pageSize int) ([]*model.AgentTaskPO, error) {
	var user []*model.AgentTaskPO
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

func (r *AgentTaskRepo) InsertList(ctx context.Context, agentTaskPOList []*model.AgentTaskPO) error {
	docs := make([]interface{}, len(agentTaskPOList))
	for i, v := range agentTaskPOList {
		docs[i] = v
		v.CreatedAt = time.Now().UnixNano()
		v.UpdatedAt = time.Now().UnixNano()
	}
	_, err := r.collection.InsertMany(ctx, docs)
	if err != nil {
		return err
	}
	return nil
}

func (r *AgentTaskRepo) UpdateOneByRecordUUID(ctx context.Context, recordUUID string, agentTaskPO *model.AgentTaskPO) error {

	update := bson.M{
		"$set": bson.M{
			"status":      agentTaskPO.Status,
			"task_input":  agentTaskPO.TaskInput,
			"task_output": agentTaskPO.TaskOutput,
			"updated_at":  time.Now().UnixNano(),
		},
	}
	_, err := r.collection.UpdateOne(ctx, bson.M{"record_uuid": recordUUID}, update)
	if err != nil {
		return err
	}
	return nil
}

func (r *AgentTaskRepo) DeleteListByRecordUUID(ctx context.Context, recordUUID string) error {
	// 软删除
	update := bson.M{
		"$set": bson.M{
			"deleted_at": time.Now().UnixNano(),
		},
	}
	_, err := r.collection.UpdateMany(ctx, bson.M{"record_uuid": recordUUID}, update)
	if err != nil {
		return err
	}
	return nil
}
