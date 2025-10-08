import asyncio
import aiohttp
import uuid,json,os


async def test_extract_text(pdf_url):
    url = "http://127.0.0.1:8001/parse_pdf"
    async with aiohttp.ClientSession() as session:
        data = {
            "pdf_url": pdf_url,
        }
        headers = {
            "Content-Type": "application/json"
        }
        async with session.post(url, data=json.dumps(data),headers=headers) as response:
            binary = await response.read()
            # 转字符串
            # binary = binary.decode("utf-8")
            # 随机文件名
            filename = "data/" + str(uuid.uuid4()) + ".txt"
            os.makedirs(os.path.dirname(filename), exist_ok=True)
            with open(filename, "wb") as f:
                f.write(binary)


# 测试并发
async def test_concurrency():
    pdf_url = "https://file.appworlds.cn/1G1wc"
    tasks = [test_extract_text(pdf_url) for _ in range(100)]
    results = await asyncio.gather(*tasks)
    # assert all(result is not None for result in results)

if __name__ == "__main__":
    asyncio.run(test_concurrency())