package service

import (
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	"github.com/gauthambinu/pos-transport/internal/domain"
	"github.com/gauthambinu/pos-transport/internal/ports"
	"github.com/gauthambinu/pos-transport/internal/utils"
)

type TransactionService struct {
	backendClient ports.BackendClient
}

func NewTransactionService(backendClient ports.BackendClient) *TransactionService {
	return &TransactionService{
		backendClient: backendClient,
	}
}

func (s *TransactionService) GetPushChannel() chan []byte {
	return s.backendClient.GetPushChannel()
}

func (s *TransactionService) ProcessTransaction(req domain.TransactionRequest) ([]byte, error) {
	utils.Log.Info("Processing transaction",
		zap.String("request_id", req.Header.RequestID),
		zap.String("org", req.Payload.OrgID),
		zap.String("merch", req.Payload.MerchID),
		zap.String("type", req.Payload.RequestType),
		zap.Float64("amount", req.Payload.TotalAmt),
		zap.String("currency", req.Payload.Currency),
	)

	if err := s.validateRequest(req); err != nil {
		utils.Log.Warn("Request validation failed", zap.Error(err), zap.String("request_id", req.Header.RequestID))
		return nil, err
	}

	resp, err := s.backendClient.ForwardTransaction(req)
	if err != nil {
		utils.Log.Error("Backend call failed", zap.Error(err), zap.String("request_id", req.Header.RequestID))
		return nil, fmt.Errorf("backend processing failed: %w", err)
	}

	// Parse just the status header for structured logging
	var statusMeta struct {
		Header struct {
			Status any `json:"status"`
		} `json:"header"`
	}
	_ = json.Unmarshal(resp, &statusMeta)

	utils.Log.Info("Completed transaction",
		zap.String("request_id", req.Header.RequestID),
		zap.Any("status", statusMeta.Header.Status),
	)
	return resp, nil
}

func (s *TransactionService) validateRequest(req domain.TransactionRequest) error {
	if req.Header.RequestID == "" {
		return fmt.Errorf("validation failed: request_id is required")
	}
	if req.Payload.TotalAmt <= 0 {
		return fmt.Errorf("validation failed: amount must be greater than zero")
	}
	if req.Payload.Currency == "" {
		return fmt.Errorf("validation failed: currency is required")
	}
	return nil
}
