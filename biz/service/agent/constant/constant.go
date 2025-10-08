package constant

type ExtractKnowledgeRequest struct {
	Content     string `json:"content"`
	InputTaskID string `json:"input_task_id"` // 输入为之前任务的结果，通过input_task_id查询对应任务的task_result作为该任务的输入
}

type ExtractKnowledgeResponse struct {
	TaskID string `json:"task_id"`
}

type GenerateWritePlanRequest struct {
	Query                string `json:"query"`
	Knowledge            string `json:"knowledge"`
	InputKnowledgeTaskID string `json:"input_knowledge_task_id"` // 从query_knowledge获取结果
}

type GenerateWritePlanResponse struct {
	TaskID string `json:"task_id"`
}

type WriteReviewRequest struct {
	Tasks                string `json:"tasks"`
	Knowledge            string `json:"knowledge"`
	InputPlanTaskID      string `json:"input_plan_task_id"`      // 从generate_write_plan获取结果
	InputKnowledgeTaskID string `json:"input_knowledge_task_id"` // 从query_knowledge获取结果
}

type WriteReviewResponse struct {
	TaskID string `json:"task_id"`
}

type GetAgentTaskResultRequest struct {
	TaskID string `json:"task_id"`
}

type GetAgentTaskResultResponse struct {
	TaskID     string `json:"task_id"`
	TaskType   string `json:"task_type"`
	TaskInput  string `json:"task_input"`
	TaskStatus string `json:"task_status"`
	TaskResult string `json:"task_result"`
}

type QueryAgentTaskResultRequest struct {
	TaskID string `json:"task_id"`
}

const (
	DefaultThreadPoolChannelSize = 100
)
