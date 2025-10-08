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

func ExtractKnowledgeHandler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 解析参数
	var extractKnowledgeReq ExtractKnowledgeRequest
	log.Println(req.Params.Arguments)
	argumentsStr, err := constructArgsToString(req.Params.Arguments)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(argumentsStr), &extractKnowledgeReq); err != nil {
		return nil, err
	}
	extractKnowledgeReq.InputTaskID = fixTaskID(extractKnowledgeReq.InputTaskID)
	reqBody, err := json.Marshal(&extractKnowledgeReq)
	if err != nil {
		return nil, err
	}
	url := endpoint + "/agent/extract_knowledge"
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
		return nil, errors.New("extract knowledge http status code not ok")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var extractKnowledgeResp ExtractKnowledgeResponse
	if err = json.Unmarshal(body, &extractKnowledgeResp); err != nil {
		return nil, err
	}

	time.Sleep(10 * time.Second)
	// 进入轮训
	getAgentTaskResultResp, err := GetAgentTaskResult(ctx, extractKnowledgeResp.TaskID)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	for getAgentTaskResultResp.TaskStatus == "running" {
		time.Sleep(10 * time.Second)
		log.Println(getAgentTaskResultResp.TaskStatus)
		getAgentTaskResultResp, err = GetAgentTaskResult(ctx, extractKnowledgeResp.TaskID)
		if err != nil {
			return nil, err
		}
	}
	if getAgentTaskResultResp.TaskStatus != "success" {
		return nil, errors.New("extract knowledge task status not success")
	}
	mcpResp := &MCPExtractKnowledgeResponse{
		TaskID:    extractKnowledgeResp.TaskID,
		ResultURL: resultEndpoint + "/" + extractKnowledgeResp.TaskID,
		Status:    getAgentTaskResultResp.TaskStatus,
	}
	mcpRespBytes, err := json.Marshal(mcpResp)
	if err != nil {
		return nil, err
	}

	return mcp.NewToolResultText(string(mcpRespBytes)), nil
}
