package agent

import (
	"paper_tool_server/biz/handler/rag"

	"github.com/cloudwego/hertz/pkg/app/server"
)

func RegisterRAGModule(r *server.Hertz) {
	ragGroup := r.Group("/rag")
	ragGroup.POST("/query_knowledge", rag.QueryKnowledgeHandler)
	ragGroup.POST("/add_knowledge", rag.AddKnowledgeHandler)
	// ragGroup.POST("/parse_pdf", rag.ParsePDFHandler)
	ragGroup.POST("/search_arxiv", rag.SearchArxivHandler)
}
