package main

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"log"
	"strings"

	"vhtunnel/console/config"
	"vhtunnel/console/database"
	_ "vhtunnel/console/docs" // Swagger 文档
	consoleRouter "vhtunnel/console/router"
	"vhtunnel/console/security"
	"vhtunnel/console/services"
)

// @title           VHTunnel Console API
// @version         1.0
// @description     VHTunnel 管理端 API - 用户管理、权限控制、配额管理、服务端节点管理
// @termsOfService  http://swagger.io/terms/

// @contact.name   VHTunnel Team
// @contact.url    http://www.vhtunnel.com/support

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	// 加载配置文件
	// 支持以下路径查找：
	//   1. 当前目录的 console.yaml
	//   2. 当前目录下的 config/console.yaml
	// 包含: 服务器配置、数据库配置、Redis配置、JWT配置、日志配置
	if err := config.Load("console.yaml"); err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	encryptKey := strings.TrimSpace(config.GlobalConfig.Security.FieldEncryptKey)
	if encryptKey == "" {
		sum := sha256.Sum256([]byte(config.GlobalConfig.JWT.Secret))
		encryptKey = base64.RawStdEncoding.EncodeToString(sum[:])
	}
	if err := security.InitFieldCrypto(encryptKey); err != nil {
		log.Fatalf("init field crypto failed: %v", err)
	}

	// 初始化 MySQL 数据库连接
	// 使用配置文件中的数据库信息建立连接
	// 配置连接池参数: 最大空闲连接数、最大打开连接数、连接最大生命周期
	if err := database.InitMySQL(&config.GlobalConfig.Database); err != nil {
		log.Fatalf("init mysql failed: %v", err)
	}
	log.Println("MySQL database connected successfully")

	// 初始化 Redis 连接
	// 用于存储会话信息、缓存等
	// 配置连接池参数
	if err := database.InitRedis(&config.GlobalConfig.Redis); err != nil {
		log.Fatalf("init redis failed: %v", err)
	}
	log.Println("Redis connected successfully")

	// 初始化路由器
	// 设置所有 API 路由和中间件
	router := consoleRouter.NewRouter()
	engine := router.Setup()

	services.NewOrderMonitor().Start()
	services.NewAccountDeletionMonitor().Start()

	// 获取服务器监听地址
	// 格式: host:port，例如: 0.0.0.0:8080
	addr := fmt.Sprintf("%s:%d", config.GlobalConfig.Server.Host, config.GlobalConfig.Server.Port)

	// 启动 HTTP 服务器
	// 开始监听并处理 HTTP 请求
	log.Printf("Starting VHTunnel Console server on %s", addr)
	log.Printf("Server mode: %s", config.GlobalConfig.Server.Mode)
	log.Println("API endpoints:")
	for _, route := range engine.Routes() {
		log.Printf("  %-6s %s", route.Method, route.Path)
	}

	// 启动服务器并阻塞
	// 如果启动失败，程序会退出并打印错误信息
	if err := engine.Run(addr); err != nil {
		log.Fatalf("start server failed: %v", err)
	}
}
