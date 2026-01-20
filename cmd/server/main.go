package main

import (
	"log"
	"vhtunnel/server"
)

func main() {
	// 加载配置
	if err := server.LoadConfig("server.yaml"); err != nil {
		log.Fatalf("Load config error: %v", err)
	}

	// 创建服务实例
	svr, err := server.NewServer(server.GlobalConfig)
	if err != nil {
		log.Fatalf("New server error: %v", err)
	}

	// 启动服务
	log.Printf("Starting VHTunnel Server...")
	if err := svr.Run(); err != nil {
		log.Fatalf("Server run error: %v", err)
	}
}
