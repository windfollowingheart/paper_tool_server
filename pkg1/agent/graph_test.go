package agent

// import (
// 	"context"
// 	"os"
// 	"paper_tool_server/dal/mongo/db"
// 	"testing"
// )

// func TestGetExtractKnowledgeGraph(t *testing.T) {
// 	ctx := context.Background()
// 	initDAL(t)
// 	systemPath := "/Users/bytedance/Desktop/test/paper_tool_server/conf/agent/prompt/extractor_knowledge.md"
// 	systemPrompt, err := os.ReadFile(systemPath)
// 	if err != nil {
// 		t.Fatal(err)
// 	}
// 	contentPath := "/Users/bytedance/Desktop/test/paper_tool_server/pkg/agent/test_0.md"
// 	content, err := os.ReadFile(contentPath)
// 	if err != nil {
// 		t.Fatal(err)
// 	}

// 	graphMgr, err := GetExtractKnowledgeGraph(ctx, "agent_task_68c3b058ec66aee611df465f", string(systemPrompt))
// 	if err != nil {
// 		t.Fatal(err)
// 	}
// 	if graphMgr == nil {
// 		t.Fatal("graphMgr is nil")
// 	}
// 	if graphMgr.runnable == nil {
// 		t.Fatal("runnable is nil")
// 	}
// 	out, err := (*graphMgr.runnable).Invoke(ctx, string(content))
// 	if err != nil {
// 		t.Fatal(err)
// 	}
// 	if out == "" {
// 		t.Fatal("out is empty")
// 	}
// 	t.Log(out)
// }

// func initDAL(t *testing.T) {
// 	// 测试环境配置（可从环境变量或测试配置文件读取）
// 	testCfg := db.Config{
// 		URI:         "mongodb://%s:%s@10.37.15.137:27017/?authSource=admin&retryWrites=true&directConnection=true",
// 		Username:    "admin",
// 		Password:    "123456",
// 		Database:    "test",
// 		DialTimeout: 10,
// 		MaxPool:     10,
// 		MinPool:     10,
// 	}

// 	// 初始化连接
// 	err := db.InitDAL(&testCfg)
// 	if err != nil {
// 		t.Fatal(err)
// 	}
// }
