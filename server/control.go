package server

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
	"vhtunnel/pkg/msg"
	"vhtunnel/server/proxy"
	"vhtunnel/server/vhost"
)

// Control 控制连接管理器
type Control struct {
	conn          net.Conn
	consoleClient *ConsoleClient
	httpMuxer     *vhost.HTTPMuxer
	username      string // 新增：保存当前会话的用户名
	userID        uint
	quota         PlanQuota
	concurrency   *ConcurrencyManager

	// 代理管理
	proxies   map[string]proxy.Proxy
	tunnelIDs map[string]uint // proxyName -> tunnelID
	mu        sync.RWMutex

	done chan struct{} // 控制退出
}

// NewControl 创建控制连接
func NewControl(conn net.Conn, client *ConsoleClient, httpMuxer *vhost.HTTPMuxer, username string, userID uint, quota PlanQuota, concurrency *ConcurrencyManager) *Control {
	return &Control{
		conn:          conn,
		consoleClient: client,
		httpMuxer:     httpMuxer,
		username:      username,
		userID:        userID,
		quota:         quota,
		concurrency:   concurrency,
		proxies:       make(map[string]proxy.Proxy),
		tunnelIDs:     make(map[string]uint),
		done:          make(chan struct{}),
	}
}

// Run 开始处理消息
func (c *Control) Run() {
	defer c.conn.Close()

	// 启动流量上报循环
	go c.reportTrafficLoop()
	defer close(c.done)

	for {
		rawMsg, err := msg.ReadMsg(c.conn)
		if err != nil {
			log.Printf("Control read error: %v", err)
			c.closeAllProxies()
			return
		}

		switch m := rawMsg.(type) {
		case *msg.NewProxy:
			c.handleNewProxy(m)
		case *msg.Ping:
			c.handlePing(m)
		case *msg.CloseProxy:
			c.handleCloseProxy(m)
		case *msg.NewWorkConn:
			c.handleNewWorkConn(m)
		default:
			log.Printf("Unknown message type: %T", m)
		}
	}
}

func (c *Control) reportTrafficLoop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			c.collectAndReport()
		}
	}
}

func (c *Control) collectAndReport() {
	c.mu.RLock()
	// 复制一份代理列表，避免持有锁进行网络操作
	proxies := make([]proxy.Proxy, 0, len(c.proxies))
	for _, p := range c.proxies {
		proxies = append(proxies, p)
	}
	c.mu.RUnlock()

	var data []TrafficData
	for _, p := range proxies {
		tid, rx, tx := p.GetTrafficStats()
		if tid > 0 && (rx > 0 || tx > 0) {
			data = append(data, TrafficData{
				TunnelID: tid,
				BytesIn:  rx,
				BytesOut: tx,
			})
		}
	}

	if len(data) > 0 {
		if err := c.consoleClient.ReportTraffic(data); err != nil {
			log.Printf("Report traffic failed: %v", err)
		}
	}
}

func (c *Control) handleNewWorkConn(m *msg.NewWorkConn) {
	// 废弃：NewWorkConn 应该在 Server.handleConnection 中处理，而不是 Control
	// Control 只是负责发送 ReqWorkConn
}

func (c *Control) handleNewProxy(m *msg.NewProxy) {
	log.Printf("Receive NewProxy: %s (Type: %s, Port: %d)", m.ProxyName, m.ProxyType, m.RemotePort)

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.proxies[m.ProxyName]; ok {
		_ = msg.WriteMsg(c.conn, &msg.NewProxyResp{
			ProxyName: m.ProxyName,
			Error:     "Proxy name already exists",
		})
		return
	}

	// 1. 验证配额和权限
	// 验证隧道权限 (使用 JWT 认证)
	if err := c.consoleClient.CheckTunnelPermission(m.TunnelID, c.username); err != nil {
		log.Printf("Permission denied for tunnel %s: %v", m.ProxyName, err)
		_ = msg.WriteMsg(c.conn, &msg.NewProxyResp{
			ProxyName: m.ProxyName,
			Error:     "Permission denied: " + err.Error(),
		})
		return
	}

	// 定义获取工作连接的回调
	getWorkConnFn := func() {
		req := &msg.ReqWorkConn{
			ProxyName: m.ProxyName,
		}
		if err := msg.WriteMsg(c.conn, req); err != nil {
			log.Printf("Send ReqWorkConn failed: %v", err)
		}
	}

	onUserConnStart := func() (func(), error) {
		if m.TunnelID == 0 {
			return func() {}, nil
		}
		userLimit := c.quota.MaxTotalConcurrency
		tunnelLimit := c.quota.MaxTunnelConcurrency
		if userLimit <= 0 || tunnelLimit <= 0 {
			return nil, fmt.Errorf("invalid plan quota")
		}
		return c.concurrency.Acquire(c.userID, m.TunnelID, userLimit, tunnelLimit)
	}

	// 2. 创建代理实例
	var p proxy.Proxy
	switch m.ProxyType {
	case "tcp":
		p = proxy.NewTCPProxy(m, getWorkConnFn, onUserConnStart)
	case "http":
		if c.httpMuxer == nil {
			_ = msg.WriteMsg(c.conn, &msg.NewProxyResp{
				ProxyName: m.ProxyName,
				Error:     "VHost HTTP muxer not initialized",
			})
			return
		}
		p = proxy.NewHTTPProxy(m, c.httpMuxer, getWorkConnFn, onUserConnStart)
	default:
		_ = msg.WriteMsg(c.conn, &msg.NewProxyResp{
			ProxyName: m.ProxyName,
			Error:     "Unsupported proxy type",
		})
		return
	}

	// 3. 启动代理
	if err := p.Run(); err != nil {
		log.Printf("Start proxy %s error: %v", m.ProxyName, err)
		_ = msg.WriteMsg(c.conn, &msg.NewProxyResp{
			ProxyName: m.ProxyName,
			Error:     err.Error(),
		})
		return
	}

	c.proxies[m.ProxyName] = p
	c.tunnelIDs[m.ProxyName] = m.TunnelID

	// 更新隧道状态为在线
	go func() {
		if err := c.consoleClient.UpdateTunnelStatus(m.TunnelID, "online"); err != nil {
			log.Printf("Update tunnel status online failed: %v", err)
		}
	}()

	// 响应成功
	resp := &msg.NewProxyResp{
		ProxyName:  m.ProxyName,
		RemoteAddr: p.GetRemoteAddr(),
	}
	_ = msg.WriteMsg(c.conn, resp)
}

func (c *Control) handlePing(m *msg.Ping) {
	resp := &msg.Pong{}
	_ = msg.WriteMsg(c.conn, resp)
}

func (c *Control) handleCloseProxy(m *msg.CloseProxy) {
	log.Printf("Receive CloseProxy: %s", m.ProxyName)

	c.mu.Lock()
	defer c.mu.Unlock()

	if p, ok := c.proxies[m.ProxyName]; ok {
		p.Close()
		delete(c.proxies, m.ProxyName)

		if tid, ok := c.tunnelIDs[m.ProxyName]; ok {
			delete(c.tunnelIDs, m.ProxyName)
			// 更新隧道状态为离线
			go func(id uint) {
				if err := c.consoleClient.UpdateTunnelStatus(id, "offline"); err != nil {
					log.Printf("Update tunnel status offline failed: %v", err)
				}
			}(tid)
		}
	}
}

func (c *Control) closeAllProxies() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for name, p := range c.proxies {
		p.Close()
		if tid, ok := c.tunnelIDs[name]; ok {
			// 更新隧道状态为离线
			go func(id uint) {
				_ = c.consoleClient.UpdateTunnelStatus(id, "offline")
			}(tid)
		}
	}
	c.proxies = make(map[string]proxy.Proxy)
	c.tunnelIDs = make(map[string]uint)
}
