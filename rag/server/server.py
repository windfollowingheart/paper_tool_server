import chromadb
from fastapi import FastAPI
from contextlib import asynccontextmanager
import uvicorn
from fastapi.responses import JSONResponse

from model import *
from snowflake_id import SnowflakeGenerator
from pdf_extract import PDFExtractor
from arxiv_util import ArxivAPI

app = FastAPI()

# fastapi 启动时初始化 chromadb 客户端
@asynccontextmanager
async def lifespan(app: FastAPI):
    # 启动时初始化 chromadb 客户端
    global client
    client = await chromadb.AsyncHttpClient(host="localhost", port=8000)
    global id_generator
    id_generator = SnowflakeGenerator(worker_id=1, datacenter_id=1)
    # global pdf_extractor
    # pdf_extractor = PDFExtractor()
    yield
    # 关闭时关闭 chromadb 客户端
    # await client.close()

app = FastAPI(lifespan=lifespan)

# 定义一个路由，用于查询
@app.post("/query")
async def query(request: QueryRequest):
    collection = await client.get_or_create_collection(name="test")
    # print(request)
    query_result = await collection.query(
        # query_embeddings=[[1.1, 2.3, 3.2], [5.1, 4.3, 2.2]],
        query_texts=[doc for doc in request.query_list],
        n_results=request.top_k,
    )
    # print(query_result)

    resp = QueryResponse(
        documents=[doc for docs in query_result["documents"] for doc in docs],
        distances=[dist for dists in query_result["distances"] for dist in dists],
    )
    return resp

@app.post("/add")
async def add(request: AddRequest):
    collection = await client.get_or_create_collection(name="test")
    await collection.add(
        documents=request.documents,
        ids=[str(id_generator.generate_id()) for _ in range(len(request.documents))],
    )
    return AddResponse(message="add success")

@app.post("/parse_pdf")
async def parse_pdf(request: ParsePDFRequest):
    print(request.pdf_url)
    pdf_extractor = PDFExtractor(request.pdf_url)
    text = await pdf_extractor.extract_text()

    if text is None:
        return JSONResponse(status_code=400, content={"error": "pdf extract failed"})
    return ParsePDFResponse(text=text)

@app.post("/search_arxiv")
async def search_arxiv(request: SearchArxivRequest):
    arxiv_api = ArxivAPI()
    results = await arxiv_api.search(request.query, request.page_num, request.page_size)
    return SearchArxivResponse(items=results)

if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8001)