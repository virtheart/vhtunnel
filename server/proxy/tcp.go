package proxy

import (
	"fmt"
	"log"
	"net"
	"vhtunnel/pkg/msg"
	"vhtunnel/pkg/utils"
)

// TCPProxy TCP 代理实现
type TCPProxy struct {
	*BaseProxy

	listener net.Listener
}

func NewTCPProxy(cfg *msg.NewProxy, getWorkConnFn func(), onUserConnStart func() (func(), error)) *TCPProxy {
	return &TCPProxy{
		BaseProxy: NewBaseProxy(cfg, getWorkConnFn, onUserConnStart),
	}
}

func (p *TCPProxy) Run() error {
	addr := utils.StringAddr("0.0.0.0", p.remotePort)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen tcp %s error: %v", addr, err)
	}
	p.listener = ln

	log.Printf("[TCP] Proxy %s started on %s", p.name, addr)

	go p.acceptLoop()
	return nil
}

func (p *TCPProxy) acceptLoop() {
	for {
		conn, err := p.listener.Accept()
		if err != nil {
			p.mu.RLock()
			if !p.closed {
				log.Printf("[TCP] Proxy %s accept error: %v", p.name, err)
			}
			p.mu.RUnlock()
			return
		}

		go p.handleConn(conn)
	}
}

func (p *TCPProxy) handleConn(userConn net.Conn) {
	// 获取工作连接 (从 Client 端)
	// 这里需要一种机制通知 Control 需要新的工作连接
	// 暂时的简化逻辑：BaseProxy 应该有一个请求连接的回调或通道

	// 由于 GetWorkConn 是阻塞的，我们需要确保 Control 能够响应 ReqWorkConn
	workConn, err := p.GetWorkConn()
	if err != nil {
		log.Printf("[TCP] Proxy %s get work conn error: %v", p.name, err)
		userConn.Close()
		return
	}

	p.HandleUserConnection(userConn, workConn)
}

func (p *TCPProxy) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return
	}
	p.closed = true

	if p.listener != nil {
		p.listener.Close()
	}
	close(p.workConnChan)
}

func (p *TCPProxy) GetRemoteAddr() string {
	return fmt.Sprintf(":%d", p.remotePort)
}
