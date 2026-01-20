package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ConsoleClient Console API 客户端
type ConsoleClient struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewConsoleClient 创建客户端
func NewConsoleClient(addr, token string) *ConsoleClient {
	return &ConsoleClient{
		baseURL: addr + "/api/v1",
		token:   token,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// AuthenticateUser 验证用户
// 实际上应该是客户端拿着 Token 来，服务端去 Console 验证 Token
// 或者客户端拿着账号密码，服务端帮它去 Console 登录 (这里采用这种方式，复用 Console 的登录接口)
func (c *ConsoleClient) AuthenticateUser(username, password string) (bool, error) {
	data := map[string]string{
		"username": username,
		"password": password,
	}
	body, _ := json.Marshal(data)

	// 调用 Console 的登录接口
	req, err := http.NewRequest("POST", c.baseURL+"/auth/login", bytes.NewBuffer(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true, nil
	}
	
	if resp.StatusCode == http.StatusUnauthorized {
		return false, nil
	}

	return false, fmt.Errorf("auth failed with status: %d", resp.StatusCode)
}

// CheckQuota 检查配额
func (c *ConsoleClient) CheckQuota(username string) (bool, error) {
	// TODO: 调用 Console API 检查
	return true, nil
}

// RegisterNode 注册节点
func (c *ConsoleClient) RegisterNode(name, ip string, port int) error {
	data := map[string]interface{}{
		"name":      name,
		"ip":        ip,
		"bind_port": port,
	}
	body, _ := json.Marshal(data)

	req, err := http.NewRequest("POST", c.baseURL+"/nodes/register", bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("register node failed, status: %d", resp.StatusCode)
	}

	return nil
}
