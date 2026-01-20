package proxy

import (
	"io"
	"log"
	"net"
	"vhtunnel/pkg/msg"
	"vhtunnel/pkg/utils"
)

// ProxyManager 客户端代理管理器
type ProxyManager struct {
	// 本地监听配置
	localIP   string
	localPort int
}

func NewProxyManager(localIP string, localPort int) *ProxyManager {
	return &ProxyManager{
		localIP:   localIP,
		localPort: localPort,
	}
}

// HandleWorkConn 处理来自服务端的工作连接
func (pm *ProxyManager) HandleWorkConn(workConn net.Conn) {
	// 连接本地服务
	localAddr := utils.StringAddr(pm.localIP, pm.localPort)
	localConn, err := net.Dial("tcp", localAddr)
	if err != nil {
		log.Printf("Dial local service %s error: %v", localAddr, err)
		workConn.Close()
		return
	}

	// 转发数据
	go func() {
		defer localConn.Close()
		defer workConn.Close()
		_, _ = io.Copy(localConn, workConn)
	}()

	go func() {
		defer localConn.Close()
		defer workConn.Close()
		_, _ = io.Copy(workConn, localConn)
	}()
}

// BuildNewProxyMsg 构建代理注册消息
func BuildNewProxyMsg(name string, cfg interface{}) *msg.NewProxy {
	// 这里需要根据 cfg 的实际类型来构建，目前简化为直接处理 TCP
	// 在实际实现中，Client 的 Config 结构体应该直接包含 ProxyConfig
	return nil // 暂时不使用这个方法，逻辑放在 Service 中
}
