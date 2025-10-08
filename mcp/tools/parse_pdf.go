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

func ParsePDFHandler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 解析参数
	var parsePDFReq ParsePDFRequest
	log.Println(req.Params.Arguments)
	argumentsStr, err := constructArgsToString(req.Params.Arguments)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(argumentsStr), &parsePDFReq); err != nil {
		return nil, err
	}
	reqBody, err := json.Marshal(&parsePDFReq)
	if err != nil {
		return nil, err
	}
	url := endpoint + "/agent/parse_pdf"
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
		return nil, errors.New("parse pdf http status code not ok")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var parsePDFResp ParsePDFResponse
	if err = json.Unmarshal(body, &parsePDFResp); err != nil {
		return nil, err
	}

	time.Sleep(1 * time.Second)
	// 进入轮训
	getAgentTaskResultResp, err := GetAgentTaskResult(ctx, parsePDFResp.TaskID)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	for getAgentTaskResultResp.TaskStatus == "running" {
		time.Sleep(1 * time.Second)
		log.Println(getAgentTaskResultResp.TaskStatus)
		getAgentTaskResultResp, err = GetAgentTaskResult(ctx, parsePDFResp.TaskID)
		if err != nil {
			return nil, err
		}
	}
	if getAgentTaskResultResp.TaskStatus != "success" {
		return nil, errors.New("parse pdf task status not success")
	}
	mcpResp := &MCPParsePDFResponse{
		TaskID:    parsePDFResp.TaskID,
		ResultURL: resultEndpoint + "/" + parsePDFResp.TaskID,
		Status:    getAgentTaskResultResp.TaskStatus,
	}
	mcpRespBytes, err := json.Marshal(mcpResp)
	if err != nil {
		return nil, err
	}

	return mcp.NewToolResultText(string(mcpRespBytes)), nil
}
