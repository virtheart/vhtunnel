#!/bin/bash

# 加载配置
source "$(dirname "$0")/env.sh"

# 调用两个子脚本
log "Starting Full Deployment..."

"$(dirname "$0")/deploy_console.sh"
if [ $? -ne 0 ]; then
    log "Console deployment failed!"
    exit 1
fi

# 等待一会，确保 Console 启动后再启动 Server（虽然现在依赖不强，但好习惯）
sleep 2

"$(dirname "$0")/deploy_core.sh"
if [ $? -ne 0 ]; then
    log "Server deployment failed!"
    exit 1
fi

log "Full Deployment complete."
