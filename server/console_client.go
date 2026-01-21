package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ConsoleClient 控制台客户端
type ConsoleClient struct {
	baseURL string
	// token   string // 节点 Token (废弃)
	secret string // 节点专属密钥
	client *http.Client
}

func NewConsoleClient(baseURL, token, secret string) *ConsoleClient {
	return &ConsoleClient{
		baseURL: baseURL + "/api/v1", // 假设 API 前缀
		// token:   token,
		secret: secret,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// AuthenticateUser 验证用户 (JWT Token)
func (c *ConsoleClient) AuthenticateUser(token string) (bool, string, uint, error) {
	data := map[string]string{
		"token": token,
	}
	jsonData, _ := json.Marshal(data)

	req, err := http.NewRequest("POST", c.baseURL+"/auth/verify", bytes.NewBuffer(jsonData))
	if err != nil {
		return false, "", 0, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.secret != "" {
		req.Header.Set("X-Node-Secret", c.secret)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false, "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var res struct {
			Code int `json:"code"`
			Data struct {
				Valid    bool   `json:"valid"`
				Username string `json:"username"`
				UserID   uint   `json:"user_id"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
			return false, "", 0, err
		}
		if res.Code == 0 || res.Code == 200 {
			return res.Data.Valid, res.Data.Username, res.Data.UserID, nil
		}
	}
	return false, "", 0, nil
}

// ConnectNode 连接/注册节点
func (c *ConsoleClient) ConnectNode(name, ip string, port int) error {
	data := map[string]interface{}{
		"name":      name,
		"ip":        ip,
		"bind_port": port,
	}
	jsonData, _ := json.Marshal(data)

	req, err := http.NewRequest("POST", c.baseURL+"/nodes/connect", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.secret != "" {
		req.Header.Set("X-Node-Secret", c.secret)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("connect node failed, status: %d", resp.StatusCode)
	}

	return nil
}

// CheckTunnelPermission 检查隧道权限
func (c *ConsoleClient) CheckTunnelPermission(tunnelID uint, username string) error {
	data := map[string]interface{}{
		"tunnel_id": tunnelID,
		"username":  username,
	}
	jsonData, _ := json.Marshal(data)

	req, err := http.NewRequest("POST", c.baseURL+"/tunnels/check_permission", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.secret != "" {
		req.Header.Set("X-Node-Secret", c.secret)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("permission denied (status: %d)", resp.StatusCode)
	}

	return nil
}

// RegisterNode 注册节点 (已废弃，使用 ConnectNode)
func (c *ConsoleClient) RegisterNode(name, ip string, port int) error {
	return c.ConnectNode(name, ip, port)
}

// Heartbeat 发送心跳
func (c *ConsoleClient) Heartbeat(token string) error {
	// 注意：现在心跳也应该使用 Secret，但为了兼容旧代码，暂时保留
	// 或者改为 Heartbeat() 无参数，使用 c.secret
	// 这里假设心跳接口尚未完全迁移到 Secret
	req, err := http.NewRequest("POST", c.baseURL+"/nodes/heartbeat", nil)
	if err != nil {
		return err
	}

	if c.secret != "" {
		req.Header.Set("X-Node-Secret", c.secret)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("heartbeat failed, status: %d", resp.StatusCode)
	}

	return nil
}

// UpdateTunnelStatus 更新隧道状态
func (c *ConsoleClient) UpdateTunnelStatus(tunnelID uint, status string) error {
	if tunnelID == 0 {
		return nil
	}

	data := map[string]interface{}{
		"status": status,
	}
	jsonData, _ := json.Marshal(data)

	url := fmt.Sprintf("%s/tunnels/%d/status", c.baseURL, tunnelID)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.secret != "" {
		req.Header.Set("X-Node-Secret", c.secret)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("update tunnel status failed: %d", resp.StatusCode)
	}

	return nil
}
