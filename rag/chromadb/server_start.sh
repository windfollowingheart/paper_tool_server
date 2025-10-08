#!/bin/bash

# 定义中断处理函数
cleanup() {
    echo -e "\n收到 Ctrl+C 信号，正在停止 Chroma 服务器..."
    # 终止后台运行的chroma进程
    if [ -n "$CHROMA_PID" ]; then
        kill "$CHROMA_PID" >/dev/null 2>&1
        echo "Chroma 服务器已停止"
    fi
    exit 0
}

# 捕获 SIGINT 信号（Ctrl+C），触发cleanup函数
trap cleanup SIGINT

# 启动 Chroma 服务器并将进程ID存入变量
echo "启动 Chroma 服务器..."
/Users/bytedance/miniforge3/envs/test/bin/chroma run --path ./chroma_data --port 8000 --host 127.0.0.1 &
CHROMA_PID=$!  # 获取后台进程的PID

# 等待进程结束（保持脚本运行，直到被中断）
wait "$CHROMA_PID"
