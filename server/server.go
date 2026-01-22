package server

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
	"vhtunnel/pkg/msg"
	"vhtunnel/pkg/utils"
	"vhtunnel/server/vhost"
)

// Server 服务端结构
type Server struct {
	config Config

	// 监听器
	listener net.Listener

	concurrency *ConcurrencyManager

	// Console 客户端
	consoleClient *ConsoleClient

	// 注册器
	registry *Registry

	// HTTP 复用器
	httpMuxer *vhost.HTTPMuxer

	// 控制管理器 (用于查找代理)
	// 简单的实现：这里暂时不维护全局 Control 列表，
	// 而是让 handleNewWorkConn 无法找到代理，因为我们没有全局代理映射。
	// FRP 中有个 ControlManager。
	// 这里为了简单，我们让 Control 在创建代理时，把代理注册到一个全局 Map 中？
	// 或者，我们引入一个 sync.Map 来存储所有 RunID -> Control
	// 但是 NewWorkConn 消息里带有 RunID 吗？
	// 消息定义：NewWorkConn { RunID, ProxyName }

	// 我们需要一个全局的 RunID -> Control 映射
	controls sync.Map // map[string]*Control
}

// NewServer 创建服务端实例
func NewServer(cfg Config) (*Server, error) {
	s := &Server{
		config:        cfg,
		consoleClient: NewConsoleClient(cfg.Console.Addr, cfg.Node.Secret), // 使用 Node.Secret
		concurrency:   NewConcurrencyManager(),
	}
	s.registry = NewRegistry(s)

	if cfg.Server.VhostHTTPPort > 0 {
		s.httpMuxer = vhost.NewHTTPMuxer(cfg.Server.VhostHTTPPort)
	}

	return s, nil
}

// Run 启动服务
func (s *Server) Run() error {
	// 启动注册
	s.registry.Start()
	defer s.registry.Stop()

	// 启动并发上报循环
	go s.reportConcurrencyLoop()

	// 启动 HTTP 复用器
	if s.httpMuxer != nil {
		if err := s.httpMuxer.Run(); err != nil {
			return fmt.Errorf("start vhost http muxer error: %v", err)
		}
	}

	addr := utils.StringAddr(s.config.Server.BindAddr, s.config.Server.BindPort)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen tcp %s error: %v", addr, err)
	}
	s.listener = ln
	log.Printf("Server listening on %s", addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) reportConcurrencyLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		counts := s.concurrency.GetUserCounts()
		if len(counts) > 0 {
			if err := s.consoleClient.ReportConcurrency(counts); err != nil {
				log.Printf("Report concurrency failed: %v", err)
			}
		}
	}
}

// handleConnection 处理新连接
func (s *Server) handleConnection(conn net.Conn) {
	// 读取第一个消息，期望是 Login 或 NewWorkConn
	rawMsg, err := msg.ReadMsg(conn)
	if err != nil {
		log.Printf("Read message error: %v", err)
		conn.Close()
		return
	}

	switch m := rawMsg.(type) {
	case *msg.Login:
		s.handleLogin(conn, m)
	case *msg.NewWorkConn:
		s.handleNewWorkConn(conn, m)
	default:
		log.Printf("First message must be login or new work conn, got %T", m)
		conn.Close()
	}
}

func (s *Server) handleNewWorkConn(conn net.Conn, m *msg.NewWorkConn) {
	// 根据 RunID 找到对应的 Control
	value, ok := s.controls.Load(m.RunID)
	if !ok {
		log.Printf("Control for RunID %s not found", m.RunID)
		conn.Close()
		return
	}

	ctl := value.(*Control)

	// 找到对应的 Proxy
	ctl.mu.RLock()
	p, ok := ctl.proxies[m.ProxyName]
	ctl.mu.RUnlock()

	if !ok {
		log.Printf("Proxy %s not found in control %s", m.ProxyName, m.RunID)
		conn.Close()
		return
	}

	// 交给 Proxy 处理
	if err := p.HandleWorkConn(conn); err != nil {
		log.Printf("Handle work conn error: %v", err)
		conn.Close()
	}
}

func (s *Server) handleLogin(conn net.Conn, loginMsg *msg.Login) {
	log.Printf("New client login")

	// 验证 Login 消息 (调用 Console API，验证 Token)
	ok, username, userID, quota, err := s.consoleClient.AuthenticateUser(loginMsg.Token)
	if err != nil {
		log.Printf("Authenticate token error: %v", err)
		s.sendLoginError(conn, "Internal server error")
		conn.Close()
		return
	}
	if !ok {
		log.Printf("Token authentication failed")
		s.sendLoginError(conn, "Invalid token")
		conn.Close()
		return
	}

	log.Printf("Client authenticated: %s", username)

	// 响应 LoginResp
	runID := utils.NewID()
	for {
		if _, ok := s.controls.Load(runID); !ok {
			break
		}
		runID = utils.NewID()
	}

	resp := &msg.LoginResp{
		RunID:   runID,
		Version: "1.0.0",
	}
	if err := msg.WriteMsg(conn, resp); err != nil {
		log.Printf("Write login resp error: %v", err)
		conn.Close()
		return
	}

	// 进入控制循环
	// 使用验证通过的 username
	ctl := NewControl(conn, s.consoleClient, s.httpMuxer, username, userID, quota, s.concurrency)

	// 注册 Control
	s.controls.Store(runID, ctl)
	defer s.controls.Delete(runID)

	ctl.Run()
}

func (s *Server) sendLoginError(conn net.Conn, errorMsg string) {
	resp := &msg.LoginResp{
		Error: errorMsg,
	}
	msg.WriteMsg(conn, resp)
}
