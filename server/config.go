package server

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var GlobalConfig Config

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Node    NodeConfig    `yaml:"node"` // 新增 Node 配置
	Console ConsoleConfig `yaml:"console"`
	Log     LogConfig     `yaml:"log"`
}

type ServerConfig struct {
	BindAddr      string `yaml:"bind_addr"`
	BindPort      int    `yaml:"bind_port"`
	KCPBindPort   int    `yaml:"kcp_bind_port"`
	VhostHTTPPort int    `yaml:"vhost_http_port"`
	Name          string `yaml:"name"`   // 新增节点名称
	Region        string `yaml:"region"` // 新增区域
}

type ConsoleConfig struct {
	Addr string `yaml:"addr"`
	// Token      string `yaml:"token"` // 废弃
	// Secret     string `yaml:"secret"` // 废弃
}

type NodeConfig struct {
	Secret string `yaml:"secret"` // 节点专属密钥
}

type LogConfig struct {
	Level    string `yaml:"level"`
	Filename string `yaml:"filename"`
}

// LoadConfig 加载配置
func LoadConfig(path string) error {
	// 尝试查找配置文件
	paths := []string{
		path,
		filepath.Join("config", path),
		filepath.Join("..", "config", path),
	}

	var data []byte
	var err error
	var foundPath string

	for _, p := range paths {
		if _, e := os.Stat(p); e == nil {
			data, err = os.ReadFile(p)
			if err == nil {
				foundPath = p
				break
			}
		}
	}

	if foundPath == "" {
		return fmt.Errorf("config file %s not found", path)
	}

	err = yaml.Unmarshal(data, &GlobalConfig)
	if err != nil {
		return err
	}

	fmt.Printf("Config loaded from: %s\n", foundPath)
	return nil
}
