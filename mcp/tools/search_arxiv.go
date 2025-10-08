package tools

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"

	json "github.com/bytedance/sonic"
	"github.com/mark3labs/mcp-go/mcp"
)

func SearchArxivHandler(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// 解析参数
	var searchArxivReq SearchArxivRequest
	log.Println(req.Params.Arguments)
	argumentsStr, err := constructArgsToString(req.Params.Arguments)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(argumentsStr), &searchArxivReq); err != nil {
		return nil, err
	}
	reqBody, err := json.Marshal(&searchArxivReq)
	if err != nil {
		return nil, err
	}
	url := endpoint + "/rag/search_arxiv"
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
		return nil, errors.New("search arxiv http status code not ok")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// log.Println(string(body)[:100])
	mcpResp := mcp.NewToolResultText(string(body))
	return mcpResp, nil
}
