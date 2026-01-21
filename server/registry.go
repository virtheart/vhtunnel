package server

import (
	"log"
	"time"
)

// Registry 节点注册器
type Registry struct {
	server *Server
	stop   chan struct{}
}

func NewRegistry(server *Server) *Registry {
	return &Registry{
		server: server,
		stop:   make(chan struct{}),
	}
}

func (r *Registry) Start() {
	go r.run()
}

func (r *Registry) Stop() {
	close(r.stop)
}

func (r *Registry) run() {
	// 启动时连接 Console (上线)
	r.connect()

	// 之后每30秒发送心跳
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.heartbeat()
		case <-r.stop:
			return
		}
	}
}

func (r *Registry) connect() {
	cfg := r.server.config.Server
	// 使用配置的 BindAddr 作为节点 IP 上报
	// 如果 BindAddr 为 0.0.0.0，Console 端会自动忽略，保留数据库中已配置的公网 IP
	ip := cfg.BindAddr

	// 此时节点应该已经在 Console 创建，这里只是通知 Console 节点上线
	// name 不再需要传递，Console 通过 Secret 识别
	err := r.server.consoleClient.ConnectNode(
		"", // name 传空
		ip,
		cfg.BindPort,
	)

	if err != nil {
		log.Printf("Connect node to console error: %v", err)
	} else {
		log.Printf("Node connected to console successfully")
	}
}

func (r *Registry) heartbeat() {
	// 只要 config.yaml 配置了正确的 secret
	err := r.server.consoleClient.Heartbeat("")
	if err != nil {
		log.Printf("Heartbeat error: %v", err)
		// 如果心跳失败（比如404），可能需要重新注册？
		// 暂时简单记录日志
	} else {
		// log.Printf("Heartbeat success")
	}
}
