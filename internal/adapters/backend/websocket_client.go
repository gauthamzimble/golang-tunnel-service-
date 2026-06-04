package backend

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/gauthambinu/pos-transport/internal/domain"
	"github.com/gauthambinu/pos-transport/internal/utils"
)

type WebSocketBackendClient struct {
	conn       *websocket.Conn
	writeMutex sync.Mutex

	pendingReqs map[string]chan []byte
	mapMutex    sync.Mutex

	PushChannel chan []byte // Pipeline for pushing live updates to the frontend
}

func NewWebSocketBackendClient(wsURL string) (*WebSocketBackendClient, error) {
	utils.Log.Info("Dialing WebSocket backend", zap.String("url", wsURL))
	
	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second

	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to dial websocket: %w", err)
	}

	client := &WebSocketBackendClient{
		conn:        conn,
		pendingReqs: make(map[string]chan []byte),
		PushChannel: make(chan []byte, 100), // Buffer of 100 pushed messages
	}

	go client.listenForResponses()

	return client, nil
}

func (c *WebSocketBackendClient) listenForResponses() {
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			utils.Log.Error("WebSocket read error", zap.Error(err))
			break
		}

		// Parse just enough of the header to route the message using request_id
		var meta struct {
			Header struct {
				RequestID string `json:"request_id"`
			} `json:"header"`
		}
		if err := json.Unmarshal(message, &meta); err != nil {
			utils.Log.Warn("Failed to parse websocket response header", zap.Error(err), zap.String("raw_msg", string(message)))
			continue
		}

		c.mapMutex.Lock()
		ch, exists := c.pendingReqs[meta.Header.RequestID]
		if exists {
			delete(c.pendingReqs, meta.Header.RequestID)
		}
		c.mapMutex.Unlock()

		if exists {
			ch <- message // Send the raw bytes downstream
		} else {
			select {
			case c.PushChannel <- message:
				utils.Log.Info("Pushed live backend update to Flutter pipeline", zap.String("request_id", meta.Header.RequestID))
			default:
				utils.Log.Warn("Flutter pipeline full! Dropped message", zap.String("request_id", meta.Header.RequestID))
			}
		}
	}
}

func (c *WebSocketBackendClient) GetPushChannel() chan []byte {
	return c.PushChannel
}

func (c *WebSocketBackendClient) ForwardTransaction(req domain.TransactionRequest) ([]byte, error) {
	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	respCh := make(chan []byte, 1)

	c.mapMutex.Lock()
	c.pendingReqs[req.Header.RequestID] = respCh
	c.mapMutex.Unlock()

	c.writeMutex.Lock()
	err = c.conn.WriteMessage(websocket.TextMessage, jsonBody)
	c.writeMutex.Unlock()

	if err != nil {
		c.mapMutex.Lock()
		delete(c.pendingReqs, req.Header.RequestID)
		c.mapMutex.Unlock()
		return nil, fmt.Errorf("failed to write to websocket: %w", err)
	}

	select {
	case respBytes := <-respCh:
		return respBytes, nil
	case <-time.After(15 * time.Second):
		c.mapMutex.Lock()
		delete(c.pendingReqs, req.Header.RequestID)
		c.mapMutex.Unlock()
		return nil, fmt.Errorf("timeout waiting for websocket response")
	}
}
