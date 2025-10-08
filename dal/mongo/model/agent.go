package model

import (
	"paper_tool_server/dal/mongo/constant"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AgentTaskPO struct {
	ObjectID   primitive.ObjectID `bson:"_id,omitempty"`
	RecordUUID string             `bson:"record_uuid,omitempty"`
	AccountID  string             `bson:"account_id,omitempty"`
	Status     string             `bson:"status,omitempty"`
	TaskType   string             `bson:"task_type,omitempty"`
	TaskInput  string             `bson:"task_input,omitempty"`
	TaskOutput string             `bson:"task_output,omitempty"`
	CreatedAt  int64              `bson:"created_at,omitempty"`
	UpdatedAt  int64              `bson:"updated_at,omitempty"`
	DeletedAt  int64              `bson:"deleted_at"` // 软删除
}

// User 对应数据库users表
// type AgentTaskPO struct {
// 	ObjectID   primitive.ObjectID `bson:"_id,omitempty"`
// 	RecordUUID string             `bson:"record_uuid,omitempty"`
// 	AccountID  string             `bson:"account_id,omitempty"`
// 	Status     string             `bson:"status,omitempty"`
// 	TaskType   string             `bson:"task_type,omitempty"`
// 	TaskSteps  []*AgentTaskStep   `bson:"task_steps"`
// 	CreatedAt  int64              `bson:"created_at,omitempty"`
// 	UpdatedAt  int64              `bson:"updated_at,omitempty"`
// 	DeletedAt  int64              `bson:"deleted_at"` // 软删除
// }

type AgentTaskStep struct {
	StepName      string `bson:"step_name"`
	StepStatus    string `bson:"step_status"`
	StepInput     string `bson:"step_input"`
	StepOutput    string `bson:"step_output"`
	StepError     string `bson:"step_error"`
	StepStartTime int64  `bson:"step_start_time"`
	StepEndTime   int64  `bson:"step_end_time"`
}

// CollectionName 自定义表名
func (u *AgentTaskPO) CollectionName() string {
	return constant.AgentTaskCollectionName
}

// 生成RecordUUID
func (u *AgentTaskPO) NewRecordUUID() string {
	return constant.AgentTaskCollectionPrefix + primitive.NewObjectID().Hex()
}
