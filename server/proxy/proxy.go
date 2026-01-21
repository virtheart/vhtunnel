package proxy

import (
	"fmt"
	"io"
	"net"
	"sync"
	"time"
	"vhtunnel/pkg/msg"
)

// Proxy 代理接口
type Proxy interface {
	Run() error
	Close()
	Name() string
	Type() string
	GetRemoteAddr() string
	HandleWorkConn(net.Conn) error
}

// BaseProxy 基础代理结构
type BaseProxy struct {
	name       string
	proxyType  string
	remotePort int

	// 工作连接通道
	workConnChan chan net.Conn

	// 请求工作连接的回调
	getWorkConnFn func()

	onUserConnStart func() (func(), error)

	mu     sync.RWMutex
	closed bool
}

func NewBaseProxy(cfg *msg.NewProxy, getWorkConnFn func(), onUserConnStart func() (func(), error)) *BaseProxy {
	return &BaseProxy{
		name:            cfg.ProxyName,
		proxyType:       cfg.ProxyType,
		remotePort:      cfg.RemotePort,
		workConnChan:    make(chan net.Conn),
		getWorkConnFn:   getWorkConnFn,
		onUserConnStart: onUserConnStart,
	}
}

func (p *BaseProxy) Name() string { return p.name }
func (p *BaseProxy) Type() string { return p.proxyType }

// GetWorkConn 获取一个工作连接
func (p *BaseProxy) GetWorkConn() (net.Conn, error) {
	// 通知 Control 需要新的连接
	if p.getWorkConnFn != nil {
		go p.getWorkConnFn()
	}

	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()

	select {
	case conn, ok := <-p.workConnChan:
		if !ok {
			return nil, fmt.Errorf("proxy closed")
		}
		return conn, nil
	case <-timer.C:
		return nil, fmt.Errorf("get work conn timeout")
	}
}

// HandleWorkConn 接收一个新的工作连接
func (p *BaseProxy) HandleWorkConn(conn net.Conn) error {
	select {
	case p.workConnChan <- conn:
		return nil
	default:
		// 如果通道满了或者没人接收，直接关闭连接
		// 这里简化处理，实际上 BaseProxy.GetWorkConn 应该会及时取走
		// 如果长时间没人取，说明没有 UserConn 在等待，可能是误发的工作连接
		conn.Close()
		return fmt.Errorf("work conn channel full or not waiting")
	}
}

// HandleUserConnection 处理用户连接 (转发数据)
func (p *BaseProxy) HandleUserConnection(userConn net.Conn, workConn net.Conn) {
	defer userConn.Close()
	defer workConn.Close()

	var release func()
	if p.onUserConnStart != nil {
		r, err := p.onUserConnStart()
		if err != nil {
			return
		}
		release = r
	}
	if release != nil {
		defer release()
	}

	// 数据转发
	// user -> work
	go func() {
		_, _ = io.Copy(workConn, userConn)
	}()

	// work -> user
	_, _ = io.Copy(userConn, workConn)
}
