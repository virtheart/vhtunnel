package main

import (
	"log"
	"vhtunnel/client"
)

func main() {
	// 加载配置
	if err := client.LoadConfig("client.yaml"); err != nil {
		log.Fatalf("Load config error: %v", err)
	}

	// 创建服务实例
	svc := client.NewService(client.GlobalConfig)

	// 启动客户端
	log.Printf("Starting VHTunnel Client...")
	if err := svc.Run(); err != nil {
		log.Fatalf("Client run error: %v", err)
	}
}
