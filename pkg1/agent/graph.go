package agent

// import (
// 	"context"
// 	"errors"
// 	"log"
// 	"time"

// 	"github.com/cloudwego/eino-ext/components/model/ark"
// 	"github.com/cloudwego/eino/compose"
// 	"github.com/cloudwego/eino/schema"

// 	agent_task_constant "paper_tool_server/dal/mongo/constant"
// 	agent_task_model "paper_tool_server/dal/mongo/model"
// 	agent_task_repo "paper_tool_server/dal/mongo/repo"

// 	json "github.com/bytedance/sonic"
// )

// type GraphMgr struct {
// 	runnable *compose.Runnable[string, string]
// }

// func GetExtractKnowledgeGraph(ctx context.Context, taskID string, systemPrompt string) (*GraphMgr, error) {
// 	const (
// 		nodeKeyOfExtractKnowledgePromptBuild = "extract_knowledge_prompt_build"
// 		nodeKeyOfExtractKnowledgeLLM         = "extract_knowledge_llm"
// 	)

// 	g := compose.NewGraph[string, string]()

// 	extractKnowledgePromptBuildLambdaNode := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {
// 		// 查数据库
// 		repo := agent_task_repo.GetAgentTaskRepo()
// 		agentTaskPO, err := repo.GetListByRecordUUID(ctx, taskID)
// 		if err != nil {
// 			return "", err
// 		}
// 		if agentTaskPO == nil {
// 			return "", errors.New("task not found")
// 		}
// 		// 判断是否创建start第一步
// 		if len(agentTaskPO.TaskSteps) == 0 {
// 			return "", errors.New("task start step is nil")
// 		}
// 		// 获取start step
// 		startStep := agentTaskPO.TaskSteps[0]
// 		var extractKnowledgeGraphInput agent_task_repo.ExtractKnowledgeGraphInput
// 		err = json.Unmarshal([]byte(startStep.StepInput), &extractKnowledgeGraphInput)
// 		if err != nil {
// 			return "", err
// 		}

// 		// 创建step
// 		step := &agent_task_model.AgentTaskStep{
// 			StepName:      nodeKeyOfExtractKnowledgeLLM,
// 			StepStatus:    agent_task_constant.AgentStepStatusRunning,
// 			StepInput:     input,
// 			StepOutput:    "",
// 			StepError:     "",
// 			StepStartTime: int64(time.Now().UnixNano()),
// 		}
// 		agentTaskPO.TaskSteps = append(agentTaskPO.TaskSteps, step)
// 		// 更新数据库
// 		repo.UpdateOneByRecordUUID(ctx, taskID, agentTaskPO)

// 		// template := prompt.FromMessages(schema.FString,
// 		// 	schema.SystemMessage(systemPrompt),
// 		// 	&schema.Message{
// 		// 		Role:    schema.User,
// 		// 		Content: extractKnowledgeGraphInput.Content,
// 		// 	},
// 		// )

// 		// variables := map[string]any{
// 		// 	"content": extractKnowledgeGraphInput.Content,
// 		// }

// 		// // 格式化模板
// 		// messages, err := template.Format(context.Background(), variables)
// 		// if err != nil {
// 		// 	return "", err
// 		// }

// 		messages := []*schema.Message{
// 			{
// 				Role:    schema.System,
// 				Content: systemPrompt,
// 			},
// 			{
// 				Role:    schema.User,
// 				Content: extractKnowledgeGraphInput.Content,
// 			},
// 		}
// 		messagesStrBytes, err := json.Marshal(messages)
// 		if err != nil {
// 			return "", err
// 		}

// 		messagesStr := string(messagesStrBytes)

// 		// 更新step
// 		step.StepOutput = messagesStr
// 		step.StepStatus = agent_task_constant.AgentStepStatusSuccess
// 		step.StepEndTime = int64(time.Now().UnixNano())
// 		agentTaskPO.TaskSteps[len(agentTaskPO.TaskSteps)-1] = step
// 		// 更新数据库
// 		repo.UpdateOneByRecordUUID(ctx, taskID, agentTaskPO)
// 		return messagesStr, nil
// 	})

// 	extractKnowledgeLLMLambdaNode := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {
// 		// 尝试将input转换为messages
// 		var inputMessages []*schema.Message
// 		err = json.Unmarshal([]byte(input), &inputMessages)
// 		if err != nil {
// 			return "", err
// 		}

// 		// 查数据库
// 		repo := agent_task_repo.GetAgentTaskRepo()
// 		agentTaskPO, err := repo.GetListByRecordUUID(ctx, taskID)
// 		if err != nil {
// 			return "", err
// 		}
// 		if agentTaskPO == nil {
// 			return "", errors.New("task not found")
// 		}
// 		// 创建step
// 		step := &agent_task_model.AgentTaskStep{
// 			StepName:      nodeKeyOfExtractKnowledgeLLM,
// 			StepStatus:    agent_task_constant.AgentStepStatusRunning,
// 			StepInput:     input,
// 			StepOutput:    "",
// 			StepError:     "",
// 			StepStartTime: int64(time.Now().UnixNano()),
// 		}
// 		agentTaskPO.TaskSteps = append(agentTaskPO.TaskSteps, step)
// 		// 更新数据库
// 		repo.UpdateOneByRecordUUID(ctx, taskID, agentTaskPO)

// 		model, err := ark.NewChatModel(ctx, &ark.ChatModelConfig{
// 			// 服务配置
// 			BaseURL: "https://ark.cn-beijing.volces.com/api/v3", // 服务地址
// 			Region:  "cn-beijing",                               // 区域

// 			// 认证配置（二选一）
// 			APIKey: "25fa1ce6-8c55-4bd5-9149-a80745339922", // API Key 认证

// 			// 模型配置
// 			Model: "ep-20250611154806-sqtln", // 模型端点 ID

// 		})

// 		if err != nil {
// 			return "", err
// 		}
// 		resp, err := model.Generate(ctx, inputMessages)
// 		if err != nil {
// 			return "", err
// 		}

// 		// 更新step
// 		step.StepOutput = resp.Content
// 		step.StepStatus = agent_task_constant.AgentTaskStatusSuccess
// 		step.StepEndTime = int64(time.Now().UnixNano())
// 		agentTaskPO.TaskSteps[len(agentTaskPO.TaskSteps)-1] = step
// 		// 更新数据库
// 		repo.UpdateOneByRecordUUID(ctx, taskID, agentTaskPO)
// 		return resp.Content, nil
// 	})
// 	_ = g.AddLambdaNode(nodeKeyOfExtractKnowledgePromptBuild, extractKnowledgePromptBuildLambdaNode)
// 	_ = g.AddLambdaNode(nodeKeyOfExtractKnowledgeLLM, extractKnowledgeLLMLambdaNode)

// 	_ = g.AddEdge(compose.START, nodeKeyOfExtractKnowledgePromptBuild)
// 	_ = g.AddEdge(nodeKeyOfExtractKnowledgePromptBuild, nodeKeyOfExtractKnowledgeLLM)
// 	_ = g.AddEdge(nodeKeyOfExtractKnowledgeLLM, compose.END)

// 	r, err := g.Compile(ctx)
// 	if err != nil {
// 		log.Printf("Compile failed, err=%v", err)
// 		return nil, err
// 	}

// 	return &GraphMgr{runnable: &r}, nil
// }
