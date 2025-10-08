import pymupdf
import requests
import aiohttp
import asyncio



class PDFExtractor:
    def __init__(self, pdf_url: str):
        self.pdf_url: str = pdf_url
        self.doc: pymupdf.Document = None
        self.binary: bytes = None

    def parse_download_url(self):
        if "arxiv" in self.pdf_url:
            self.parse_arxiv_download_url()

    def parse_arxiv_download_url(self):
        self.pdf_url = self.pdf_url.replace("abs", "pdf") + ".pdf"

    async def async_download_pdf(self) -> bytes|None:
        async with aiohttp.ClientSession() as session:
            try:
                async with session.get(self.pdf_url) as response:
                    print(f"请求URL: {self.pdf_url}, 状态码: {response.status}")
                    if response.status == 200:
                        self.binary = await response.read()
                        print(f"下载PDF成功，大小: {len(self.binary)} 字节, {len(self.binary)/1024/1024} M")
                        return self.binary
                    else:
                        raise Exception(f"请求失败，状态码: {response.status}")
            except Exception as e:
                print(f"获取PDF失败: {str(e)}")
                return None


    async def extract_text(self) -> str|None:
        self.parse_download_url()
        await self.async_download_pdf()
        try:
            self.doc = pymupdf.open(stream=self.binary, filetype="pdf")
            text = ""
            for page in self.doc:
                text += page.get_text()
            return text
        except:
            return None



class PDFExtractor1:
    def __init__(self):
        self.pdf_url: str = None
        self.doc: pymupdf.Document = None
        self.binary: bytes = None

    def parse_download_url(self):
        if "arxiv" in self.pdf_url:
            self.parse_arxiv_download_url()

    def parse_arxiv_download_url(self)->str:
        self.pdf_url = self.pdf_url.replace("abs", "pdf") + ".pdf"
        return self.pdf_url

    async def async_download_pdf(self, pdf_url: str) -> bytes|None:
        async with aiohttp.ClientSession() as session:
            try:
                async with session.get(pdf_url) as response:
                    if response.status == 200:
                        self.binary = await response.read()
                        return self.binary
                    else:
                        raise Exception(f"请求失败，状态码: {response.status}")
            except Exception as e:
                print(f"获取PDF失败: {str(e)}")
                return None

    def download_pdf(self):
        try:
            self.binary = requests.get(self.pdf_url).content
        except:
            self.binary = None

    def extract_text(self, binary: bytes | None) -> str|None:
        # self.binary = binary
        if self.binary is None:
            self.parse_download_url()
            self.download_pdf()
        if self.binary is None:
            return None
        try:
            self.doc = pymupdf.open(stream=self.binary, filetype="pdf")
            text = ""
            for page in self.doc:
                text += page.get_text()
            return text
        except:
            return None

    
