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

func AddKnowledgeHandler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 解析参数
	var addKnowledgeReq AddKnowledgeRequest
	log.Println(req.Params.Arguments)
	argumentsStr, err := constructArgsToString(req.Params.Arguments)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(argumentsStr), &addKnowledgeReq); err != nil {
		return nil, err
	}
	reqBody, err := json.Marshal(&addKnowledgeReq)
	if err != nil {
		return nil, err
	}
	url := endpoint + "/agent/add_knowledge"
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
		return nil, errors.New("add knowledge http status code not ok")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var addKnowledgeResp AddKnowledgeResponse
	if err = json.Unmarshal(body, &addKnowledgeResp); err != nil {
		return nil, err
	}

	time.Sleep(1 * time.Second)
	// 进入轮训
	getAgentTaskResultResp, err := GetAgentTaskResult(ctx, addKnowledgeResp.TaskID)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	for getAgentTaskResultResp.TaskStatus == "running" {
		time.Sleep(1 * time.Second)
		log.Println(getAgentTaskResultResp.TaskStatus)
		getAgentTaskResultResp, err = GetAgentTaskResult(ctx, addKnowledgeResp.TaskID)
		if err != nil {
			return nil, err
		}
	}
	if getAgentTaskResultResp.TaskStatus != "success" {
		return nil, errors.New("parse pdf task status not success")
	}
	mcpResp := &MCPAddKnowledgeResponse{
		TaskID: addKnowledgeResp.TaskID,
		Status: getAgentTaskResultResp.TaskStatus,
	}
	mcpRespBytes, err := json.Marshal(mcpResp)
	if err != nil {
		return nil, err
	}

	return mcp.NewToolResultText(string(mcpRespBytes)), nil
}
