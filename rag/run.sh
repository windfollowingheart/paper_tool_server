#!/bin/bash

# 定义清理函数，用于优雅停止所有服务
cleanup() {
    echo -e "\n收到 Ctrl+C 信号，正在停止所有服务..."
    
    # 停止 FastAPI 进程
    if [ -n "$FASTAPI_PID" ]; then
        kill "$FASTAPI_PID" >/dev/null 2>&1
        echo "FastAPI 应用已停止"
    fi
    
    # 停止 Chroma 进程
    if [ -n "$CHROMA_PID" ]; then
        kill "$CHROMA_PID" >/dev/null 2>&1
        echo "Chroma 服务器已停止"
    fi
    
    exit 0
}

# 捕获 SIGINT 信号（Ctrl+C），触发清理函数
trap cleanup SIGINT

# 启动 Chroma 服务器（替换为你的实际路径和参数）
echo "启动 Chroma 服务器..."
/Users/bytedance/miniforge3/envs/test/bin/chroma run --path ./chromadb/chroma_data --port 8000 --host 127.0.0.1 &
CHROMA_PID=$!  # 记录 Chroma 进程ID

# 启动 FastAPI 应用（假设你的FastAPI入口文件为main.py，替换为实际命令）
echo "启动 FastAPI 应用..."
/Users/bytedance/miniforge3/envs/test/bin/python server/server.py &  # 使用不同端口避免冲突
FASTAPI_PID=$!  # 记录 FastAPI 进程ID

# 等待所有后台进程结束（脚本会一直运行，直到被Ctrl+C中断）
wait "$CHROMA_PID" "$FASTAPI_PID"
