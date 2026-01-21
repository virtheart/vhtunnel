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
	// 启动时先注册一次
	r.register()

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

func (r *Registry) register() {
	cfg := r.server.config.Server
	// TODO: 获取本机外网IP，这里暂时使用配置的 bind_addr
	ip := cfg.BindAddr
	if ip == "0.0.0.0" {
		ip = "127.0.0.1"
	}

	name := cfg.Name
	if name == "" {
		name = "Default-Node"
		log.Printf("Warning: server name not configured, using default: %s", name)
	}

	err := r.server.consoleClient.ConnectNode(
		name,
		ip,
		cfg.BindPort,
	)

	if err != nil {
		log.Printf("Connect node error: %v", err)
	} else {
		log.Printf("Node connected successfully")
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
