package server

import (
	"log"
	"net"
	"sync"
	"vhtunnel/pkg/msg"
	"vhtunnel/server/proxy"
	"vhtunnel/server/vhost"
)

// Control 控制连接管理器
type Control struct {
	conn          net.Conn
	consoleClient *ConsoleClient
	httpMuxer     *vhost.HTTPMuxer

	// 代理管理
	proxies map[string]proxy.Proxy
	mu      sync.RWMutex
}

// NewControl 创建控制连接
func NewControl(conn net.Conn, client *ConsoleClient, httpMuxer *vhost.HTTPMuxer) *Control {
	return &Control{
		conn:          conn,
		consoleClient: client,
		httpMuxer:     httpMuxer,
		proxies:       make(map[string]proxy.Proxy),
	}
}

// Run 开始处理消息
func (c *Control) Run() {
	defer c.conn.Close()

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

	// 1. 验证配额 (TODO: 使用 ConsoleClient)
	// ok, err := c.consoleClient.CheckQuota("user")

	// 定义获取工作连接的回调
	getWorkConnFn := func() {
		req := &msg.ReqWorkConn{
			ProxyName: m.ProxyName,
		}
		if err := msg.WriteMsg(c.conn, req); err != nil {
			log.Printf("Send ReqWorkConn failed: %v", err)
		}
	}

	// 2. 创建代理实例
	var p proxy.Proxy
	switch m.ProxyType {
	case "tcp":
		p = proxy.NewTCPProxy(m, getWorkConnFn)
	case "http":
		if c.httpMuxer == nil {
			_ = msg.WriteMsg(c.conn, &msg.NewProxyResp{
				ProxyName: m.ProxyName,
				Error:     "VHost HTTP muxer not initialized",
			})
			return
		}
		p = proxy.NewHTTPProxy(m, c.httpMuxer, getWorkConnFn)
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
	}
}

func (c *Control) closeAllProxies() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, p := range c.proxies {
		p.Close()
	}
	c.proxies = make(map[string]proxy.Proxy)
}
