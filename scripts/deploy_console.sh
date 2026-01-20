#!/bin/bash

# 加载配置
source "$(dirname "$0")/env.sh"

# 1. 编译
log "Compiling Console..."
make build-console
if [ $? -ne 0 ]; then
    echo "Build console failed!"
    exit 1
fi

# 2. 停止远程服务
log "Stopping remote Console..."
# 使用端口强杀，防止进程残留
ssh $SERVER_USER@$SERVER_IP "lsof -t -i :8080 | xargs -r kill -9"
# 兜底清理
ssh $SERVER_USER@$SERVER_IP "pkill -9 -f 'vhtunnel/console' || true"

# 等待进程完全退出
sleep 2
# 确保文件可写
ssh $SERVER_USER@$SERVER_IP "rm -f $REMOTE_DIR/console"

# 3. 创建远程目录
log "Creating remote directory..."
ssh $SERVER_USER@$SERVER_IP "mkdir -p $REMOTE_DIR/logs"

# 4. 上传文件
log "Uploading Console binaries and configs..."
scp bin/console $SERVER_USER@$SERVER_IP:$REMOTE_DIR/console
scp config/console.yaml $SERVER_USER@$SERVER_IP:$REMOTE_DIR/console.yaml

# 5. 启动服务
log "Starting Console..."
ssh $SERVER_USER@$SERVER_IP "cd $REMOTE_DIR && chmod +x console && (nohup ./console > logs/console.log 2>&1 < /dev/null &) && sleep 1 && exit"

# 6. 完成
log "Console Deployment complete."
log "Console logs: ssh $SERVER_USER@$SERVER_IP tail -f $REMOTE_DIR/logs/console.log"
