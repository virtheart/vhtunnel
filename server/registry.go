package server

import (
	"log"
	"time"
)

// Registry 节点注册器
type Registry struct {
	server *Server
	stop   chan struct{}

	cpuPrevTotal uint64
	cpuPrevIdle  uint64
	cpuPrevOK    bool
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

	ticker := time.NewTicker(5 * time.Second)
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
	ip := cfg.AdvertiseAddr
	if ip == "" {
		ip = cfg.BindAddr
	}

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
	cpuPct := cpuUsagePercent(&r.cpuPrevTotal, &r.cpuPrevIdle, &r.cpuPrevOK)
	memPct := memUsagePercent()

	err := r.server.consoleClient.Heartbeat(HeartbeatMetrics{
		CPUPct:    cpuPct,
		MemPct:    memPct,
		ConnCount: r.server.concurrency.ActiveConnCount(),
	})
	if err != nil {
		log.Printf("Heartbeat error: %v", err)
		// 如果心跳失败（比如404），可能需要重新注册？
		// 暂时简单记录日志
	} else {
		// log.Printf("Heartbeat success")
	}
}
