package main

import (
	"fmt"
	"log"

	"backend/config"
	"backend/dao"
	"backend/models"
	"backend/routes"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 初始化数据库连接
	err = dao.InitDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Database connection established successfully")

	// 数据库迁移
	err = models.AutoMigrate(dao.DB)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migration completed successfully")

	// 填充初始数据
	err = models.SeedData(dao.DB)
	if err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}
	log.Println("Data seeding completed successfully")

	// 设置路由
	router := routes.SetupRouter(cfg)

	// 启动服务器
	serverAddr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Server is running on port %s", cfg.Server.Port)
	err = router.Run(serverAddr)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
