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
	secret  string // 节点专属密钥
	client  *http.Client
}

type HeartbeatMetrics struct {
	CPUPct    float64 `json:"cpu_pct"`
	MemPct    float64 `json:"mem_pct"`
	ConnCount int     `json:"conn_count"`
}

type PlanQuota struct {
	Name                 string
	MaxTotalConcurrency  int
	MaxTunnelConcurrency int
}

type TrafficData struct {
	TunnelID uint  `json:"tunnel_id"`
	BytesIn  int64 `json:"bytes_in"`
	BytesOut int64 `json:"bytes_out"`
}

func NewConsoleClient(baseURL, secret string) *ConsoleClient {
	return &ConsoleClient{
		baseURL: baseURL + "/api/v1", // 假设 API 前缀
		secret:  secret,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// AuthenticateUser 验证用户 (JWT Token)
func (c *ConsoleClient) AuthenticateUser(token string) (bool, string, uint, PlanQuota, error) {
	data := map[string]string{
		"token": token,
	}
	jsonData, _ := json.Marshal(data)

	req, err := http.NewRequest("POST", c.baseURL+"/auth/verify", bytes.NewBuffer(jsonData))
	if err != nil {
		return false, "", 0, PlanQuota{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.secret != "" {
		req.Header.Set("X-Node-Secret", c.secret)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false, "", 0, PlanQuota{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var res struct {
			Code int `json:"code"`
			Data struct {
				Valid    bool   `json:"valid"`
				Username string `json:"username"`
				UserID   uint   `json:"user_id"`
				Plan     struct {
					Name                 string `json:"name"`
					MaxTotalConcurrency  int    `json:"max_total_concurrency"`
					MaxTunnelConcurrency int    `json:"max_tunnel_concurrency"`
				} `json:"plan"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
			return false, "", 0, PlanQuota{}, err
		}
		if res.Code == 0 || res.Code == 200 {
			return res.Data.Valid, res.Data.Username, res.Data.UserID, PlanQuota{
				Name:                 res.Data.Plan.Name,
				MaxTotalConcurrency:  res.Data.Plan.MaxTotalConcurrency,
				MaxTunnelConcurrency: res.Data.Plan.MaxTunnelConcurrency,
			}, nil
		}
	}
	return false, "", 0, PlanQuota{}, nil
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

// ReportConcurrency 上报并发数据
func (c *ConsoleClient) ReportConcurrency(counts map[uint]int64) error {
	if len(counts) == 0 {
		return nil
	}

	jsonData, _ := json.Marshal(counts)
	req, err := http.NewRequest("POST", c.baseURL+"/server/concurrency", bytes.NewBuffer(jsonData))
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
		return fmt.Errorf("report concurrency failed: %d", resp.StatusCode)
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
func (c *ConsoleClient) Heartbeat(metrics HeartbeatMetrics) error {
	jsonData, _ := json.Marshal(metrics)
	req, err := http.NewRequest("POST", c.baseURL+"/nodes/heartbeat", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	if c.secret != "" {
		req.Header.Set("X-Node-Secret", c.secret)
	}
	req.Header.Set("Content-Type", "application/json")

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

// ReportTraffic 上报流量数据
func (c *ConsoleClient) ReportTraffic(data []TrafficData) error {
	if len(data) == 0 {
		return nil
	}

	jsonData, _ := json.Marshal(data)
	req, err := http.NewRequest("POST", c.baseURL+"/server/traffic", bytes.NewBuffer(jsonData))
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
		return fmt.Errorf("report traffic failed: %d", resp.StatusCode)
	}

	return nil
}
