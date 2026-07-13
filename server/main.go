package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/ai-page-creator/server/internal/ai"
	"github.com/ai-page-creator/server/internal/config"
	"github.com/ai-page-creator/server/internal/database"
	"github.com/ai-page-creator/server/internal/handler"
	"github.com/ai-page-creator/server/internal/redisclient"
	"github.com/ai-page-creator/server/internal/router"
	"github.com/ai-page-creator/server/internal/service"
	"github.com/ai-page-creator/server/internal/session"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 数据库。
	db, err := database.Connect(cfg.Database.DSN())
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Redis + 会话存储。
	rdb, err := redisclient.New(cfg.Redis)
	if err != nil {
		log.Fatalf("failed to connect redis: %v", err)
	}
	store := session.NewStore(rdb, cfg.Redis.SessionTTL)

	// 生成/部署产物目录（相对工作目录），对齐 Java AppConstant。
	wd, _ := os.Getwd()
	outputDir := filepath.Join(wd, "tmp", "code_output")
	deployDir := filepath.Join(wd, "tmp", "code_deploy")
	_ = os.MkdirAll(outputDir, 0o755)
	_ = os.MkdirAll(deployDir, 0o755)

	// 服务层。
	userService := service.NewUserService(db)
	chatService := service.NewChatHistoryService(db)
	aiService := ai.NewStubService()
	aiRouter := ai.NewStubRouter()
	appService := service.NewAppService(
		db, userService, chatService, aiService, aiRouter,
		outputDir, deployDir, cfg.Deploy.Host,
	)

	// handler + 路由。
	h := router.Handlers{
		User:        handler.NewUserHandler(userService, store),
		App:         handler.NewAppHandler(appService),
		ChatHistory: handler.NewChatHistoryHandler(chatService),
		Health:      handler.NewHealthHandler(),
		Static:      handler.NewStaticHandler(deployDir),
	}
	r := router.Setup(store, rdb, h)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
