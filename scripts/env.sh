#!/bin/bash

# 配置
SERVER_IP="101.126.33.173"
SERVER_USER="root"
REMOTE_DIR="/root/vhtunnel"
SSH_OPTS="-o ConnectTimeout=10 -o StrictHostKeyChecking=no"

# 颜色输出
GREEN='\033[0;32m'
NC='\033[0m'

log() {
    echo -e "${GREEN}[DEPLOY] $1${NC}"
}
