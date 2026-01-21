package client

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
	"vhtunnel/client/proxy"
	"vhtunnel/pkg/msg"
	"vhtunnel/pkg/utils"
)

// Service 客户端服务
type Service struct {
	config Config
	runID  string
	conn   net.Conn

	// 代理管理器映射 proxyName -> ProxyManager
	managers map[string]*proxy.ProxyManager

	connected bool

	mu sync.Mutex

	stopOnce sync.Once
	stopCh   chan struct{}
}

func NewService(cfg Config) *Service {
	return &Service{
		config:   cfg,
		managers: make(map[string]*proxy.ProxyManager),
		stopCh:   make(chan struct{}),
	}
}

func (s *Service) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
		s.mu.Lock()
		if s.conn != nil {
			_ = s.conn.Close()
			s.conn = nil
		}
		s.connected = false
		s.mu.Unlock()
	})
}

func (s *Service) IsConnected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connected
}

// Run 启动客户端
func (s *Service) Run() error {
	for {
		select {
		case <-s.stopCh:
			return nil
		default:
		}
		if err := s.runOnce(); err != nil {
			log.Printf("Client error: %v", err)
		}

		log.Printf("Reconnecting in 5 seconds...")
		timer := time.NewTimer(5 * time.Second)
		select {
		case <-s.stopCh:
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

func (s *Service) runOnce() error {
	select {
	case <-s.stopCh:
		return nil
	default:
	}
	// 1. 连接服务端
	if err := s.login(); err != nil {
		return err
	}
	defer func() {
		s.mu.Lock()
		if s.conn != nil {
			_ = s.conn.Close()
			s.conn = nil
		}
		s.connected = false
		s.mu.Unlock()
	}()

	// 2. 注册所有代理
	s.mu.Lock()
	// 复制一份配置避免遍历时被修改
	proxies := make(map[string]ProxyConfig)
	for k, v := range s.config.Proxies {
		proxies[k] = v
	}
	s.mu.Unlock()

	for name, pCfg := range proxies {
		if err := s.registerProxy(name, pCfg); err != nil {
			log.Printf("Register proxy %s failed: %v", name, err)
			continue
		}

		// 初始化本地管理器
		s.mu.Lock()
		if _, ok := s.managers[name]; !ok {
			s.managers[name] = proxy.NewProxyManager(pCfg.LocalIP, pCfg.LocalPort)
		}
		s.mu.Unlock()
	}

	// 3. 保持心跳和消息处理
	go s.heartbeat()
	return s.handleMessages()
}

func (s *Service) login() error {
	addr := utils.StringAddr(s.config.Server.Addr, s.config.Server.Port)
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return fmt.Errorf("connect to server %s failed: %v", addr, err)
	}

	s.mu.Lock()
	s.conn = conn
	s.mu.Unlock()

	// 发送登录消息
	loginMsg := &msg.Login{
		// User:      s.config.User.Username, // 不再发送用户名
		// Password:  s.config.User.Password, // 不再发送密码
		Token:     s.config.User.Token,  // 发送 Token
		Secret:    s.config.User.Secret, // 发送 Secret (新增)
		Version:   "1.0.0",
		Timestamp: time.Now().Unix(),
		RunID:     s.runID,
	}

	if err := msg.WriteMsg(conn, loginMsg); err != nil {
		return fmt.Errorf("write login msg failed: %v", err)
	}

	// 读取响应
	respMsg, err := msg.ReadMsg(conn)
	if err != nil {
		return fmt.Errorf("read login resp failed: %v", err)
	}

	resp, ok := respMsg.(*msg.LoginResp)
	if !ok {
		return fmt.Errorf("invalid login resp type")
	}

	if resp.Error != "" {
		return fmt.Errorf("login failed: %s", resp.Error)
	}

	s.runID = resp.RunID
	s.mu.Lock()
	s.connected = true
	s.mu.Unlock()
	log.Printf("Login success, RunID: %s", s.runID)
	return nil
}

func (s *Service) registerProxy(name string, cfg ProxyConfig) error {
	req := &msg.NewProxy{
		ProxyName:    name,
		TunnelID:     cfg.TunnelID, // 填充 TunnelID
		ProxyType:    cfg.Type,
		RemotePort:   cfg.RemotePort,
		CustomDomain: cfg.CustomDomain,
	}

	s.mu.Lock()
	conn := s.conn
	s.mu.Unlock()

	if conn == nil {
		return fmt.Errorf("connection not ready")
	}

	if err := msg.WriteMsg(conn, req); err != nil {
		return err
	}

	return nil
}

func (s *Service) handleMessages() error {
	for {
		select {
		case <-s.stopCh:
			return nil
		default:
		}
		// 这里 conn 在 runOnce 中被 defer Close，但这里需要持续读取
		// 如果 conn 被 Close，ReadMsg 会返回错误
		s.mu.Lock()
		conn := s.conn
		s.mu.Unlock()

		if conn == nil {
			return fmt.Errorf("connection closed")
		}

		rawMsg, err := msg.ReadMsg(conn)
		if err != nil {
			return fmt.Errorf("read msg failed: %v", err)
		}

		switch m := rawMsg.(type) {
		case *msg.NewProxyResp:
			if m.Error != "" {
				log.Printf("Proxy %s register failed: %s", m.ProxyName, m.Error)
			} else {
				log.Printf("Proxy %s registered success, remote: %s", m.ProxyName, m.RemoteAddr)
			}
		case *msg.ReqWorkConn:
			// 服务端请求建立工作连接
			go s.handleReqWorkConn(m)
		case *msg.Pong:
			// log.Printf("Receive Pong")
		default:
			log.Printf("Unknown msg type: %T", m)
		}
	}
}

func (s *Service) handleReqWorkConn(m *msg.ReqWorkConn) {
	// 建立新连接
	addr := utils.StringAddr(s.config.Server.Addr, s.config.Server.Port)
	workConn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Printf("Dial work conn failed: %v", err)
		return
	}

	// 发送 NewWorkConn 消息
	req := &msg.NewWorkConn{
		RunID:     s.runID,
		ProxyName: m.ProxyName,
	}
	if err := msg.WriteMsg(workConn, req); err != nil {
		log.Printf("Write NewWorkConn msg failed: %v", err)
		workConn.Close()
		return
	}

	// 找到对应的 ProxyManager 并处理连接
	s.mu.Lock()
	pm, ok := s.managers[m.ProxyName]
	s.mu.Unlock()

	if !ok {
		log.Printf("Proxy manager for %s not found", m.ProxyName)
		workConn.Close()
		return
	}

	pm.HandleWorkConn(workConn)
}

func (s *Service) heartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()
		conn := s.conn
		s.mu.Unlock()

		if conn == nil {
			return
		}

		ping := &msg.Ping{
			Timestamp: time.Now().Unix(),
		}
		if err := msg.WriteMsg(conn, ping); err != nil {
			log.Printf("Send heartbeat failed: %v", err)
			// 发送失败通常意味着连接断开，handleMessages 会感知并退出
			return
		}
	}
}

// RegisterProxyDynamic 动态注册代理
func (s *Service) RegisterProxyDynamic(name string, cfg ProxyConfig) error {
	s.mu.Lock()
	s.config.Proxies[name] = cfg
	conn := s.conn
	s.mu.Unlock()

	// 如果未连接，配置已更新，下次重连会自动注册
	if conn == nil {
		return nil
	}

	// 初始化本地管理器
	s.mu.Lock()
	if _, ok := s.managers[name]; !ok {
		s.managers[name] = proxy.NewProxyManager(cfg.LocalIP, cfg.LocalPort)
	}
	s.mu.Unlock()

	// 发送注册消息
	return s.registerProxy(name, cfg)
}

// CloseProxy 关闭代理
func (s *Service) CloseProxy(name string) error {
	s.mu.Lock()
	delete(s.config.Proxies, name)
	delete(s.managers, name)
	conn := s.conn
	s.mu.Unlock()

	if conn == nil {
		return nil
	}

	req := &msg.CloseProxy{
		ProxyName: name,
	}
	return msg.WriteMsg(conn, req)
}

// StopAllTunnels 停止所有隧道
func (s *Service) StopAllTunnels() error {
	s.mu.Lock()
	// 先获取所有代理名称，避免遍历时修改 map
	var names []string
	for name := range s.config.Proxies {
		names = append(names, name)
	}
	s.mu.Unlock()

	// 逐个关闭
	for _, name := range names {
		if err := s.CloseProxy(name); err != nil {
			log.Printf("Failed to stop tunnel %s: %v", name, err)
			// 继续关闭其他隧道，不立即返回错误
		}
	}
	return nil
}
