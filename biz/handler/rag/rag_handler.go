package rag

import (
	"context"

	rag_constant "paper_tool_server/biz/service/rag/constant"

	ragService "paper_tool_server/biz/service/rag"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func QueryKnowledgeHandler(ctx context.Context, c *app.RequestContext) {
	var req rag_constant.QueryKnowledgeRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		return
	}
	resp, err := ragService.GetRAGService().QueryKnowledge(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

func AddKnowledgeHandler(ctx context.Context, c *app.RequestContext) {
	var req rag_constant.AddKnowledgeRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		return
	}
	resp, err := ragService.GetRAGService().AddKnowledge(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

func ParsePDFHandler(ctx context.Context, c *app.RequestContext) {
	var req rag_constant.ParsePDFRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		return
	}
	resp, err := ragService.GetRAGService().ParsePDF(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

func SearchArxivHandler(ctx context.Context, c *app.RequestContext) {
	var req rag_constant.SearchArxivRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		return
	}
	resp, err := ragService.GetRAGService().SearchArxiv(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		return
	}
	c.JSON(consts.StatusOK, resp)
}
