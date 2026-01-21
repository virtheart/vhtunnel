package server

import (
	"fmt"
	"log"
	"net"
	"sync"
	"vhtunnel/pkg/msg"
	"vhtunnel/pkg/utils"
	"vhtunnel/server/vhost"
)

// Server 服务端结构
type Server struct {
	config Config

	// 监听器
	listener net.Listener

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
	log.Printf("New client login: %s (Token: %s...)", loginMsg.RunID, func() string {
		if len(loginMsg.Token) > 10 {
			return loginMsg.Token[:10]
		}
		return loginMsg.Token
	}())

	// 验证 Login 消息 (调用 Console API，验证 Token)
	// 如果是客户端直接配置了 Secret，则优先验证 Secret
	// 但当前逻辑主要是验证用户 Token
	// 如果 loginMsg.Secret 不为空，说明客户端尝试用 Secret 登录？
	// 这里我们还是统一用 AuthenticateUser，内部会检查 Token 是否有效
	// 注意：客户端现在会同时发送 Token 和 Secret（如果有），但 Secret 目前主要用于节点验证，用户登录还是靠 Token。
	// 如果您想验证 Secret，需要在 consoleClient.AuthenticateUser 中支持，或者在这里单独验证。
	// 目前保持原样，只验证 Token。
	ok, username, _, err := s.consoleClient.AuthenticateUser(loginMsg.Token)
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
	// 如果 RunID 为空，生成一个新的
	runID := loginMsg.RunID
	if runID == "" {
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
	ctl := NewControl(conn, s.consoleClient, s.httpMuxer, username)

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
