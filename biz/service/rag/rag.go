package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"paper_tool_server/biz/config"
	"paper_tool_server/biz/service/rag/constant"
)

type RAGService struct {
}

var (
	ragService *RAGService
	ragClient  http.Client
)

func InitRAGService() {
	ragService = &RAGService{}
}

func GetRAGService() *RAGService {
	if ragService == nil {
		InitRAGService()
	}
	return ragService
}

func InitRAGClient() {
	ragClient = http.Client{}
}

func (r *RAGService) QueryKnowledge(ctx context.Context, req *constant.QueryKnowledgeRequest) (*constant.QueryKnowledgeResponse, error) {
	maxTopK := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.MaxTopK
	minTopK := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.MinTopK

	if req.TopK > maxTopK {
		req.TopK = maxTopK
	}
	if req.TopK < minTopK {
		req.TopK = minTopK
	}

	chromaDBQueryKnowledgeReq := &constant.ChromaDBQueryKnowledgeRequest{
		QueryList: req.QueryList,
		TopK:      req.TopK,
	}
	reqURL := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.QueryKnowledgeURL
	reqBody, err := json.Marshal(chromaDBQueryKnowledgeReq)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequest(http.MethodPost, reqURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := ragClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("query knowledge failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	chromaDBQueryKnowledgeResp := &constant.ChromaDBQueryKnowledgeResponse{}
	err = json.Unmarshal(body, chromaDBQueryKnowledgeResp)
	if err != nil {
		return nil, err
	}
	queryKnowledgeResp := &constant.QueryKnowledgeResponse{}
	queryKnowledgeResp.KnowledgeList = chromaDBQueryKnowledgeResp.Documents

	return queryKnowledgeResp, nil
}

func (r *RAGService) AddKnowledge(ctx context.Context, req *constant.AddKnowledgeRequest) (*constant.AddKnowledgeResponse, error) {
	chromaDBAddKnowledgeReq := &constant.ChromaDBAddKnowledgeRequest{
		Documents: req.KnowledgeList,
	}
	reqURL := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.AddKnowledgeURL
	reqBody, err := json.Marshal(chromaDBAddKnowledgeReq)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest(http.MethodPost, reqURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := ragClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("add knowledge failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	chromaDBAddKnowledgeResp := &constant.ChromaDBAddKnowledgeResponse{}
	err = json.Unmarshal(body, chromaDBAddKnowledgeResp)
	if err != nil {
		return nil, err
	}
	addKnowledgeResp := &constant.AddKnowledgeResponse{}
	addKnowledgeResp.Message = chromaDBAddKnowledgeResp.Message

	return addKnowledgeResp, nil
}

func (s *RAGService) ParsePDF(ctx context.Context, req *constant.ParsePDFRequest) (*constant.ParsePDFResponse, error) {
	reqURL := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.ParsePDFURL
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequest(http.MethodPost, reqURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := ragClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("parse pdf failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	parsePDFResp := &constant.ParsePDFResponse{}
	err = json.Unmarshal(body, parsePDFResp)
	if err != nil {
		return nil, err
	}

	return parsePDFResp, nil
}

func (s *RAGService) SearchArxiv(ctx context.Context, req *constant.SearchArxivRequest) (*constant.SearchArxivResponse, error) {
	reqURL := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.SearchArxivURL
	pageNum := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.DefaultSearchArxivPageNum
	resultNum := req.ResultNum
	maxResultNum := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.MaxSearchArxivPageSize
	minResultNum := config.GetServerGlobalConfig().RAGConfig.ChromaDBServerConfig.MinSearchArxivPageSize
	if resultNum > maxResultNum {
		resultNum = maxResultNum
	}
	if resultNum < minResultNum {
		resultNum = minResultNum
	}

	searchArxivChromaDBReq := &constant.SearchArxivChromaDBRequest{
		Query:    req.KeyWord,
		PageNum:  pageNum,
		PageSize: resultNum,
	}

	reqBody, err := json.Marshal(searchArxivChromaDBReq)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequest(http.MethodPost, reqURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := ragClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("search arxiv failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	searchArxivResp := &constant.SearchArxivResponse{}
	err = json.Unmarshal(body, searchArxivResp)
	if err != nil {
		return nil, err
	}

	return searchArxivResp, nil
}
