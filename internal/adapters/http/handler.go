package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"go.uber.org/zap"

	"github.com/gauthambinu/pos-transport/internal/domain"
	"github.com/gauthambinu/pos-transport/internal/service"
	"github.com/gauthambinu/pos-transport/internal/utils"
)

type TransactionHandler struct {
	txnService *service.TransactionService
}

func NewTransactionHandler(svc *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		txnService: svc,
	}
}

func (h *TransactionHandler) RegisterRoutes(app *fiber.App) {
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	api := app.Group("/api/v1")
	api.Post("/lifecycle", h.HandleLifecycle)

	app.Get("/ws/app", websocket.New(h.HandleWebSocket))
}

func (h *TransactionHandler) HandleLifecycle(c *fiber.Ctx) error {
	var req domain.TransactionRequest
	if err := c.BodyParser(&req); err != nil {
		utils.Log.Warn("Failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(domain.ErrorResponse{
			Error:   "INVALID_REQUEST",
			Message: "Could not parse the request body. Check your JSON format.",
		})
	}

	respBytes, err := h.txnService.ProcessTransaction(req)
	if err != nil {
		utils.Log.Error("Service error during REST request", zap.Error(err), zap.String("request_id", req.Header.RequestID))
		return c.Status(fiber.StatusInternalServerError).JSON(domain.ErrorResponse{
			Error:   "PROCESSING_FAILED",
			Message: err.Error(),
		})
	}

	// Send raw JSON bytes directly with the correct application/json Content-Type header
	c.Type("json")
	return c.Status(fiber.StatusOK).Send(respBytes)
}
