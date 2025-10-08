package main

import (
	"log"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/windheart/mcphub/tools"
)

type MCPServer struct {
	server *server.MCPServer
}

func NewMCPServer() *MCPServer {

	mcpServer := server.NewMCPServer(
		"example-server",
		"1.0.0",

		// server.WithResourceCapabilities(true, true),

		// server.WithPromptCapabilities(true),

		// server.WithToolCapabilities(true),
	)

	mcpServer.AddTool(mcp.NewTool("extract_knowledge",
		mcp.WithDescription("提取知识元. 会返回知识元存储的url和提取是否成功。通常先解析pdf内容，然后调用该工具进行知识提取"),
		mcp.WithString("input_task_id",
			mcp.Required(),
			mcp.Description("previous task id. 通常是解析pdf文件的任务id"),
		),
	), tools.ExtractKnowledgeHandler)

	mcpServer.AddTool(mcp.NewTool("generate_write_plan",
		mcp.WithDescription("生成论文文献综述写作计划"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("写作主题和要求相关描述"),
		),
		mcp.WithString("input_knowledge_task_id",
			mcp.Required(),
			mcp.Description("previous task id. 通常是知识库检索任务的任务id"),
		),
	), tools.GenerateWritePlanHandler)

	mcpServer.AddTool(mcp.NewTool("write_review",
		mcp.WithDescription("执行写作计, 写作文献综述"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("写作主题和要求相关描述"),
		),
		mcp.WithString("input_plan_task_id",
			mcp.Required(),
			mcp.Description("previous task id. 通常生成文献综述写作计划的任务id"),
		),
		mcp.WithString("input_knowledge_task_id",
			mcp.Required(),
			mcp.Description("previous task id. 通常是知识库检索任务的任务id"),
		),
	), tools.WriteReviewHandler)

	mcpServer.AddTool(mcp.NewTool("parse_pdf",
		mcp.WithDescription("Parse pdf file content"),
		mcp.WithString("pdf_url",
			mcp.Required(),
			mcp.Description("pdf file url"),
		),
	), tools.ParsePDFHandler)

	mcpServer.AddTool(mcp.NewTool("search_article",
		mcp.WithDescription("Search article information"),
		mcp.WithString("key_word",
			mcp.Required(),
			mcp.Description("search key word. e.g. diffusion model. notes: 1. dont't contain chinese"),
		),
		mcp.WithNumber("result_num",
			mcp.Required(),
			mcp.Description("return result num item"),
		),
	), tools.SearchArxivHandler)

	mcpServer.AddTool(mcp.NewTool("add_knowledge",
		mcp.WithDescription("将知识添加到知识库中, 通常在提取完论文知识元后进行调用"),
		mcp.WithString("input_task_id",
			mcp.Required(),
			mcp.Description("previous task id. 通常是提取知识元任务的任务id"),
		),
	), tools.AddKnowledgeHandler)

	mcpServer.AddTool(mcp.NewTool("query_knowledge",
		mcp.WithDescription("从知识库中检索知识元, 需要根据用户输入生成检索关键词"),
		mcp.WithArray("query_list",
			mcp.Required(),
			mcp.Description("检索关键词列表"),
		),
		mcp.WithNumber("top_k",
			mcp.Required(),
			mcp.Description("检索知识元的数量"),
		),
	), tools.QueryKnowledgeHandler)

	// mcpServer.AddTool(mcp.NewTool("sleep_wait",
	// 	mcp.WithDescription("Sleep wait for some time to wait for async tool call. unit: second."),
	// 	mcp.WithNumber("time",
	// 		mcp.Required(),
	// 		mcp.Description("sleep time. suggest time is 10s"),
	// 	),
	// ), tools.SleepWaitToolHandler)

	return &MCPServer{
		server: mcpServer,
	}

}

func main() {

	s := NewMCPServer()
	sseServer := s.ServeSSE("0.0.0.0:8088")
	log.Printf("SSE server listening on :8088")
	if err := sseServer.Start("0.0.0.0:8088"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func (s *MCPServer) ServeSSE(addr string) *server.SSEServer {
	return server.NewSSEServer(s.server)
}
