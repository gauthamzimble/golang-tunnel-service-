// mock backend server — simulates the real AWS backend.
//
// Run this on port 4000 BEFORE starting the pos-transport service.
// It listens for POST /api/v1/lifecycle and returns a mock success
// response so you can test the full flow with Postman.
//
// Usage:
//   go run cmd/mockbackend/main.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gauthambinu/pos-transport/internal/domain"
)

func main() {
	mux := http.NewServeMux()

	// Register the mock lifecycle endpoint
	mux.HandleFunc("/api/v1/lifecycle", handleLifecycle)

	port := ":4000"
	log.Printf("🎭 Mock Backend Server starting on %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("❌ Mock backend failed: %v", err)
	}
}

func handleLifecycle(w http.ResponseWriter, r *http.Request) {
	// Only allow POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the incoming request
	var req domain.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Bad request: %v", err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	log.Printf("[MockBackend] Received request_id=%s | org=%s | merch=%s | type=%s | amount=%.2f %s",
		req.Header.RequestID,
		req.Payload.OrgID,
		req.Payload.MerchID,
		req.Payload.RequestType,
		req.Payload.TotalAmt,
		req.Payload.Currency,
	)

	// Build a mock success response
	resp := domain.TransactionResponse{
		Header: domain.ResponseHeader{
			RequestID: req.Header.RequestID,
			Status:    "SUCCESS",
		},
		Payload: domain.ResponsePayload{
			Message:        fmt.Sprintf("Transaction %s processed successfully by backend", req.Payload.RequestType),
			LifecycleRefID: req.Payload.LifecycleRefID,
			ApprovedAmt:    req.Payload.TotalAmt,
		},
	}

	// Respond with JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("[MockBackend] Failed to write response: %v", err)
	}

	log.Printf("[MockBackend] ✅ Responded with SUCCESS for request_id=%s", req.Header.RequestID)
}
