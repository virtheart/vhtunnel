package client

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var GlobalConfig Config

type Config struct {
	Console ConsoleConfig `yaml:"console"`
	Web     WebConfig     `yaml:"web"`
	Log     LogConfig     `yaml:"log"`
	// 以下字段为了兼容 service.go 的旧逻辑，暂时保留，但不再从 yaml 读取，而是运行时动态填充
	Server  ServerConfig           `yaml:"-"`
	User    UserConfig             `yaml:"-"`
	Proxies map[string]ProxyConfig `yaml:"-"`
}

type ConsoleConfig struct {
	Addr string `yaml:"addr"`
}

type WebConfig struct {
	Port     int    `yaml:"port"`
	BindAddr string `yaml:"bind_addr"`
}

type ServerConfig struct {
	Addr string `yaml:"addr"`
	Port int    `yaml:"port"`
}

type UserConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Token    string `yaml:"-"` // 动态填充
	Secret   string `yaml:"-"` // 动态填充
}

type ProxyConfig struct {
	TunnelID     uint   `yaml:"-"` // 添加 TunnelID
	Type         string `yaml:"type"`
	LocalIP      string `yaml:"local_ip"`
	LocalPort    int    `yaml:"local_port"`
	RemotePort   int    `yaml:"remote_port"`
	CustomDomain string `yaml:"custom_domain"`
}

type LogConfig struct {
	Level    string `yaml:"level"`
	Filename string `yaml:"filename"`
}

// LoadConfig 加载配置
func LoadConfig(path string) error {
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

	// 初始化 Proxies map，避免空指针
	GlobalConfig.Proxies = make(map[string]ProxyConfig)

	err = yaml.Unmarshal(data, &GlobalConfig)
	if err != nil {
		return err
	}

	// fmt.Printf("Config loaded from: %s\n", foundPath)
	return nil
}
