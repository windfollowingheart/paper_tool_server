package agent

type WriteTaskArray struct {
	Tasks []*WriteTask `json:"tasks"`
}

type WriteTask struct {
	TaskType   string      `json:"task_type"`
	TaskDetail interface{} `json:"task_detail"`
}

type GenerateWritePlanGraphInput struct {
	Query     string `json:"query"`
	Knowledge string `json:"knowledge"`
	MaxRetry  int    `json:"max_retry"`
}

type WriteReviewGraphInput struct {
	Tasks     string `json:"tasks"`
	Knowledge string `json:"knowledge"`
}

type WriteTaskResult struct {
	TaskType string   `json:"task_type"`
	Content  string   `json:"content"`
	Cites    []string `json:"cites"`
}

type ModelConfig struct {
	BaseURL string `json:"base_url"`
	Region  string `json:"region"`
	APIKey  string `json:"api_key"`
	Model   string `json:"model"`
}
