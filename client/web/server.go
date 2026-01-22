package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
	"vhtunnel/client"

	"github.com/gin-gonic/gin"
)

var (
	ConsoleURL string
	Token      string
	User       client.UserConfig
	mu         sync.RWMutex
)

func StartServer(port int, consoleURL string) error {
	ConsoleURL = consoleURL
	client.InitManager()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// 静态资源处理
	r.GET("/static/*filepath", func(c *gin.Context) {
		c.FileFromFS("static/"+c.Param("filepath"), http.FS(TemplatesFS))
	})

	r.GET("/login", func(c *gin.Context) {
		serveTemplate(c, "login.html", false)
	})
	r.GET("/dashboard", func(c *gin.Context) {
		// 简单检查是否有 Token
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "dashboard.html", true)
	})
	r.GET("/tunnels", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "tunnels.html", true)
	})
	r.GET("/tunnel/detail", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "tunnel_detail.html", true)
	})
	r.GET("/profile", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "profile.html", true)
	})
	r.GET("/account-deletion", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "account_deletion.html", true)
	})
	r.GET("/nodes", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "nodes.html", true)
	})
	r.GET("/node/detail", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "node_detail.html", true)
	})
	r.GET("/membership", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "membership.html", true)
	})
	r.GET("/realname", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "realname.html", true)
	})
	r.GET("/help", func(c *gin.Context) {
		mu.RLock()
		hasToken := Token != ""
		mu.RUnlock()
		if !hasToken {
			c.Redirect(http.StatusFound, "/login")
			return
		}
		serveTemplate(c, "help.html", true)
	})
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/dashboard")
	})

	// API 路由
	api := r.Group("/api")
	{
		api.POST("/login", handleLogin)
		api.POST("/logout", handleLogout)
		api.GET("/user/info", handleUserInfo)
		api.POST("/user/update", handleUserUpdate)
		api.POST("/user/password", handleUserPassword)
		api.GET("/user/account-deletion", handleAccountDeletionGet)
		api.POST("/user/account-deletion", handleAccountDeletionSubmit)
		api.POST("/user/account-deletion/revoke", handleAccountDeletionRevoke)
		api.GET("/membership/plans", handleMembershipPlans)
		api.GET("/membership/me", handleMembershipMe)
		api.POST("/order/create", handleCreateOrder)
		api.GET("/order/active", handleActiveOrder)
		api.GET("/order/my", handleMyOrders)
		api.GET("/order/status", handleOrderStatus)
		api.GET("/refund/quote", handleRefundQuote)
		api.POST("/refund/apply", handleRefundApply)
		api.GET("/refund/list", handleRefundList)
		api.GET("/tunnels", handleListTunnels)
		api.GET("/dashboard/traffic", handleDashboardTraffic)
		api.GET("/tunnel/:id/traffic/history", handleTunnelHistory)
		api.GET("/tunnel/:id/traffic/live", handleTunnelLive)
		api.POST("/tunnel/start", handleStartTunnel)
		api.POST("/tunnel/stop", handleStopTunnel)
		api.POST("/tunnel/delete", handleDeleteTunnel)
		api.GET("/nodes", handleListNodes)
		api.GET("/node/:id", handleNodeDetail)
		api.GET("/node/:id/traffic/history", handleNodeHistory)
		api.GET("/node/:id/metrics/history", handleNodeMetricsHistory)
		api.POST("/tunnel/create", handleCreateTunnel)
		api.GET("/realname/me", handleRealnameMe)
		api.POST("/realname/submit/personal", handleSubmitPersonal)
		api.POST("/realname/submit/company", handleSubmitCompany)
	}

	// 启动自动重连监视器
	StartWatcher()

	bindAddr := client.GlobalConfig.Web.BindAddr
	if bindAddr == "" {
		bindAddr = "127.0.0.1"
	}
	
	// 如果端口被占用，尝试自动+1
	// 这里简化处理，直接监听
	addr := fmt.Sprintf("%s:%d", bindAddr, port)
	log.Printf("Web server listening on http://%s", addr)
	
	// 在 debug.log 中记录
	if f, err := os.OpenFile("debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
		defer f.Close()
		f.WriteString(fmt.Sprintf("%s Web server trying to listen on %s\n", time.Now().Format(time.RFC3339), addr))
	}

	return r.Run(addr)
}

func handleActiveOrder(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/orders/active", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取订单失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleOrderStatus(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	orderNo := c.Query("order_no")
	if orderNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "order_no required"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/orders/"+orderNo, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取订单状态失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleMyOrders(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/orders/my", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取订单失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleRefundQuote(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	orderNo := c.Query("order_no")
	if orderNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "order_no required"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/refunds/quote?order_no="+url.QueryEscape(orderNo), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取可退款金额失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleRefundApply(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	req, _ := http.NewRequest("POST", ConsoleURL+"/api/v1/refunds/apply", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "申请退款失败"})
		return
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}

func handleRefundList(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/refunds/my", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取退款列表失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleMembershipPlans(c *gin.Context) {
	resp, err := http.Get(ConsoleURL + "/api/v1/membership/plans")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取套餐失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleMembershipMe(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/membership/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取会员失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleCreateOrder(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}
	req, _ := http.NewRequest("POST", ConsoleURL+"/api/v1/orders", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建订单失败"})
		return
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}

func handleDashboardTraffic(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/dashboard/traffic", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取流量统计失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleTunnelHistory(c *gin.Context) {
	id := c.Param("id")
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/tunnels/"+id+"/traffic/history", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取历史流量失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleTunnelLive(c *gin.Context) {
	id := c.Param("id")
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/tunnels/"+id+"/traffic/live", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取实时流量失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func serveTemplate(c *gin.Context, name string, useLayout bool) {
	content, err := TemplatesFS.ReadFile("templates/" + name)
	if err != nil {
		c.String(http.StatusInternalServerError, "Template not found")
		return
	}

	// SPA Partial Render or No Layout
	if c.GetHeader("X-SPA") == "true" || !useLayout {
		c.Data(http.StatusOK, "text/html; charset=utf-8", content)
		return
	}

	// Full Page Render (with Layout)
	layoutContent, err := TemplatesFS.ReadFile("templates/layout.html")
	if err != nil {
		// Fallback for pages that might still be standalone or if layout is missing
		c.Data(http.StatusOK, "text/html; charset=utf-8", content)
		return
	}

	t, err := template.New("layout").Parse(string(layoutContent))
	if err != nil {
		c.String(http.StatusInternalServerError, "Layout parse error: "+err.Error())
		return
	}

	var buf bytes.Buffer
	data := map[string]interface{}{
		"Content": template.HTML(content),
	}

	if err := t.Execute(&buf, data); err != nil {
		c.String(http.StatusInternalServerError, "Template execute error: "+err.Error())
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", buf.Bytes())
}

// handleLogin 登录 Console
func handleLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	// 请求 Console 登录
	loginData := map[string]string{
		"username": req.Username,
		"password": req.Password,
	}
	jsonData, _ := json.Marshal(loginData)

	resp, err := http.Post(ConsoleURL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "连接控制台失败: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "登录失败", "details": string(body)})
		return
	}

	var resObj struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			AccessToken string `json:"accessToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resObj); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "解析响应失败"})
		return
	}

	if resObj.Code != 200 && resObj.Code != 0 {
		c.JSON(http.StatusOK, resObj)
		return
	}

	mu.Lock()
	Token = resObj.Data.AccessToken
	User = client.UserConfig{Username: req.Username, Token: resObj.Data.AccessToken}
	mu.Unlock()

	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "登录成功"})
}

func handleLogout(c *gin.Context) {
	// 停止所有隧道
	client.GlobalManager.StopAllTunnels()

	mu.Lock()
	Token = ""
	User = client.UserConfig{}
	mu.Unlock()
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "退出成功"})
}

// handleUserInfo 获取当前用户信息
func handleUserInfo(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/user/info", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取用户信息失败"})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleUserUpdate(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	req, _ := http.NewRequest("PUT", ConsoleURL+"/api/v1/user/info", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "更新用户信息失败"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}

func handleUserPassword(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	body, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "序列化请求失败"})
		return
	}

	reqHttp, _ := http.NewRequest("PUT", ConsoleURL+"/api/v1/user/password", bytes.NewBuffer(body))
	reqHttp.Header.Set("Authorization", "Bearer "+token)
	reqHttp.Header.Set("Content-Type", "application/json")

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(reqHttp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "修改密码失败"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}

func handleAccountDeletionGet(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/user/account-deletion", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取注销申请失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleAccountDeletionSubmit(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	req, _ := http.NewRequest("POST", ConsoleURL+"/api/v1/user/account-deletion", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "提交注销申请失败"})
		return
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}

func handleAccountDeletionRevoke(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	req, _ := http.NewRequest("POST", ConsoleURL+"/api/v1/user/account-deletion/revoke", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "撤回注销申请失败"})
		return
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}

// handleListTunnels 获取隧道列表
func handleListTunnels(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	tunnels, err := fetchTunnelsList(token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取列表失败: " + err.Error()})
		return
	}

	// 合并本地运行状态
	var result []map[string]interface{}
	for _, t := range tunnels {
		running := client.GlobalManager.IsRunning(t.ID)

		item := map[string]interface{}{
			"id":          t.ID,
			"name":        t.Name,
			"type":        t.Type,
			"local_ip":    t.LocalIP,
			"local_port":  t.LocalPort,
			"remote_port": t.RemotePort,
			"domain":      t.Domain,
			"status":      t.Status,
			"is_online":   t.IsOnline,
			"created_at":  t.CreatedAt,
			"updated_at":  t.UpdatedAt,
			"server_node": map[string]interface{}{
				"name":     t.Node.Name,
				"address":  t.Node.IP,
				"status":   t.Node.Status,
				"region":   t.Node.Region,
				"provider": t.Node.Provider,
			},
			"running": running,
		}
		result = append(result, item)
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": result})
}

// handleStartTunnel 启动隧道
func handleStartTunnel(c *gin.Context) {
	var req struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	mu.RLock()
	token := Token
	userCfg := User
	mu.RUnlock()
	userCfg.Token = token

	// 1. 获取隧道详情 (用于获取名称以停止服务，并验证归属)
	// fetchTunnelDetail 内部会调用 fetchTunnelsList，如果隧道不存在会报错
	tunnel, err := fetchTunnelDetail(req.ID, token)
	if err != nil {
		// 如果隧道不存在（例如已被后台删除），则通知前端刷新
		if err.Error() == "tunnel not found" {
			// 如果本地还在运行，尝试强制停止
			if client.GlobalManager.IsRunning(req.ID) {
				// 我们不知道 Name，但可以尝试只清理 ID 映射
				// 更好的方式是 Manager 提供 ForceStop(id)
				// 这里暂时无法完美清理本地服务，建议返回特定错误码让前端刷新
			}
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "隧道不存在，请刷新页面"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取隧道详情失败: " + err.Error()})
		return
	}

	info := client.TunnelInfo{
		ID:          tunnel.ID,
		Name:        tunnel.Name,
		Type:        tunnel.Type,
		LocalIP:     tunnel.LocalIP,
		LocalPort:   tunnel.LocalPort,
		RemotePort:  tunnel.RemotePort,
		Domain:      tunnel.Domain,
		NodeID:      tunnel.NodeID,
		NodeAddress: tunnel.Node.IP,
		NodePort:    tunnel.Node.BindPort,
	}

	updateData := map[string]string{"status": "active"}
	jsonData, _ := json.Marshal(updateData)
	updateReq, _ := http.NewRequest("PUT", fmt.Sprintf("%s/api/v1/tunnels/%d", ConsoleURL, req.ID), bytes.NewBuffer(jsonData))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateReq.Header.Set("Content-Type", "application/json")
	clientHttp := &http.Client{}
	updateResp, err := clientHttp.Do(updateReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "更新隧道状态失败: " + err.Error()})
		return
	}
	_ = updateResp.Body.Close()
	if updateResp.StatusCode != http.StatusOK {
		c.JSON(http.StatusOK, gin.H{"code": updateResp.StatusCode, "msg": "更新隧道状态失败"})
		return
	}

	if err := client.GlobalManager.StartTunnel(info, userCfg); err != nil {
		updateData := map[string]string{"status": "disabled"}
		jsonData, _ := json.Marshal(updateData)
		updateReq, _ := http.NewRequest("PUT", fmt.Sprintf("%s/api/v1/tunnels/%d", ConsoleURL, req.ID), bytes.NewBuffer(jsonData))
		updateReq.Header.Set("Authorization", "Bearer "+token)
		updateReq.Header.Set("Content-Type", "application/json")
		clientHttp := &http.Client{}
		_, _ = clientHttp.Do(updateReq)

		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "启动失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "启动成功"})
}

func handleStopTunnel(c *gin.Context) {
	var req struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	mu.RLock()
	token := Token
	mu.RUnlock()

	tunnel, err := fetchTunnelDetail(req.ID, token)
	if err != nil {
		if err.Error() == "tunnel not found" {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "隧道不存在，请刷新页面"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}

	if err := client.GlobalManager.StopTunnel(req.ID, tunnel.Name); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "停止失败: " + err.Error()})
		return
	}

	updateData := map[string]string{"status": "disabled"}
	jsonData, _ := json.Marshal(updateData)
	updateReq, _ := http.NewRequest("PUT", fmt.Sprintf("%s/api/v1/tunnels/%d", ConsoleURL, req.ID), bytes.NewBuffer(jsonData))
	updateReq.Header.Set("Authorization", "Bearer "+token)
	updateReq.Header.Set("Content-Type", "application/json")
	clientHttp := &http.Client{}
	updateResp, err := clientHttp.Do(updateReq)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "停止成功，但更新状态失败: " + err.Error()})
		return
	}
	_ = updateResp.Body.Close()
	if updateResp.StatusCode != http.StatusOK {
		c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "停止成功，但更新状态失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "停止成功"})
}

// handleDeleteTunnel 删除隧道
func handleDeleteTunnel(c *gin.Context) {
	var req struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	mu.RLock()
	token := Token
	mu.RUnlock()

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	// 1. 获取隧道详情 (用于获取名称以停止服务，并验证归属)
	tunnel, err := fetchTunnelDetail(req.ID, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取隧道详情失败: " + err.Error()})
		return
	}

	// 2. 如果本地正在运行，先停止
	if client.GlobalManager.IsRunning(req.ID) {
		if err := client.GlobalManager.StopTunnel(req.ID, tunnel.Name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "停止本地隧道失败: " + err.Error()})
			return
		}
	}

	// 3. 调用 Console API 删除
	delReq, _ := http.NewRequest("DELETE", fmt.Sprintf("%s/api/v1/tunnels/%d", ConsoleURL, req.ID), nil)
	delReq.Header.Set("Authorization", "Bearer "+token)

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(delReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "连接服务器失败"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		var errResp struct {
			Code    int    `json:"code"`
			Message string `json:"message"` // 兼容 console response.Error
			Msg     string `json:"msg"`     // 兼容 gin H
		}
		// 尝试解析错误信息
		if json.Unmarshal(body, &errResp) == nil {
			msg := errResp.Message
			if msg == "" {
				msg = errResp.Msg
			}
			c.JSON(http.StatusOK, gin.H{"code": resp.StatusCode, "msg": "删除失败: " + msg})
		} else {
			c.JSON(http.StatusOK, gin.H{"code": resp.StatusCode, "msg": "删除失败", "details": string(body)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "删除成功"})
}

// handleListNodes 获取可用节点列表
func handleListNodes(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/nodes/available", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取节点列表失败"})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

// handleNodeDetail 获取单个节点详情 (从可用列表中筛选)
func handleNodeDetail(c *gin.Context) {
	idStr := c.Param("id")
	mu.RLock()
	token := Token
	mu.RUnlock()

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	// 复用获取列表接口
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/nodes/available", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取节点信息失败"})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		c.Data(resp.StatusCode, "application/json", body)
		return
	}

	// 解析并查找
	var resObj struct {
		Code int                      `json:"code"`
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &resObj); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "解析响应失败"})
		return
	}

	var targetNode map[string]interface{}
	for _, n := range resObj.Data {
		// ID可能是数字，转字符串比较
		nID := fmt.Sprintf("%v", n["id"])
		if nID == idStr {
			targetNode = n
			break
		}
	}

	if targetNode == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "节点不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": targetNode})
}

// handleNodeHistory 获取节点历史流量
func handleNodeHistory(c *gin.Context) {
	id := c.Param("id")
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/nodes/"+id+"/traffic/history", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取节点流量失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

// handleNodeMetricsHistory 获取节点指标历史
func handleNodeMetricsHistory(c *gin.Context) {
	id := c.Param("id")
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/nodes/"+id+"/metrics/history", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取节点指标失败"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

// handleCreateTunnel 创建隧道
func handleCreateTunnel(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	// 读取原始请求体并转发
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	req, _ := http.NewRequest("POST", ConsoleURL+"/api/v1/tunnels", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "创建隧道失败"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}

type ApiTunnel struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	LocalIP    string `json:"local_ip"`
	LocalPort  int    `json:"local_port"`
	RemotePort int    `json:"remote_port"`
	Domain     string `json:"domain"`
	Status     string `json:"status"`
	IsOnline   bool   `json:"is_online"` // 新增 is_online 字段
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	NodeID     uint   `json:"node_id"`
	Node       struct {
		Name     string `json:"name"`
		IP       string `json:"ip"`
		BindPort int    `json:"bind_port"`
		Status   string `json:"status"`
		Region   string `json:"region"`
		Provider string `json:"provider"`
	} `json:"server_node"`
}

func fetchTunnelsList(token string) ([]ApiTunnel, error) {
	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/tunnels/my", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var resObj struct {
		Code int         `json:"code"`
		Data []ApiTunnel `json:"data"`
	}
	if err := json.Unmarshal(body, &resObj); err != nil {
		return nil, err
	}
	return resObj.Data, nil
}

func fetchTunnelDetail(id uint, token string) (*ApiTunnel, error) {
	tunnels, err := fetchTunnelsList(token)
	if err != nil {
		return nil, err
	}

	for _, t := range tunnels {
		if t.ID == id {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("tunnel not found")
}

func handleRealnameMe(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	req, _ := http.NewRequest("GET", ConsoleURL+"/api/v1/realname", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取实名信息失败"})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func handleSubmitPersonal(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	req, _ := http.NewRequest("POST", ConsoleURL+"/api/v1/realname/personal", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "提交实名认证失败"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}

func handleSubmitCompany(c *gin.Context) {
	mu.RLock()
	token := Token
	mu.RUnlock()
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	req, _ := http.NewRequest("POST", ConsoleURL+"/api/v1/realname/company", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	clientHttp := &http.Client{}
	resp, err := clientHttp.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "提交实名认证失败"})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", respBody)
}
