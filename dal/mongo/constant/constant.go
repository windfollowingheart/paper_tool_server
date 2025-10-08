package constant

const (
	UserCollectionName      = "user"
	AgentTaskCollectionName = "agent_task"
)

const (
	UserCollectionPrefix      = "user_"
	AgentTaskCollectionPrefix = "agent_task_"
)

// agent task type
const (
	AgentTaskTypeExtractKnowledge  = "extract_knowledge"
	AgentTaskTypeGenerateWritePlan = "generate_write_plan"
	AgentTaskTypeWritePaperReview  = "write_paper_review"

	AgentTaskTypeQueryKnowledge = "query_knowledge"
	AgentTaskTypeAddKnowledge   = "add_knowledge"
	AgentTaskTypeSearchArxiv    = "search_arxiv"
	AgentTaskTypeParsePDF       = "parse_pdf"
)

// agent task status
const (
	AgentTaskStatusCreated = "created"
	AgentTaskStatusRunning = "running"
	AgentTaskStatusSuccess = "success"
	AgentTaskStatusFailed  = "failed"
)

// agent step status
const (
	AgentStepStatusStarted = "started"
	AgentStepStatusRunning = "running"
	AgentStepStatusSuccess = "success"
	AgentStepStatusFailed  = "failed"
)
