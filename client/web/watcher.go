package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
	"vhtunnel/client"
)

// StartWatcher 启动隧道状态监视器
func StartWatcher() {
	go func() {
		// 初始延迟，等待登录
		time.Sleep(2 * time.Second)
		for {
			checkTunnels()
			time.Sleep(5 * time.Second)
		}
	}()
}

func checkTunnels() {
	mu.RLock()
	token := Token
	userCfg := User
	mu.RUnlock()

	if token == "" {
		return
	}

	tunnels, err := fetchTunnelsList(token)
	if err != nil {
		log.Printf("Watcher: failed to fetch tunnels: %v", err)
		return
	}

	for _, t := range tunnels {
		isRunning := client.GlobalManager.IsRunning(t.ID)
		isActive := t.Status == "active"
		isOnline := t.IsOnline
		nodeStatus := t.Node.Status
		isNodeOnline := nodeStatus == "online"

		if isActive {
			// 如果节点离线，强制停止并禁用
			if !isNodeOnline {
				if isRunning {
					log.Printf("Watcher: Node is offline, stopping tunnel %s", t.Name)
					if err := client.GlobalManager.StopTunnel(t.ID, t.Name); err != nil {
						log.Printf("Watcher: Failed to stop tunnel %s: %v", t.Name, err)
					}
				}
				// 调用 API 禁用隧道
				log.Printf("Watcher: Disabling tunnel %s due to offline node", t.Name)
				go disableTunnel(t.ID, token)
				continue
			}

			if !isRunning {
				// 情况1: 启用但未运行 -> 启动
				log.Printf("Watcher: Starting tunnel %s (Active but not running)", t.Name)
				startTunnelHelper(t, userCfg)
			} else if !isOnline {
				// 情况2: 启用且运行，但服务端显示离线 -> 重启
				// 增加一个重试计数或冷却时间，避免疯狂重启
				// 或者简单地，如果连接失败，StartTunnelHelper 内部应该有错误处理，
				// 这里只是根据状态判断。
				// 如果 client.GlobalManager.StartTunnel 失败，它会打印日志。
				// 问题在于：StartTunnel 可能是异步的或者只是发起了连接，
				// 如果连接实际上失败了（如端口被拒绝），状态可能没有及时更新，
				// 或者 fetchTunnelsList 获取到的状态滞后。
				// 如果一直在重启，说明服务端一直认为它离线，而客户端认为它在运行（但可能实际上连接断了）。
				// 让我们先不要在这里强制重启，除非我们确定它真的断了。
				// 或者，我们可以依赖 client 内部的断线重连机制。
				// Watcher 这里的逻辑可能过于激进。
				
				// 暂时注释掉这个“服务端显示离线则重启”的逻辑，
				// 因为客户端内部有断线重连 (Service.Run 循环)。
				// 如果客户端内部正在重连，Watcher 这里又强制 Stop 再 Start，会冲突。
				/*
				log.Printf("Watcher: Restarting tunnel %s (Active, Running, but Server says Offline)", t.Name)
				// 先停止
				if err := client.GlobalManager.StopTunnel(t.ID, t.Name); err != nil {
					log.Printf("Watcher: Failed to stop tunnel %s: %v", t.Name, err)
				}
				// 再启动
				startTunnelHelper(t, userCfg)
				*/
			}
		} else {
			// 情况3: 禁用但正在运行 -> 停止
			if isRunning {
				log.Printf("Watcher: Stopping tunnel %s (Disabled)", t.Name)
				if err := client.GlobalManager.StopTunnel(t.ID, t.Name); err != nil {
					log.Printf("Watcher: Failed to stop tunnel %s: %v", t.Name, err)
				}
			}
		}
	}
}

func disableTunnel(id uint, token string) {
	updateData := map[string]string{
		"status": "disabled",
	}
	jsonData, _ := json.Marshal(updateData)
	req, _ := http.NewRequest("PUT", fmt.Sprintf("%s/api/v1/tunnels/%d", ConsoleURL, id), bytes.NewBuffer(jsonData))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	clientHttp := &http.Client{Timeout: 5 * time.Second}
	_, err := clientHttp.Do(req)
	if err != nil {
		log.Printf("Watcher: Failed to disable tunnel %d: %v", id, err)
	}
}

func startTunnelHelper(t ApiTunnel, userCfg client.UserConfig) {
	info := client.TunnelInfo{
		ID:          t.ID,
		Name:        t.Name,
		Type:        t.Type,
		LocalIP:     t.LocalIP,
		LocalPort:   t.LocalPort,
		RemotePort:  t.RemotePort,
		Domain:      t.Domain,
		NodeID:      t.NodeID,
		NodeAddress: t.Node.IP,
		NodePort:    t.Node.BindPort,
	}

	if err := client.GlobalManager.StartTunnel(info, userCfg); err != nil {
		log.Printf("Watcher: Start tunnel %s failed: %v", t.Name, err)
	} else {
		log.Printf("Watcher: Start tunnel %s success", t.Name)
	}
}
