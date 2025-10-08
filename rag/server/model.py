from pydantic import BaseModel
from typing import List
from datetime import datetime


class QueryRequest(BaseModel):
    query_list: List[str]
    top_k: int

class QueryResponse(BaseModel):
    documents: List[str]
    distances: List[float]


class AddRequest(BaseModel):
    documents: List[str]

class AddResponse(BaseModel):
    message: str


class ParsePDFRequest(BaseModel):
    pdf_url: str

class ParsePDFResponse(BaseModel):
    text: str


class SearchArxivRequest(BaseModel):
    query: str
    page_num: int
    page_size: int

class SearchArxivResponseItem(BaseModel):
    id: str
    title: str
    summary: str
    published: datetime
    updated: datetime
    authors: List[str]
    links: List[str]
    doi: str

class SearchArxivResponse(BaseModel):
    items: List[SearchArxivResponseItem]
