package tools

import "time"

type ExtractKnowledgeRequest struct {
	InputTaskID string `json:"input_task_id"`
}

type ExtractKnowledgeResponse struct {
	TaskID string `json:"task_id"`
}

type MCPExtractKnowledgeResponse struct {
	TaskID    string `json:"task_id"`
	ResultURL string `json:"result_url"`
	Status    string `json:"status"`
}

type GenerateWritePlanRequest struct {
	Query                string `json:"query"`
	Knowledge            string `json:"knowledge"`
	InputKnowledgeTaskID string `json:"input_knowledge_task_id"` // 从query_knowledge获取结果
}

type GenerateWritePlanResponse struct {
	TaskID string `json:"task_id"`
}

type MCPGenerateWritePlanResponse struct {
	TaskID    string `json:"task_id"`
	ResultURL string `json:"result_url"`
	Status    string `json:"status"`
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

type MCPWriteReviewResponse struct {
	TaskID    string `json:"task_id"`
	ResultURL string `json:"result_url"`
	Status    string `json:"status"`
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

type ParsePDFRequest struct {
	PDFURL string `json:"pdf_url"`
}

type ParsePDFResponse struct {
	TaskID string `json:"task_id"`
}

type MCPParsePDFResponse struct {
	TaskID    string `json:"task_id"`
	ResultURL string `json:"result_url"`
	Status    string `json:"status"`
}

type SearchArxivRequest struct {
	KeyWord   string `json:"key_word"`
	ResultNum int    `json:"result_num"`
}

type SearchArxivResponseItem struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Published time.Time `json:"published"`
	Updated   time.Time `json:"updated"`
	Authors   []string  `json:"authors"`
	Links     []string  `json:"links"`
	DOI       string    `json:"doi"`
}

type SearchArxivResponse struct {
	Items []*SearchArxivResponseItem `json:"items"`
}

type QueryKnowledgeRequest struct {
	QueryList   []*string `json:"query_list"`
	TopK        int       `json:"top_k"`
	InputTaskID string    `json:"input_task_id"`
}

type QueryKnowledgeResponse struct {
	TaskID string `json:"task_id"`
}

type MCPQueryKnowledgeResponse struct {
	TaskID    string `json:"task_id"`
	ResultURL string `json:"result_url"`
	Status    string `json:"status"`
}

type AddKnowledgeRequest struct {
	KnowledgeList []*string `json:"knowledge_list"`
	InputTaskID   string    `json:"input_task_id"`
}

type AddKnowledgeResponse struct {
	TaskID string `json:"task_id"`
}

type MCPAddKnowledgeResponse struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
}

type SleepWaitRequest struct {
	Time int `json:"time"` // 秒
}
