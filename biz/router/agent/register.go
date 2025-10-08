package agent

import (
	"paper_tool_server/biz/handler/agent"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func RegisterAgentModule(r *server.Hertz) {

	agentGroup := r.Group("/agent")
	agentGroup.POST("/extract_knowledge", agent.ExtractKnowledgeHandler)
	agentGroup.POST("/generate_write_plan", agent.GenerateWritePlanHandler)
	agentGroup.POST("/write_paper_review", agent.WrtiePaperReviewHandler)
	agentGroup.POST("/get_agent_task_result", agent.GetAgentTaskResultHandler)
	agentGroup.GET("/query_agent_task_result/:task_id", agent.QueryAgentTaskResultHandler)
	agentGroup.POST("/parse_pdf", agent.ParsePDFHandler)
	agentGroup.POST("/add_knowledge", agent.AddKnowledgeHandler)
	agentGroup.POST("/query_knowledge", agent.QueryKnowledgeHandler)

}
