package msg

import (
	"net"
)

const (
	TypeLogin              = 'o'
	TypeLoginResp          = '1'
	TypeNewProxy           = 'p'
	TypeNewProxyResp       = '2'
	TypeCloseProxy         = 'c'
	TypeNewWorkConn        = 'w'
	TypeReqWorkConn        = 'r'
	TypeStartWorkConn      = 's'
	TypeNewVisitorConn     = 'v'
	TypeNewVisitorConnResp = '3'
	TypePing               = 'h'
	TypePong               = '4'
	TypeUDPPacket          = 'u'
)

var msgTypeMap = map[byte]interface{}{
	TypeLogin:              Login{},
	TypeLoginResp:          LoginResp{},
	TypeNewProxy:           NewProxy{},
	TypeNewProxyResp:       NewProxyResp{},
	TypeCloseProxy:         CloseProxy{},
	TypeNewWorkConn:        NewWorkConn{},
	TypeReqWorkConn:        ReqWorkConn{},
	TypeStartWorkConn:      StartWorkConn{},
	TypeNewVisitorConn:     NewVisitorConn{},
	TypeNewVisitorConnResp: NewVisitorConnResp{},
	TypePing:               Ping{},
	TypePong:               Pong{},
	TypeUDPPacket:          UDPPacket{},
}

// Message 消息接口
type Message interface{}

// Login 客户端登录消息
type Login struct {
	// User      string `json:"user"` // 废弃
	// Password  string `json:"password,omitempty"` // 废弃
	Token     string `json:"token"`  // 新增 Token 字段
	Secret    string `json:"secret"` // 新增 Secret 字段
	Version   string `json:"version"`
	Timestamp int64  `json:"timestamp"`
	RunID     string `json:"run_id,omitempty"`
}

// LoginResp 登录响应
type LoginResp struct {
	Version string `json:"version,omitempty"`
	RunID   string `json:"run_id,omitempty"`
	Error   string `json:"error,omitempty"`
}

// NewProxy 创建代理
type NewProxy struct {
	ProxyName      string            `json:"proxy_name,omitempty"`
	TunnelID       uint              `json:"tunnel_id,omitempty"` // 隧道ID，用于状态上报
	ProxyType      string            `json:"proxy_type,omitempty"`
	UseEncryption  bool              `json:"use_encryption,omitempty"`
	UseCompression bool              `json:"use_compression,omitempty"`
	Group          string            `json:"group,omitempty"`
	GroupKey       string            `json:"group_key,omitempty"`
	Metas          map[string]string `json:"metas,omitempty"`

	// tcp and udp only
	RemotePort int `json:"remote_port,omitempty"`

	// http and https only
	CustomDomain      string            `json:"custom_domain,omitempty"`
	CustomDomains     []string          `json:"custom_domains,omitempty"`
	SubDomain         string            `json:"subdomain,omitempty"`
	Locations         []string          `json:"locations,omitempty"`
	HTTPUser          string            `json:"http_user,omitempty"`
	HTTPPwd           string            `json:"http_pwd,omitempty"`
	HostHeaderRewrite string            `json:"host_header_rewrite,omitempty"`
	Headers           map[string]string `json:"headers,omitempty"`
}

// NewProxyResp 创建代理响应
type NewProxyResp struct {
	ProxyName  string `json:"proxy_name,omitempty"`
	RemoteAddr string `json:"remote_addr,omitempty"`
	Error      string `json:"error,omitempty"`
}

// CloseProxy 关闭代理
type CloseProxy struct {
	ProxyName string `json:"proxy_name,omitempty"`
}

// NewWorkConn 新工作连接
type NewWorkConn struct {
	RunID        string `json:"run_id,omitempty"`
	ProxyName    string `json:"proxy_name,omitempty"` // 添加字段
	PrivilegeKey string `json:"privilege_key,omitempty"`
	Timestamp    int64  `json:"timestamp,omitempty"`
}

// ReqWorkConn 请求工作连接
type ReqWorkConn struct {
	ProxyName string `json:"proxy_name,omitempty"` // 添加字段
}

// StartWorkConn 开始工作连接
type StartWorkConn struct {
	ProxyName string `json:"proxy_name,omitempty"`
	SrcAddr   string `json:"src_addr,omitempty"`
	DstAddr   string `json:"dst_addr,omitempty"`
	SrcPort   uint16 `json:"src_port,omitempty"`
	DstPort   uint16 `json:"dst_port,omitempty"`
	Error     string `json:"error,omitempty"`
}

// NewVisitorConn 新访问者连接
type NewVisitorConn struct {
	RunID          string `json:"run_id,omitempty"`
	ProxyName      string `json:"proxy_name,omitempty"`
	SignKey        string `json:"sign_key,omitempty"`
	Timestamp      int64  `json:"timestamp,omitempty"`
	UseEncryption  bool   `json:"use_encryption,omitempty"`
	UseCompression bool   `json:"use_compression,omitempty"`
}

// NewVisitorConnResp 新访问者连接响应
type NewVisitorConnResp struct {
	ProxyName string `json:"proxy_name,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Ping 心跳包
type Ping struct {
	PrivilegeKey string `json:"privilege_key,omitempty"`
	Timestamp    int64  `json:"timestamp,omitempty"`
}

// Pong 心跳响应
type Pong struct {
	Error string `json:"error,omitempty"`
}

// UDPPacket UDP数据包
type UDPPacket struct {
	Content    string       `json:"c,omitempty"`
	LocalAddr  *net.UDPAddr `json:"l,omitempty"`
	RemoteAddr *net.UDPAddr `json:"r,omitempty"`
}
