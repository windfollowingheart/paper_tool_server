package middleware

import (
	"context"
	"paper_tool_server/biz/constant"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// 中间件， 从请求头提取accountid并设置到context
func ExtractAccountIDMiddleware(ctx context.Context, c *app.RequestContext) {
	path := string(c.Path())
	if strings.HasPrefix(path, "/agent/query_agent_task_result") {
		// 直接执行后续处理，跳过中间件逻辑
		c.Next(ctx)
		return
	}
	accountID := c.Request.Header.Get("AccountID")
	if accountID == "" {
		c.JSON(consts.StatusBadRequest, utils.H{
			"message": "account_id is required",
		})
		c.Abort()
		return
	}
	ctx = context.WithValue(ctx, constant.AccountIDKey, accountID)
	c.Next(ctx)
}
