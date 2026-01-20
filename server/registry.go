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
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// 立即注册一次
	r.register()

	for {
		select {
		case <-ticker.C:
			r.register()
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

	err := r.server.consoleClient.RegisterNode(
		"node-1", // TODO: 从配置读取节点名称
		ip,
		cfg.BindPort,
	)

	if err != nil {
		log.Printf("Register node error: %v", err)
	} else {
		log.Printf("Node registered successfully")
	}
}
