package web

import (
	"log"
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

		if isActive {
			if !isRunning {
				// 情况1: 启用但未运行 -> 启动
				log.Printf("Watcher: Starting tunnel %s (Active but not running)", t.Name)
				startTunnelHelper(t, userCfg)
			} else if !isOnline {
				// 情况2: 启用且运行，但服务端显示离线 -> 重启
				log.Printf("Watcher: Restarting tunnel %s (Active, Running, but Server says Offline)", t.Name)
				// 先停止
				if err := client.GlobalManager.StopTunnel(t.ID, t.Name); err != nil {
					log.Printf("Watcher: Failed to stop tunnel %s: %v", t.Name, err)
				}
				// 再启动
				startTunnelHelper(t, userCfg)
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
