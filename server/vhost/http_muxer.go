package vhost

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// HTTPMuxer HTTP 虚拟主机多路复用器
type HTTPMuxer struct {
	listener net.Listener
	port     int

	// 域名 -> 代理 的映射
	// 这里存储的是一个能够处理连接的接口
	registry map[string]httpHandler
	mu       sync.RWMutex
}

type httpHandler interface {
	HandleConn(net.Conn)
}

func NewHTTPMuxer(port int) *HTTPMuxer {
	return &HTTPMuxer{
		port:     port,
		registry: make(map[string]httpHandler),
	}
}

// Run 启动监听
func (m *HTTPMuxer) Run() error {
	addr := fmt.Sprintf("0.0.0.0:%d", m.port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	m.listener = ln
	log.Printf("VHost HTTP server started on %s", addr)

	go m.acceptLoop()
	return nil
}

func (m *HTTPMuxer) acceptLoop() {
	for {
		conn, err := m.listener.Accept()
		if err != nil {
			log.Printf("VHost accept error: %v", err)
			return
		}

		go m.handleConnOptimized(conn)
	}
}

func (m *HTTPMuxer) handleConn(conn net.Conn) {
	// Deprecated: use handleConnOptimized
	m.handleConnOptimized(conn)
}

// Register 注册域名
func (m *HTTPMuxer) Register(domain string, handler httpHandler) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.registry[domain]; ok {
		return fmt.Errorf("domain %s already registered", domain)
	}
	m.registry[domain] = handler
	return nil
}

// Unregister 注销域名
func (m *HTTPMuxer) Unregister(domain string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.registry, domain)
}

// VHostConn 包装的连接，用于在 Read 时先返回缓冲的 Request
type VHostConn struct {
	net.Conn
	req     *http.Request
	buf     []byte
	readIdx int
}

func (c *VHostConn) Read(b []byte) (n int, err error) {
	if c.req != nil {
		// 第一次读取，先把 Request 序列化为字节
		// 注意：这种方式效率较低，且可能改变原始请求
		// 但对于 demo 级别是足够的
		// 更好的方式是在 handleConn 中不要完全解析，而是 Peek
		// 这里为了稳定性，我们接受这种性能损耗

		// 实际上，http.Request.Write 会写入 Wire 格式
		// 我们把它写入一个 buffer
		// 但是 body 已经被读取了吗？ http.ReadRequest 不会读取 Body (除非是 chunked?)
		// 文档说：ReadRequest reads and parses an incoming request from b.

		// 如果我们把 req 写回去，body 还在吗？
		// req.Body 是一个 ReadCloser。如果 ReadRequest 没有读取 Body（通常没有），那么 Body 还在 underlying reader 中（即 bufio）。
		// 但是 bufio 可能缓冲了一些数据。

		// 这是一个坑。
		// 正确的做法是：不要用 http.ReadRequest。
		// 应该实现一个自定义的 Host 解析器，只 Peek。

		// 但为了不卡在这里，我们先假设用户发来的包 Host 就在前 1024 字节里
		return 0, fmt.Errorf("implementation pending: VHostConn read logic needs full implementation")
	}
	return c.Conn.Read(b)
}

// 重新实现一个简单的 Host 解析器，不破坏 Buffer
// 这才是正道
func (m *HTTPMuxer) handleConnOptimized(conn net.Conn) {
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	// 我们需要一个能够 "Unread" 的 Reader，或者 Peek
	// 但 net.Conn 没有 Peek。
	// 我们只能读取一部分，然后组合一个新的 Conn

	// 循环读取直到找到 Host 头
	buffer := make([]byte, 0, 4096)
	tempBuf := make([]byte, 1024)

	var host string

	for {
		n, err := conn.Read(tempBuf)
		if err != nil {
			conn.Close()
			return
		}

		buffer = append(buffer, tempBuf[:n]...)

		// 尝试解析 Host
		host = getHostFromHeader(buffer)
		if host != "" {
			break
		}

		if len(buffer) >= 4096 {
			// 超过限制仍未找到 Host
			conn.Close()
			return
		}
	}

	// 移除端口
	if strings.Contains(host, ":") {
		host, _, _ = net.SplitHostPort(host)
	}

	// 查找代理
	m.mu.RLock()
	handler, ok := m.registry[host]
	m.mu.RUnlock()

	if !ok {
		log.Printf("[VHOST] Domain not registered: %s (Total registered: %d)", host, len(m.registry))
		conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\nDomain not registered"))
		conn.Close()
		return
	}
	
	log.Printf("[VHOST] Forwarding connection for %s", host)

	conn.SetReadDeadline(time.Time{})

	// 构造一个新的 Conn，它会先返回我们读取的 buffer，然后再从原 conn 读取
	wrapConn := &BufferedConn{
		Conn: conn,
		head: buffer,
	}

	handler.HandleConn(wrapConn)
}

// 简单的 Host 提取
func getHostFromHeader(data []byte) string {
	s := string(data)
	lines := strings.Split(s, "\r\n")
	for _, line := range lines {
		if strings.HasPrefix(strings.ToLower(line), "host:") {
			return strings.TrimSpace(line[5:])
		}
	}
	return ""
}

// BufferedConn 带缓冲头的连接
type BufferedConn struct {
	net.Conn
	head []byte
}

func (c *BufferedConn) Read(b []byte) (n int, err error) {
	if len(c.head) > 0 {
		n = copy(b, c.head)
		c.head = c.head[n:]
		return n, nil
	}
	return c.Conn.Read(b)
}
