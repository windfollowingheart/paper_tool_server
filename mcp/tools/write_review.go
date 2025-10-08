package tools

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	json "github.com/bytedance/sonic"
	"github.com/mark3labs/mcp-go/mcp"
)

func WriteReviewHandler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 解析参数
	var writeReviewReq WriteReviewRequest
	log.Println(req.Params.Arguments)
	argumentsStr, err := constructArgsToString(req.Params.Arguments)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(argumentsStr), &writeReviewReq); err != nil {
		return nil, err
	}
	writeReviewReq.InputKnowledgeTaskID = fixTaskID(writeReviewReq.InputKnowledgeTaskID)
	writeReviewReq.InputPlanTaskID = fixTaskID(writeReviewReq.InputPlanTaskID)

	reqBody, err := json.Marshal(&writeReviewReq)
	if err != nil {
		return nil, err
	}
	url := endpoint + "/agent/write_paper_review"
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("AccountID", "111")
	httpReq.Header.Set("Content-Type", "application/json")

	// 发起http请求
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("write paper review http status code not ok")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var writeReviewResp WriteReviewResponse
	if err = json.Unmarshal(body, &writeReviewResp); err != nil {
		return nil, err
	}

	time.Sleep(10 * time.Second)
	// 进入轮训
	getAgentTaskResultResp, err := GetAgentTaskResult(ctx, writeReviewResp.TaskID)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	for getAgentTaskResultResp.TaskStatus == "running" {
		time.Sleep(10 * time.Second)
		log.Println(getAgentTaskResultResp.TaskStatus)
		getAgentTaskResultResp, err = GetAgentTaskResult(ctx, writeReviewResp.TaskID)
		if err != nil {
			return nil, err
		}
	}
	if getAgentTaskResultResp.TaskStatus != "success" {
		return nil, errors.New("extract knowledge task status not success")
	}
	mcpResp := &MCPExtractKnowledgeResponse{
		TaskID:    writeReviewResp.TaskID,
		ResultURL: resultEndpoint + "/" + writeReviewResp.TaskID,
		Status:    getAgentTaskResultResp.TaskStatus,
	}
	mcpRespBytes, err := json.Marshal(mcpResp)
	if err != nil {
		return nil, err
	}

	return mcp.NewToolResultText(string(mcpRespBytes)), nil
}
