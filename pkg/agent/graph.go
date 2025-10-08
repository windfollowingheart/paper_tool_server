package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/ark"
	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type GraphMgr struct {
	Runnable *compose.Runnable[string, string]
}

func GetExtractKnowledgeGraph(ctx context.Context, systemPrompt string, config *ModelConfig) (*GraphMgr, error) {
	const (
		nodeKeyOfExtractKnowledgeLLM = "extract_knowledge_llm"
	)

	g := compose.NewGraph[string, string]()

	extractKnowledgeLLMLambdaNode := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {

		messages := []*schema.Message{
			{
				Role:    schema.System,
				Content: systemPrompt,
			},
			{
				Role:    schema.User,
				Content: input,
			},
		}

		// model, err := GetOllamaChatModel(ctx, config)
		model, err := GetArkChatModel(ctx, config)

		if err != nil {
			return "", err
		}
		resp, err := model.Generate(ctx, messages)
		if err != nil {
			return "", err
		}

		return resp.Content, nil
	})
	_ = g.AddLambdaNode(nodeKeyOfExtractKnowledgeLLM, extractKnowledgeLLMLambdaNode)

	_ = g.AddEdge(compose.START, nodeKeyOfExtractKnowledgeLLM)
	_ = g.AddEdge(nodeKeyOfExtractKnowledgeLLM, compose.END)

	r, err := g.Compile(ctx)
	if err != nil {
		log.Printf("Compile failed, err=%v", err)
		return nil, err
	}

	return &GraphMgr{Runnable: &r}, nil
}

func GetGenerateWritePlanGraph(ctx context.Context, systemPrompt string, parseMaxRetry int, config *ModelConfig) (*GraphMgr, error) {
	const (
		nodeKeyOfGenerateWritePlanLLM = "generate_write_plan_llm"
	)

	g := compose.NewGraph[string, string]()

	generateWritePlanLLMLambdaNode := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {
		var generateWritePlanInput GenerateWritePlanGraphInput
		if err = json.Unmarshal([]byte(input), &generateWritePlanInput); err != nil {
			return "", err
		}

		template := prompt.FromMessages(schema.Jinja2, &schema.Message{
			Role:    schema.System,
			Content: systemPrompt,
		}, &schema.Message{
			Role:    schema.User,
			Content: generateWritePlanInput.Query,
		})

		variables := map[string]any{
			"CURRENT_KNOWLEDGE": generateWritePlanInput.Knowledge,
		}
		messages, err := template.Format(context.Background(), variables)
		if err != nil {
			return "", err
		}

		model, err := ark.NewChatModel(ctx, &ark.ChatModelConfig{
			BaseURL: config.BaseURL, // 服务地址
			Region:  config.Region,  // 区域
			APIKey:  config.APIKey,  // API Key 认证
			Model:   config.Model,   // 模型端点 ID
		})

		if err != nil {
			return "", err
		}
		for i := 0; i < parseMaxRetry; i++ {
			resp, err := model.Generate(ctx, messages)
			if err != nil {
				return "", err
			}
			// 尝试解析
			plan, err := parseWritePlan(resp.Content)
			if err == nil && plan != nil && len(plan) != 0 {
				// 再marshal回去
				planStr, err := json.Marshal(plan)
				if err == nil {
					return string(planStr), err
				}
			}
		}
		return "", nil
	})

	_ = g.AddLambdaNode(nodeKeyOfGenerateWritePlanLLM, generateWritePlanLLMLambdaNode)

	_ = g.AddEdge(compose.START, nodeKeyOfGenerateWritePlanLLM)
	_ = g.AddEdge(nodeKeyOfGenerateWritePlanLLM, compose.END)

	r, err := g.Compile(ctx)
	if err != nil {
		log.Printf("Compile failed, err=%v", err)
		return nil, err
	}

	return &GraphMgr{Runnable: &r}, nil
}

func GetWriteReviewGraph(ctx context.Context, systemPrompt string, config *ModelConfig) (*GraphMgr, error) {
	const (
		nodeKeyOfWriteReviewLLM = "write_review_llm"
	)

	g := compose.NewGraph[string, string]()

	writeReviewLLMLambdaNode := compose.InvokableLambda(func(ctx context.Context, input string) (output string, err error) {
		var writeReviewInput WriteReviewGraphInput
		if err = json.Unmarshal([]byte(input), &writeReviewInput); err != nil {
			return "", err
		}
		var tasks []*WriteTask
		if err = json.Unmarshal([]byte(writeReviewInput.Tasks), &tasks); err != nil {
			return "", err
		}

		template := prompt.FromMessages(schema.Jinja2, &schema.Message{
			Role:    schema.System,
			Content: systemPrompt,
		})

		model, err := ark.NewChatModel(ctx, &ark.ChatModelConfig{
			BaseURL: config.BaseURL, // 服务地址
			Region:  config.Region,  // 区域
			APIKey:  config.APIKey,  // API Key 认证
			Model:   config.Model,   // 模型端点 ID
		})

		if err != nil {
			return "", err
		}
		currentWriteContentArr := []string{}
		for i := 0; i < len(tasks); i++ {
			task := tasks[i]
			taskStr, err := json.Marshal(task)
			if err != nil {
				return "", err
			}
			currentWriteContent := strings.Join(currentWriteContentArr, "")
			// currentWriteContent := ""
			variables := map[string]any{
				"CURRENT_KNOWLEDGE":     writeReviewInput.Knowledge,
				"CURRENT_WRITE_CONTENT": currentWriteContent,
			}
			messages, err := template.Format(context.Background(), variables)
			if err != nil {
				return "", err
			}
			messages = append(messages, &schema.Message{
				Role:    schema.User,
				Content: string(taskStr),
			})
			resp, err := model.Generate(ctx, messages)
			if err != nil {
				return "", err
			}
			currentWriteContentArr = append(currentWriteContentArr, resp.Content)
		}
		reviewContent, err := parseWriteReviewResult(currentWriteContentArr)
		if err != nil {
			return "", err
		}
		return *reviewContent, nil
	})

	_ = g.AddLambdaNode(nodeKeyOfWriteReviewLLM, writeReviewLLMLambdaNode)

	_ = g.AddEdge(compose.START, nodeKeyOfWriteReviewLLM)
	_ = g.AddEdge(nodeKeyOfWriteReviewLLM, compose.END)

	r, err := g.Compile(ctx)
	if err != nil {
		log.Printf("Compile failed, err=%v", err)
		return nil, err
	}

	return &GraphMgr{Runnable: &r}, nil
}

func parseWritePlan(plan string) ([]*WriteTask, error) {
	// 尝试解析
	var writePlan WriteTaskArray
	if err := json.Unmarshal([]byte(plan), &writePlan); err != nil {
		return nil, err
	}
	return writePlan.Tasks, nil
}

func extractKeyContent(text string, key string) []string {
	// 正则表达式模式：匹配<key>和</key>之间的内容
	// (?s) 启用单行模式，让。可以匹配换行符
	// (.*?) 非贪婪匹配，确保只匹配到第一个</key>
	pattern := "(?s)<" + key + ">(.*?)</" + key + ">"
	// 编译正则表达式
	re := regexp.MustCompile(pattern)
	// 查找所有匹配项，返回捕获组内容
	matches := re.FindAllStringSubmatch(text, -1)
	// 提取捕获组中的内容（索引 1 对应第一个捕获组）
	var results []string
	for _, match := range matches {
		if len(match) > 1 {
			results = append(results, match[1])
		}
	}
	return results
}

func parseWriteReviewResult(arr []string) (*string, error) {

	inroductionContent := ""
	relatedWorkContent := ""
	citesArr := []string{}
	for _, item := range arr {
		// var taskResult WriteTaskResult
		// item写入文件
		err := os.WriteFile("review_result.json", []byte(item), 0644)
		if err != nil {
			return nil, err
		}
		// 提取cites
		cites := extractKeyContent(item, "cites")
		content := extractKeyContent(item, "content")
		taskTypes := extractKeyContent(item, "task_type")
		if len(taskTypes) == 0 {
			continue
		}
		switch taskTypes[0] {
		case "introduction":
			inroductionContent += content[0]
		case "related_work":
			relatedWorkContent += content[0]
		}
		citesArr = append(citesArr, cites[0])
	}
	citesContent := strings.Join(citesArr, "\n")
	restemplate := `
\documentclass[lettersize,journal]{IEEEtran}
\begin{document}
\section{Introduction}
%s
\section{Related Work}
%s
\section{reference}
\begin{thebibliography}{1}
%s
\end{thebibliography}
\end{document}
`
	reviewContent := fmt.Sprintf(restemplate, inroductionContent, relatedWorkContent, citesContent)
	return &reviewContent, nil
}

func GetArkChatModel(ctx context.Context, config *ModelConfig) (*ark.ChatModel, error) {
	return ark.NewChatModel(ctx, &ark.ChatModelConfig{
		BaseURL: config.BaseURL, // 服务地址
		Region:  config.Region,  // 区域
		APIKey:  config.APIKey,  // API Key 认证
		Model:   config.Model,   // 模型端点 ID
	})
}

func GetOllamaChatModel(ctx context.Context, config *ModelConfig) (*ollama.ChatModel, error) {
	return ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
		BaseURL: config.BaseURL, // 服务地址
		Model:   config.Model,   // 模型端点 ID
		Format:  json.RawMessage(`"json"`),
	})
}
