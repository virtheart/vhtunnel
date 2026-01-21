#!/bin/bash

# 加载配置
source "$(dirname "$0")/env.sh"

# 1. 编译
log "Compiling Server..."
make build-server
if [ $? -ne 0 ]; then
    echo "Build server failed!"
    exit 1
fi

# 2. 停止远程服务
log "Stopping remote Server..."
# 使用端口强杀，防止进程残留
# -n: 不解析主机名 (快)
# -P: 不解析端口名 (快)
ssh $SSH_OPTS $SERVER_USER@$SERVER_IP "lsof -n -P -t -i :7000 | xargs -r kill -9"
# 兜底清理
ssh $SSH_OPTS $SERVER_USER@$SERVER_IP "pkill -9 -f 'vhtunnel/server' || true"

# 等待进程完全退出
sleep 2
# 确保文件可写
ssh $SSH_OPTS $SERVER_USER@$SERVER_IP "rm -f $REMOTE_DIR/server"

# 3. 创建远程目录
log "Creating remote directory..."
ssh $SSH_OPTS $SERVER_USER@$SERVER_IP "mkdir -p $REMOTE_DIR/logs"

# 4. 上传文件
log "Uploading Server binaries and configs..."
scp $SSH_OPTS bin/server $SERVER_USER@$SERVER_IP:$REMOTE_DIR/server
scp $SSH_OPTS config/server.yaml $SERVER_USER@$SERVER_IP:$REMOTE_DIR/server.yaml

# 5. 启动服务
log "Starting Server..."
ssh $SSH_OPTS $SERVER_USER@$SERVER_IP "cd $REMOTE_DIR && chmod +x server && (nohup ./server > logs/server.log 2>&1 < /dev/null &) && sleep 1 && exit"

# 6. 完成
log "Server Deployment complete."
log "Server logs:  ssh $SERVER_USER@$SERVER_IP tail -f $REMOTE_DIR/logs/server.log"
