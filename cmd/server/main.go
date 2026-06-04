package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"

	"github.com/gauthambinu/pos-transport/internal/adapters/backend"
	handler "github.com/gauthambinu/pos-transport/internal/adapters/http"
	"github.com/gauthambinu/pos-transport/internal/config"
	"github.com/gauthambinu/pos-transport/internal/service"
	"github.com/gauthambinu/pos-transport/internal/utils"
)

func main() {
	// 0. Initialize Logger
	utils.InitLogger()
	defer utils.Sync()

	// 1. Load Configuration
	cfg := config.LoadConfig()
	utils.Log.Info("Configuration loaded",
		zap.String("server_port", cfg.ServerPort),
		zap.String("backend_url", cfg.BackendWSURL),
		zap.String("pinpad_port", cfg.PinPadPort),
	)

	// 2. Outbound Adapter — Backend WebSocket Client
	backendClient, err := backend.NewWebSocketBackendClient(cfg.BackendWSURL)
	if err != nil {
		utils.Log.Fatal("Failed to connect to WebSocket backend", zap.Error(err))
	}

	// 3. Service Layer — Transaction Orchestrator
	txnService := service.NewTransactionService(backendClient)

	// 4. Inbound Adapter — Fiber HTTP Server + Handler
	app := fiber.New(fiber.Config{
		AppName:               "POS Transport Service v0.1.0",
		DisableStartupMessage: true, // we use zap instead
	})

	app.Use(logger.New())
	app.Use(recover.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "UP",
			"service": "pos-transport",
			"version": "0.1.0",
		})
	})

	txnHandler := handler.NewTransactionHandler(txnService)
	txnHandler.RegisterRoutes(app)

	// 5. Start
	utils.Log.Info("POS Transport Service starting", zap.String("port", cfg.ServerPort))
	if err := app.Listen(cfg.ServerPort); err != nil {
		utils.Log.Fatal("Server failed to start", zap.Error(err))
	}
}
