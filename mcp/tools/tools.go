package tools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	json "github.com/bytedance/sonic"
	"github.com/mark3labs/mcp-go/mcp"
)

var (
	client http.Client = http.Client{}
)

const (
	endpoint       = "http://127.0.0.1:8080"
	resultEndpoint = "http://127.0.0.1:8080/agent/query_agent_task_result"
)

func SleepWaitToolHandler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var sleepWaitReq SleepWaitRequest
	argumentsStr, err := constructArgsToString(req.Params.Arguments)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(argumentsStr), &sleepWaitReq); err != nil {
		return nil, err
	}
	resp := fmt.Sprintf("sleep %ds success", sleepWaitReq.Time)
	time.Sleep(time.Duration(sleepWaitReq.Time) * time.Second)
	return mcp.NewToolResultText(resp), nil
}

func WritePaperHandler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolRequest, error) {
	return nil, nil
}

func constructArgsToString(args any) (string, error) {
	argsBytes, err := json.Marshal(args)
	if err != nil {
		return "", err
	}
	return string(argsBytes), nil
}

func GetAgentTaskResultHandler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolRequest, error) {
	return nil, nil
}

func GetAgentTaskResult(ctx context.Context, taskID string) (*GetAgentTaskResultResponse, error) {
	url := endpoint + "/agent/get_agent_task_result"
	reqBody, err := json.Marshal(GetAgentTaskResultRequest{
		TaskID: taskID,
	})
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(reqBody))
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
		return nil, errors.New("get agent task result http status code not ok")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var getAgentTaskResultResp GetAgentTaskResultResponse
	if err = json.Unmarshal(body, &getAgentTaskResultResp); err != nil {
		return nil, err
	}
	return &getAgentTaskResultResp, nil
}

func fixTaskID(taskID string) string {
	// 将task_task 替换为 agent_task
	return strings.ReplaceAll(taskID, "task_task", "agent_task")

}
