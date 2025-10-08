package agent

import (
	"context"
	"errors"
	"log"
	"paper_tool_server/biz/config"
	"paper_tool_server/biz/service/agent/constant"
	rag_constant "paper_tool_server/biz/service/rag/constant"
	mongo_constant "paper_tool_server/dal/mongo/constant"
	"paper_tool_server/dal/mongo/model"
	"paper_tool_server/dal/mongo/repo"
	graph "paper_tool_server/pkg/agent"
	"paper_tool_server/pkg/threadpool"
	"time"

	rag_service "paper_tool_server/biz/service/rag"

	json "github.com/bytedance/sonic"
)

type AgentService struct {
	AgentTaskRepo             *repo.AgentTaskRepo
	ExtractKnowledgeGraphMgr  *graph.GraphMgr
	GenerateWritePlanGraphMgr *graph.GraphMgr
	WriteReviewGraphMgr       *graph.GraphMgr
	ThreadPool                *threadpool.ThreadPool
}

var (
	agentService *AgentService
	threadPool   *threadpool.ThreadPool
)

func InitThreadPool() {
	threadPool = threadpool.NewThreadPool(GetAgentTaskHandlerMap(), config.GetServerGlobalConfig().ThreadPoolConfig.ChannelSize)
	err := threadPool.AddWorker(config.GetServerGlobalConfig().ThreadPoolConfig.WorkerNum)
	if err != nil {
		panic(err)
	}
	log.Println("threadPool init success")
}

func InitAgentService() {
	agentService = &AgentService{
		AgentTaskRepo: repo.GetAgentTaskRepo(),
	}
	extractKnowledgeModelConfig := &graph.ModelConfig{
		BaseURL: config.GetModelConfig().Doubao_Seed_1_6.ModelConfig.VolcengineMaasConfig.EndpointHost,
		Region:  config.GetModelConfig().Doubao_Seed_1_6.ModelConfig.VolcengineMaasConfig.EndpointID,
		APIKey:  config.GetModelConfig().Doubao_Seed_1_6.ModelConfig.VolcengineMaasConfig.APIKey,
		Model:   config.GetModelConfig().Doubao_Seed_1_6.ModelConfig.VolcengineMaasConfig.EndpointID,
	}

	extractKnowledgeGraphMgr, err := graph.GetExtractKnowledgeGraph(context.Background(), config.GetAgentSystemPromptConfig().ExtractKnowledgeSystemPrompt, extractKnowledgeModelConfig)
	if err != nil {
		panic(err)
	}
	agentService.ExtractKnowledgeGraphMgr = extractKnowledgeGraphMgr

	generateWritePlanModelConfig := &graph.ModelConfig{
		BaseURL: config.GetModelConfig().Doubao_1_5_pro_32k.ModelConfig.VolcengineMaasConfig.EndpointHost,
		Region:  config.GetModelConfig().Doubao_1_5_pro_32k.ModelConfig.VolcengineMaasConfig.EndpointID,
		APIKey:  config.GetModelConfig().Doubao_1_5_pro_32k.ModelConfig.VolcengineMaasConfig.APIKey,
		Model:   config.GetModelConfig().Doubao_1_5_pro_32k.ModelConfig.VolcengineMaasConfig.EndpointID,
	}
	generateWritePlanGraphMgr, err := graph.GetGenerateWritePlanGraph(context.Background(), config.GetAgentSystemPromptConfig().GenerateWritePlanSystemPrompt, 3, generateWritePlanModelConfig)
	if err != nil {
		panic(err)
	}
	agentService.GenerateWritePlanGraphMgr = generateWritePlanGraphMgr

	writeReviewModelConfig := &graph.ModelConfig{
		BaseURL: config.GetModelConfig().Doubao_1_5_pro_32k.ModelConfig.VolcengineMaasConfig.EndpointHost,
		Region:  config.GetModelConfig().Doubao_1_5_pro_32k.ModelConfig.VolcengineMaasConfig.EndpointID,
		APIKey:  config.GetModelConfig().Doubao_1_5_pro_32k.ModelConfig.VolcengineMaasConfig.APIKey,
		Model:   config.GetModelConfig().Doubao_1_5_pro_32k.ModelConfig.VolcengineMaasConfig.EndpointID,
	}
	writeReviewGraphMgr, err := graph.GetWriteReviewGraph(context.Background(), config.GetAgentSystemPromptConfig().WriteReviewSystemPrompt, writeReviewModelConfig)
	if err != nil {
		panic(err)
	}
	agentService.WriteReviewGraphMgr = writeReviewGraphMgr

	// 线程池
	agentService.ThreadPool = threadPool
}

func GetAgentService() *AgentService {
	if agentService == nil {
		InitAgentService()
	}
	return agentService
}

func (s *AgentService) GetAgentTaskResult(ctx context.Context, taskID string, accountID string) (*constant.GetAgentTaskResultResponse, error) {
	agentTaskPOList, err := s.AgentTaskRepo.GetListByRecordUUID(ctx, taskID, accountID)
	if err != nil {
		return nil, err
	}
	if len(agentTaskPOList) == 0 {
		return nil, errors.New("task not found")
	}
	agentTaskPO := agentTaskPOList[0]
	return &constant.GetAgentTaskResultResponse{
		TaskID:     agentTaskPO.RecordUUID,
		TaskStatus: agentTaskPO.Status,
		TaskType:   agentTaskPO.TaskType,
		TaskInput:  agentTaskPO.TaskInput,
		TaskResult: agentTaskPO.TaskOutput,
	}, nil
}

func (s *AgentService) CreateExtractKnowledgeTask(ctx context.Context, req *constant.ExtractKnowledgeRequest, accountID string) (*constant.ExtractKnowledgeResponse, error) {
	if req.InputTaskID != "" {
		inputTask, err := s.GetAgentTaskResult(ctx, req.InputTaskID, accountID)
		if err != nil {
			return nil, err
		}
		req.Content = inputTask.TaskResult
	}

	agentTask := &model.AgentTaskPO{
		RecordUUID: (&model.AgentTaskPO{}).NewRecordUUID(),
		AccountID:  accountID,
		TaskType:   mongo_constant.AgentTaskTypeExtractKnowledge,
		Status:     mongo_constant.AgentTaskStatusCreated,
		TaskInput:  req.Content,
		CreatedAt:  time.Now().UnixMicro(),
		UpdatedAt:  time.Now().UnixMicro(),
	}
	err := s.AgentTaskRepo.InsertList(ctx, []*model.AgentTaskPO{agentTask})
	if err != nil {
		return nil, err
	}
	err = s.ThreadPool.SubmitJob(threadpool.Job{
		Type:      mongo_constant.AgentTaskTypeExtractKnowledge,
		TaskID:    agentTask.RecordUUID,
		AccountID: accountID,
	})
	if err != nil {
		return nil, err
	}
	return &constant.ExtractKnowledgeResponse{
		TaskID: agentTask.RecordUUID,
	}, nil
}

func (s *AgentService) CreateGenerateWritePlanTask(ctx context.Context, req *constant.GenerateWritePlanRequest, accountID string) (*constant.GenerateWritePlanResponse, error) {
	if req.InputKnowledgeTaskID != "" {
		isnputKnowledgeTaskID, err := s.GetAgentTaskResult(ctx, req.InputKnowledgeTaskID, accountID)
		if err != nil {
			return nil, err
		}
		req.Knowledge = isnputKnowledgeTaskID.TaskResult
	}
	input, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	agentTask := &model.AgentTaskPO{
		RecordUUID: (&model.AgentTaskPO{}).NewRecordUUID(),
		AccountID:  accountID,
		TaskType:   mongo_constant.AgentTaskTypeGenerateWritePlan,
		Status:     mongo_constant.AgentTaskStatusCreated,
		TaskInput:  string(input),
		CreatedAt:  time.Now().UnixMicro(),
		UpdatedAt:  time.Now().UnixMicro(),
	}
	err = s.AgentTaskRepo.InsertList(ctx, []*model.AgentTaskPO{agentTask})
	if err != nil {
		return nil, err
	}
	err = s.ThreadPool.SubmitJob(threadpool.Job{
		Type:      mongo_constant.AgentTaskTypeGenerateWritePlan,
		TaskID:    agentTask.RecordUUID,
		AccountID: accountID,
	})
	if err != nil {
		return nil, err
	}
	return &constant.GenerateWritePlanResponse{
		TaskID: agentTask.RecordUUID,
	}, nil
}

func (s *AgentService) CreateWriteReviewTask(ctx context.Context, req *constant.WriteReviewRequest, accountID string) (*constant.WriteReviewResponse, error) {
	if req.InputPlanTaskID != "" {
		inputPlanTask, err := s.GetAgentTaskResult(ctx, req.InputPlanTaskID, accountID)
		if err != nil {
			return nil, err
		}
		req.Tasks = inputPlanTask.TaskResult
	}
	if req.InputKnowledgeTaskID != "" {
		inputKnowledgeTask, err := s.GetAgentTaskResult(ctx, req.InputKnowledgeTaskID, accountID)
		if err != nil {
			return nil, err
		}
		req.Knowledge = inputKnowledgeTask.TaskResult
	}
	input, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	agentTask := &model.AgentTaskPO{
		RecordUUID: (&model.AgentTaskPO{}).NewRecordUUID(),
		AccountID:  accountID,
		TaskType:   mongo_constant.AgentTaskTypeWritePaperReview,
		Status:     mongo_constant.AgentTaskStatusCreated,
		TaskInput:  string(input),
		CreatedAt:  time.Now().UnixMicro(),
		UpdatedAt:  time.Now().UnixMicro(),
	}
	err = s.AgentTaskRepo.InsertList(ctx, []*model.AgentTaskPO{agentTask})
	if err != nil {
		return nil, err
	}
	err = s.ThreadPool.SubmitJob(threadpool.Job{
		Type:      mongo_constant.AgentTaskTypeGenerateWritePlan,
		TaskID:    agentTask.RecordUUID,
		AccountID: accountID,
	})
	if err != nil {
		return nil, err
	}
	return &constant.WriteReviewResponse{
		TaskID: agentTask.RecordUUID,
	}, nil
}

func (s *AgentService) CreateParsePDFTask(ctx context.Context, req *rag_constant.ParsePDFRequest, accountID string) (*constant.WriteReviewResponse, error) {

	agentTask := &model.AgentTaskPO{
		RecordUUID: (&model.AgentTaskPO{}).NewRecordUUID(),
		AccountID:  accountID,
		TaskType:   mongo_constant.AgentTaskTypeParsePDF,
		Status:     mongo_constant.AgentTaskStatusCreated,
		TaskInput:  string(req.PDFURL),
		CreatedAt:  time.Now().UnixMicro(),
		UpdatedAt:  time.Now().UnixMicro(),
	}
	err := s.AgentTaskRepo.InsertList(ctx, []*model.AgentTaskPO{agentTask})
	if err != nil {
		return nil, err
	}
	err = s.ThreadPool.SubmitJob(threadpool.Job{
		Type:      mongo_constant.AgentTaskTypeParsePDF,
		TaskID:    agentTask.RecordUUID,
		AccountID: accountID,
	})
	if err != nil {
		return nil, err
	}
	return &constant.WriteReviewResponse{
		TaskID: agentTask.RecordUUID,
	}, nil
}

func (s *AgentService) CreateAddKnowledgeTask(ctx context.Context, req *rag_constant.AddKnowledgeRequest, accountID string) (*constant.WriteReviewResponse, error) {

	if req.InputTaskID != "" {
		inputTask, err := s.GetAgentTaskResult(ctx, req.InputTaskID, accountID)
		if err != nil {
			return nil, err
		}
		req.KnowledgeList = []*string{
			&inputTask.TaskResult,
		}
	}
	input, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	agentTask := &model.AgentTaskPO{
		RecordUUID: (&model.AgentTaskPO{}).NewRecordUUID(),
		AccountID:  accountID,
		TaskType:   mongo_constant.AgentTaskTypeAddKnowledge,
		Status:     mongo_constant.AgentTaskStatusCreated,
		TaskInput:  string(input),
		CreatedAt:  time.Now().UnixMicro(),
		UpdatedAt:  time.Now().UnixMicro(),
	}
	err = s.AgentTaskRepo.InsertList(ctx, []*model.AgentTaskPO{agentTask})
	if err != nil {
		return nil, err
	}
	err = s.ThreadPool.SubmitJob(threadpool.Job{
		Type:      mongo_constant.AgentTaskTypeAddKnowledge,
		TaskID:    agentTask.RecordUUID,
		AccountID: accountID,
	})
	if err != nil {
		return nil, err
	}
	return &constant.WriteReviewResponse{
		TaskID: agentTask.RecordUUID,
	}, nil
}

func (s *AgentService) CreateQueryKnowledgeTask(ctx context.Context, req *rag_constant.QueryKnowledgeRequest, accountID string) (*constant.WriteReviewResponse, error) {

	input, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	agentTask := &model.AgentTaskPO{
		RecordUUID: (&model.AgentTaskPO{}).NewRecordUUID(),
		AccountID:  accountID,
		TaskType:   mongo_constant.AgentTaskTypeQueryKnowledge,
		Status:     mongo_constant.AgentTaskStatusCreated,
		TaskInput:  string(input),
		CreatedAt:  time.Now().UnixMicro(),
		UpdatedAt:  time.Now().UnixMicro(),
	}
	err = s.AgentTaskRepo.InsertList(ctx, []*model.AgentTaskPO{agentTask})
	if err != nil {
		return nil, err
	}
	err = s.ThreadPool.SubmitJob(threadpool.Job{
		Type:      mongo_constant.AgentTaskTypeQueryKnowledge,
		TaskID:    agentTask.RecordUUID,
		AccountID: accountID,
	})
	if err != nil {
		return nil, err
	}
	return &constant.WriteReviewResponse{
		TaskID: agentTask.RecordUUID,
	}, nil
}

func GetAgentTaskHandlerMap() map[string]func(job threadpool.Job) {
	handlerMap := map[string]func(job threadpool.Job){
		mongo_constant.AgentTaskTypeExtractKnowledge:  RunTask,
		mongo_constant.AgentTaskTypeGenerateWritePlan: RunTask,
		mongo_constant.AgentTaskTypeWritePaperReview:  RunTask,
		mongo_constant.AgentTaskTypeParsePDF:          RunTask,
		mongo_constant.AgentTaskTypeAddKnowledge:      RunTask,
		mongo_constant.AgentTaskTypeQueryKnowledge:    RunTask,
	}
	return handlerMap
}

func RunTask(job threadpool.Job) {
	// 1. 从数据库中查询任务
	taskID := job.TaskID
	if taskID == "" {
		log.Printf("task_id not found in job params")
	}
	ctx := context.Background()
	agentTaskPOList, err := agentService.AgentTaskRepo.GetListByRecordUUID(ctx, taskID, job.AccountID)
	if err != nil {
		log.Printf("get task failed, taskID=%s, err=%v", taskID, err)
	}
	// 检查任务列表是否为空
	if len(agentTaskPOList) == 0 {
		log.Printf("task not found, taskID=%s", taskID)
	}
	switch agentTaskPOList[0].TaskType {
	case mongo_constant.AgentTaskTypeExtractKnowledge:
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusRunning
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			return
		}

		resp, err := (*agentService.ExtractKnowledgeGraphMgr.Runnable).Invoke(ctx, agentTaskPOList[0].TaskInput)
		if err != nil {
			log.Printf("extract knowledge failed, taskID=%s, err=%v", taskID, err)

			agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusFailed
			agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
			err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
			if err != nil {
				log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			}
			return
		}
		agentTaskPOList[0].TaskOutput = resp
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusSuccess
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
		}
	case mongo_constant.AgentTaskTypeGenerateWritePlan:
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusRunning
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			return
		}

		resp, err := (*agentService.GenerateWritePlanGraphMgr.Runnable).Invoke(ctx, agentTaskPOList[0].TaskInput)
		if err != nil {
			log.Printf("generate write plan failed, taskID=%s, err=%v", taskID, err)

			agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusFailed
			agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
			err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
			if err != nil {
				log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			}
			return
		}
		agentTaskPOList[0].TaskOutput = resp
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusSuccess
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
		}
	case mongo_constant.AgentTaskTypeWritePaperReview:
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusRunning
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			return
		}

		resp, err := (*agentService.WriteReviewGraphMgr.Runnable).Invoke(ctx, agentTaskPOList[0].TaskInput)
		if err != nil {
			log.Printf("write review failed, taskID=%s, err=%v", taskID, err)

			agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusFailed
			agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
			err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
			if err != nil {
				log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			}
			return
		}
		agentTaskPOList[0].TaskOutput = resp
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusSuccess
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
		}
	case mongo_constant.AgentTaskTypeParsePDF:
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusRunning
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			return
		}
		resp, err := rag_service.GetRAGService().ParsePDF(ctx, &rag_constant.ParsePDFRequest{
			PDFURL: agentTaskPOList[0].TaskInput,
		})
		if err != nil {
			log.Printf("parse pdf failed, taskID=%s, err=%v", taskID, err)

			agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusFailed
			agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
			err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
			if err != nil {
				log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			}
			return
		}
		agentTaskPOList[0].TaskOutput = resp.Text
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusSuccess
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
		}
	case mongo_constant.AgentTaskTypeAddKnowledge:
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusRunning
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			return
		}
		addKnowledgeReq := &rag_constant.AddKnowledgeRequest{}
		err := json.Unmarshal([]byte(agentTaskPOList[0].TaskInput), &addKnowledgeReq)
		if err != nil {
			log.Printf("unmarshal add knowledge request failed, taskID=%s, err=%v", taskID, err)
			return
		}
		resp, err := rag_service.GetRAGService().AddKnowledge(ctx, addKnowledgeReq)
		if err != nil {
			log.Printf("add knowledge failed, taskID=%s, err=%v", taskID, err)

			agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusFailed
			agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
			err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
			if err != nil {
				log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			}
			return
		}
		agentTaskPOList[0].TaskOutput = resp.Message
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusSuccess
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
		}
	case mongo_constant.AgentTaskTypeQueryKnowledge:
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusRunning
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			return
		}
		queryKnowledgeReq := &rag_constant.QueryKnowledgeRequest{}
		err := json.Unmarshal([]byte(agentTaskPOList[0].TaskInput), &queryKnowledgeReq)
		if err != nil {
			log.Printf("unmarshal query knowledge request failed, taskID=%s, err=%v", taskID, err)
			return
		}
		resp, err := rag_service.GetRAGService().QueryKnowledge(ctx, queryKnowledgeReq)
		if err != nil {
			log.Printf("add knowledge failed, taskID=%s, err=%v", taskID, err)

			agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusFailed
			agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
			err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
			if err != nil {
				log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
			}
			return
		}
		knowledgeListStr, err := json.Marshal(resp.KnowledgeList)
		if err != nil {
			log.Printf("marshal knowledge list failed, taskID=%s, err=%v", taskID, err)
			return
		}
		agentTaskPOList[0].TaskOutput = string(knowledgeListStr)
		agentTaskPOList[0].Status = mongo_constant.AgentTaskStatusSuccess
		agentTaskPOList[0].UpdatedAt = time.Now().UnixMicro()
		err = agentService.AgentTaskRepo.UpdateOneByRecordUUID(ctx, agentTaskPOList[0].RecordUUID, agentTaskPOList[0])
		if err != nil {
			log.Printf("update task failed, taskID=%s, err=%v", taskID, err)
		}
	}

}

func (a *AgentService) QueryAgentTaskResult(ctx context.Context, taskID string) (*string, error) {
	agentTaskPOList, err := a.AgentTaskRepo.GetListByTaskID(ctx, taskID)
	if err != nil {
		log.Printf("get task failed, taskID=%s, err=%v", taskID, err)
	}
	// 检查任务列表是否为空
	if len(agentTaskPOList) == 0 {
		log.Printf("task not found, taskID=%s", taskID)
	}
	return &agentTaskPOList[0].TaskOutput, nil
}
