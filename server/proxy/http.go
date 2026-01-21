package proxy

import (
	"fmt"
	"log"
	"net"
	"vhtunnel/pkg/msg"
	"vhtunnel/server/vhost"
)

type HTTPProxy struct {
	*BaseProxy
	customDomain string
	muxer        *vhost.HTTPMuxer
}

func NewHTTPProxy(m *msg.NewProxy, muxer *vhost.HTTPMuxer, getWorkConnFn func(), onUserConnStart func() (func(), error)) *HTTPProxy {
	return &HTTPProxy{
		BaseProxy:    NewBaseProxy(m, getWorkConnFn, onUserConnStart),
		customDomain: m.CustomDomain,
		muxer:        muxer,
	}
}

// 实现 vhost.httpHandler 接口
func (p *HTTPProxy) HandleConn(conn net.Conn) {
	p.handleConn(conn)
}

func (p *HTTPProxy) Run() error {
	if p.customDomain == "" {
		return fmt.Errorf("custom_domain is required for http proxy")
	}

	if err := p.muxer.Register(p.customDomain, p); err != nil {
		return fmt.Errorf("register domain %s failed: %v", p.customDomain, err)
	}

	log.Printf("[HTTP] Proxy %s registered domain: %s", p.name, p.customDomain)
	return nil
}

func (p *HTTPProxy) handleConn(userConn net.Conn) {
	// 获取工作连接 (从 Client 端)
	workConn, err := p.GetWorkConn()
	if err != nil {
		log.Printf("[HTTP] Proxy %s get work conn error: %v", p.name, err)
		userConn.Close()
		return
	}

	p.HandleUserConnection(userConn, workConn)
}

func (p *HTTPProxy) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return
	}
	p.closed = true

	// 注销域名
	if p.muxer != nil {
		p.muxer.Unregister(p.customDomain)
	}

	close(p.workConnChan)
}

func (p *HTTPProxy) GetRemoteAddr() string {
	return p.customDomain
}
