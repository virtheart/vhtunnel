package client

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var GlobalConfig Config

type Config struct {
	Server  ServerConfig           `yaml:"server"`
	User    UserConfig             `yaml:"user"`
	Proxies map[string]ProxyConfig `yaml:"proxies"`
	Log     LogConfig              `yaml:"log"`
}

type ServerConfig struct {
	Addr string `yaml:"addr"`
	Port int    `yaml:"port"`
}

type UserConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type ProxyConfig struct {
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

	err = yaml.Unmarshal(data, &GlobalConfig)
	if err != nil {
		return err
	}

	fmt.Printf("Config loaded from: %s\n", foundPath)
	return nil
}
