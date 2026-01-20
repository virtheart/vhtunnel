package client

import (
	"fmt"
	"log"
	"net"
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
}

func NewService(cfg Config) *Service {
	return &Service{
		config:   cfg,
		managers: make(map[string]*proxy.ProxyManager),
	}
}

// Run 启动客户端
func (s *Service) Run() error {
	for {
		if err := s.runOnce(); err != nil {
			log.Printf("Client error: %v", err)
		}

		log.Printf("Reconnecting in 5 seconds...")
		time.Sleep(5 * time.Second)
	}
}

func (s *Service) runOnce() error {
	// 1. 连接服务端
	if err := s.login(); err != nil {
		return err
	}
	defer s.conn.Close()

	// 2. 注册所有代理
	for name, pCfg := range s.config.Proxies {
		if err := s.registerProxy(name, pCfg); err != nil {
			log.Printf("Register proxy %s failed: %v", name, err)
			continue
		}

		// 初始化本地管理器
		if _, ok := s.managers[name]; !ok {
			s.managers[name] = proxy.NewProxyManager(pCfg.LocalIP, pCfg.LocalPort)
		}
	}

	// 3. 保持心跳和消息处理
	// 心跳改为在 handleMessages 中使用 select 结合 ticker 处理，或者单独协程但需要感知连接断开
	// 这里为了简单，单独启动心跳协程，当 handleMessages 返回（连接断开）时，心跳协程也会因为写入失败而退出
	go s.heartbeat()
	return s.handleMessages()
}

func (s *Service) login() error {
	addr := utils.StringAddr(s.config.Server.Addr, s.config.Server.Port)
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return fmt.Errorf("connect to server %s failed: %v", addr, err)
	}
	s.conn = conn

	// 发送登录消息
	loginMsg := &msg.Login{
		User:      s.config.User.Username,
		Password:  s.config.User.Password,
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
	log.Printf("Login success, RunID: %s", s.runID)
	return nil
}

func (s *Service) registerProxy(name string, cfg ProxyConfig) error {
	req := &msg.NewProxy{
		ProxyName:    name,
		ProxyType:    cfg.Type,
		RemotePort:   cfg.RemotePort,
		CustomDomain: cfg.CustomDomain,
	}

	if err := msg.WriteMsg(s.conn, req); err != nil {
		return err
	}

	// 等待响应 (这里简化为同步等待，实际应该异步)
	// 注意：这里的简单实现会导致如果服务端先发送了 Ping，这里会错乱
	// 正确的做法是在 handleMessages 中处理所有响应
	// 但为了简化初始化流程，假设服务端在处理完所有 NewProxy 前不会发送其他主动请求
	return nil
}

func (s *Service) handleMessages() error {
	for {
		rawMsg, err := msg.ReadMsg(s.conn)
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
	pm, ok := s.managers[m.ProxyName]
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
		ping := &msg.Ping{
			Timestamp: time.Now().Unix(),
		}
		if err := msg.WriteMsg(s.conn, ping); err != nil {
			log.Printf("Send heartbeat failed: %v", err)
			return
		}
	}
}
