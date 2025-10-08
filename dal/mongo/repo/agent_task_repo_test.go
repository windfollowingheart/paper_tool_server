package repo

import (
	"context"
	"encoding/json"
	"os"
	"paper_tool_server/dal/mongo/constant"
	db "paper_tool_server/dal/mongo/db"
	"paper_tool_server/dal/mongo/model"
	"testing"
)

func TestAgentTaskRepo_GetByRecordUUID(t *testing.T) {
	initDAL(t)
	defer db.Close()

	repo := GetAgentTaskRepo()
	ctx := context.Background()
	recordUUID := "agent_task_68bb08f3aa8711fa4780cf38"

	agentTaskList, err := repo.GetListByRecordUUID(ctx, recordUUID, "")
	if err != nil {
		t.Fatal(err)
	}
	if agentTaskList == nil {
		t.Fatal("agentTaskList is nil")
	}
}

func TestAgentTaskRepo_InsertList(t *testing.T) {
	initDAL(t)
	defer db.Close()

	repo := GetAgentTaskRepo()
	ctx := context.Background()
	contentPath := "/Users/bytedance/Desktop/test/paper_tool_server/pkg/agent/test_0.md"
	content, err := os.ReadFile(contentPath)
	if err != nil {
		t.Fatal(err)
	}
	extractKnowledgeInput := &ExtractKnowledgeGraphInput{
		Content: string(content),
	}
	extractKnowledgeInputBytes, err := json.Marshal(extractKnowledgeInput)
	if err != nil {
		t.Fatal(err)
	}
	agentTaskList := []*model.AgentTaskPO{
		{
			Status:     constant.AgentTaskStatusCreated,
			TaskType:   constant.AgentTaskTypeExtractKnowledge,
			RecordUUID: (&model.AgentTaskPO{}).NewRecordUUID(),
			TaskInput:  string(extractKnowledgeInputBytes),
			AccountID:  "123456",
		},
	}
	err = repo.InsertList(ctx, agentTaskList)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAgentTaskRepo_UpdateListByRecordUUID(t *testing.T) {
	initDAL(t)
	defer db.Close()
	repo := GetAgentTaskRepo()
	ctx := context.Background()
	accountID := "123456"
	// 先查
	agentTaskList, err := repo.GetListByAccountID(ctx, accountID, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if agentTaskList == nil {
		t.Fatal("userList is nil")
	}
	// 改
	agentTaskList[0].Status = constant.AgentStepStatusSuccess
	err = repo.UpdateOneByRecordUUID(ctx, agentTaskList[0].RecordUUID, agentTaskList[0])
	if err != nil {
		t.Fatal(err)
	}
}

func TestAgentTaskRepo_DeleteListByRecordUUID(t *testing.T) {
	initDAL(t)
	defer db.Close()
	repo := GetAgentTaskRepo()
	ctx := context.Background()
	accountID := "123456"
	// 先查
	agentTaskList, err := repo.GetListByAccountID(ctx, accountID, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if agentTaskList == nil {
		t.Fatal("agentTaskList is nil")
	}
	err = repo.DeleteListByRecordUUID(ctx, agentTaskList[0].RecordUUID)
	if err != nil {
		t.Fatal(err)
	}
}
