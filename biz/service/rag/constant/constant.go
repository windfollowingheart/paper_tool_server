package constant

import "time"

type QueryKnowledgeRequest struct {
	QueryList   []*string `json:"query_list"`
	TopK        int       `json:"top_k"`
	InputTaskID string    `json:"input_task_id"`
}

type QueryKnowledgeResponse struct {
	KnowledgeList []*string `json:"knowledge_list"`
}

type AddKnowledgeRequest struct {
	KnowledgeList []*string `json:"knowledge_list"`
	InputTaskID   string    `json:"input_task_id"`
}

type AddKnowledgeResponse struct {
	Message string `json:"message"`
}

type ChromaDBQueryKnowledgeRequest struct {
	QueryList []*string `json:"query_list"`
	TopK      int       `json:"top_k"`
}

type ChromaDBQueryKnowledgeResponse struct {
	Documents []*string  `json:"documents"`
	Distances []*float32 `json:"distances"`
}

type ChromaDBAddKnowledgeRequest struct {
	Documents []*string `json:"documents"`
}

type ChromaDBAddKnowledgeResponse struct {
	Message string `json:"message"`
}

type ParsePDFRequest struct {
	PDFURL string `json:"pdf_url"`
}

type ParsePDFResponse struct {
	Text string `json:"text"`
}

type SearchArxivChromaDBRequest struct {
	Query    string `json:"query"`
	PageNum  int    `json:"page_num"`
	PageSize int    `json:"page_size"`
}

type SearchArxivRequest struct {
	KeyWord   string `json:"key_word"`
	ResultNum int    `json:"result_num"`
}

type SearchArxivResponseItem struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Published time.Time `json:"published"`
	Updated   time.Time `json:"updated"`
	Authors   []string  `json:"authors"`
	Links     []string  `json:"links"`
	DOI       string    `json:"doi"`
}

type SearchArxivResponse struct {
	Items []*SearchArxivResponseItem `json:"items"`
}
