package agent

import (
	"context"
	"paper_tool_server/biz/constant"
	agent_service "paper_tool_server/biz/service/agent"
	agent_constant "paper_tool_server/biz/service/agent/constant"
	rag_constant "paper_tool_server/biz/service/rag/constant"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func GetAgentTaskResultHandler(ctx context.Context, c *app.RequestContext) {
	var req agent_constant.GetAgentTaskResultRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	agentService := agent_service.GetAgentService()
	accountID := ctx.Value(constant.AccountIDKey).(string)
	resp, err := agentService.GetAgentTaskResult(ctx, req.TaskID, accountID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	c.JSON(consts.StatusOK, resp)

}

func QueryAgentTaskResultHandler(ctx context.Context, c *app.RequestContext) {
	// 通过Param方法获取路径参数
	taskID := c.Param("task_id")

	agentService := agent_service.GetAgentService()
	resp, err := agentService.QueryAgentTaskResult(ctx, taskID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}

	// 返回包含任务ID的信息
	c.String(consts.StatusOK, *resp)
}

func ExtractKnowledgeHandler(ctx context.Context, c *app.RequestContext) {
	var req agent_constant.ExtractKnowledgeRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	accountID := ctx.Value(constant.AccountIDKey).(string)
	agentService := agent_service.GetAgentService()
	resp, err := agentService.CreateExtractKnowledgeTask(ctx, &req, accountID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	c.JSON(consts.StatusOK, resp)
}

func GenerateWritePlanHandler(ctx context.Context, c *app.RequestContext) {
	var req agent_constant.GenerateWritePlanRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	accountID := ctx.Value(constant.AccountIDKey).(string)
	agentService := agent_service.GetAgentService()
	resp, err := agentService.CreateGenerateWritePlanTask(ctx, &req, accountID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	c.JSON(consts.StatusOK, resp)
}

func WrtiePaperReviewHandler(ctx context.Context, c *app.RequestContext) {
	var req agent_constant.WriteReviewRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	accountID := ctx.Value(constant.AccountIDKey).(string)
	agentService := agent_service.GetAgentService()
	resp, err := agentService.CreateWriteReviewTask(ctx, &req, accountID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	c.JSON(consts.StatusOK, resp)

}

func ParsePDFHandler(ctx context.Context, c *app.RequestContext) {
	var req rag_constant.ParsePDFRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	accountID := ctx.Value(constant.AccountIDKey).(string)
	agentService := agent_service.GetAgentService()
	resp, err := agentService.CreateParsePDFTask(ctx, &req, accountID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	c.JSON(consts.StatusOK, resp)
}

func AddKnowledgeHandler(ctx context.Context, c *app.RequestContext) {
	var req rag_constant.AddKnowledgeRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	accountID := ctx.Value(constant.AccountIDKey).(string)
	agentService := agent_service.GetAgentService()
	resp, err := agentService.CreateAddKnowledgeTask(ctx, &req, accountID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	c.JSON(consts.StatusOK, resp)
}

func QueryKnowledgeHandler(ctx context.Context, c *app.RequestContext) {
	var req rag_constant.QueryKnowledgeRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	accountID := ctx.Value(constant.AccountIDKey).(string)
	agentService := agent_service.GetAgentService()
	resp, err := agentService.CreateQueryKnowledgeTask(ctx, &req, accountID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, utils.H{
			"message": err.Error(),
		})
		c.Abort()
		return
	}
	c.JSON(consts.StatusOK, resp)
}
