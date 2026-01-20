package utils

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"strconv"
)

// GenerateID 生成随机ID
func GenerateID() (string, error) {
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// CheckTCPPort 检查TCP端口是否可用
func CheckTCPPort(port int) bool {
	ln, err := net.Listen("tcp", StringAddr("0.0.0.0", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// StringAddr 格式化地址
func StringAddr(host string, port int) string {
	return net.JoinHostPort(host, strconv.Itoa(port))
}

// NewID 生成一个新的随机 ID
func NewID() string {
	id, _ := GenerateID()
	return id
}
