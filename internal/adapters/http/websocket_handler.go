package http

import (
	"sync"

	"github.com/gofiber/websocket/v2"
	"go.uber.org/zap"

	"github.com/gauthambinu/pos-transport/internal/domain"
	"github.com/gauthambinu/pos-transport/internal/utils"
)

// HandleWebSocket creates a persistent websocket connection for the Flutter App.
func (h *TransactionHandler) HandleWebSocket(c *websocket.Conn) {
	utils.Log.Info("Flutter App connected via Inbound WebSocket", zap.String("client_ip", c.RemoteAddr().String()))

	var writeMutex sync.Mutex

	// --- Background Pipeline Listener ---
	pushChan := h.txnService.GetPushChannel()
	if pushChan != nil {
		go func() {
			for rawMsg := range pushChan {
				utils.Log.Info("Forwarding live backend update to Flutter")

				writeMutex.Lock()
				err := c.WriteMessage(websocket.TextMessage, rawMsg)
				writeMutex.Unlock()

				if err != nil {
					utils.Log.Warn("Failed to push live update to Flutter", zap.Error(err))
					return
				}
			}
		}()
	}

	defer func() {
		utils.Log.Info("Flutter App disconnected", zap.String("client_ip", c.RemoteAddr().String()))
		c.Close()
	}()

	for {
		var req domain.TransactionRequest
		if err := c.ReadJSON(&req); err != nil {
			utils.Log.Warn("WebSocket read error (app probably disconnected)", zap.Error(err))
			break
		}

		respBytes, err := h.txnService.ProcessTransaction(req)

		if err != nil {
			utils.Log.Error("Service error during WebSocket request", zap.Error(err))

			errResp := domain.ErrorResponse{
				Error:   "PROCESSING_FAILED",
				Message: err.Error(),
			}

			writeMutex.Lock()
			writeErr := c.WriteJSON(errResp)
			writeMutex.Unlock()

			if writeErr != nil {
				utils.Log.Error("Failed to write error response to Flutter", zap.Error(writeErr))
				break
			}
			continue
		}

		writeMutex.Lock()
		writeErr := c.WriteMessage(websocket.TextMessage, respBytes) // Sends exact raw JSON bytes
		writeMutex.Unlock()

		if writeErr != nil {
			utils.Log.Error("Failed to write success response to Flutter", zap.Error(writeErr))
			break
		}
	}
}
