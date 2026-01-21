package client

import (
	"fmt"
	"sync"
)

// ClientManager 管理多个 Service 实例 (每个节点一个连接)
type ClientManager struct {
	// key: NodeID, value: Service
	services map[uint]*Service
	// key: TunnelID, value: NodeID
	tunnelNodeMap map[uint]uint
	// key: TunnelID, value: bool (running)
	tunnelStatus map[uint]bool

	mu sync.RWMutex
}

var GlobalManager *ClientManager

func InitManager() {
	GlobalManager = &ClientManager{
		services:      make(map[uint]*Service),
		tunnelNodeMap: make(map[uint]uint),
		tunnelStatus:  make(map[uint]bool),
	}
}

// StartTunnel 启动隧道
func (m *ClientManager) StartTunnel(t TunnelInfo, user UserConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 1. 检查或创建 Service (连接到 Node)
	svc, ok := m.services[t.NodeID]
	if !ok {
		// 创建新 Service
		cfg := Config{
			Server: ServerConfig{
				Addr: t.NodeAddress,
				Port: t.NodePort,
			},
			User:    user,
			Proxies: make(map[string]ProxyConfig),
		}
		svc = NewService(cfg)

		// 异步启动 Service
		go func() {
			if err := svc.Run(); err != nil {
				fmt.Printf("Service for node %d stopped: %v\n", t.NodeID, err)
			}
		}()

		m.services[t.NodeID] = svc
	} else {
		if svc.config.Server.Addr != t.NodeAddress || svc.config.Server.Port != t.NodePort {
			svc.Stop()
			cfg := Config{
				Server: ServerConfig{
					Addr: t.NodeAddress,
					Port: t.NodePort,
				},
				User:    user,
				Proxies: make(map[string]ProxyConfig),
			}
			svc = NewService(cfg)
			go func() {
				if err := svc.Run(); err != nil {
					fmt.Printf("Service for node %d stopped: %v\n", t.NodeID, err)
				}
			}()
			m.services[t.NodeID] = svc
		}
	}

	// 2. 注册代理
	proxyCfg := ProxyConfig{
		TunnelID:     t.ID, // 填充 TunnelID
		Type:         t.Type,
		LocalIP:      t.LocalIP,
		LocalPort:    t.LocalPort,
		RemotePort:   t.RemotePort,
		CustomDomain: t.Domain,
	}

	if err := svc.RegisterProxyDynamic(t.Name, proxyCfg); err != nil {
		return err
	}

	m.tunnelNodeMap[t.ID] = t.NodeID
	m.tunnelStatus[t.ID] = true
	return nil
}

// StopTunnel 停止隧道
func (m *ClientManager) StopTunnel(tunnelID uint, tunnelName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	nodeID, ok := m.tunnelNodeMap[tunnelID]
	if !ok {
		return fmt.Errorf("tunnel not running")
	}

	svc, ok := m.services[nodeID]
	if !ok {
		return fmt.Errorf("service not found")
	}

	// 调用 Service 的 CloseProxy
	if err := svc.CloseProxy(tunnelName); err != nil {
		return err
	}

	delete(m.tunnelNodeMap, tunnelID)
	m.tunnelStatus[tunnelID] = false
	return nil
}

func (m *ClientManager) IsRunning(tunnelID uint) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	nodeID, ok := m.tunnelNodeMap[tunnelID]
	if !ok {
		return false
	}
	svc, ok := m.services[nodeID]
	if !ok {
		return false
	}
	return m.tunnelStatus[tunnelID] && svc.IsConnected()
}

// StopAllTunnels 停止所有隧道
func (m *ClientManager) StopAllTunnels() {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 停止所有 Service 中的所有隧道
	for _, svc := range m.services {
		_ = svc.StopAllTunnels()
		svc.Stop()
	}

	// 清理状态
	m.services = make(map[uint]*Service)
	m.tunnelNodeMap = make(map[uint]uint)
	m.tunnelStatus = make(map[uint]bool)
}

// TunnelInfo 用于传递隧道信息
type TunnelInfo struct {
	ID          uint
	Name        string
	Type        string
	LocalIP     string
	LocalPort   int
	RemotePort  int
	Domain      string
	NodeID      uint
	NodeAddress string
	NodePort    int
}
