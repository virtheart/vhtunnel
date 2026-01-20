package main

import (
	"flag"
	"log"
	"vhtunnel/client"
	"vhtunnel/client/web"
)

func main() {
	// 加载配置
	if err := client.LoadConfig("client.yaml"); err != nil {
		log.Printf("Warning: Failed to load config: %v", err)
	}

	// 优先使用配置文件中的值作为默认值
	defaultPort := 54321
	if client.GlobalConfig.Web.Port > 0 {
		defaultPort = client.GlobalConfig.Web.Port
	}

	defaultConsole := "http://127.0.0.1:8080"
	if client.GlobalConfig.Console.Addr != "" {
		defaultConsole = client.GlobalConfig.Console.Addr
	}

	// 命令行参数覆盖配置文件
	port := flag.Int("port", defaultPort, "Web UI port")
	console := flag.String("console", defaultConsole, "Console URL")
	flag.Parse()

	log.Printf("Starting VHTunnel Client Web UI on port %d...", *port)
	log.Printf("Console URL: %s", *console)

	if err := web.StartServer(*port, *console); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
