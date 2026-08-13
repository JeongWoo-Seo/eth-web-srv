package ws

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
)

const (
	writeWait          = 10 * time.Second
	pingPeriod         = 50 * time.Second
	pongWait           = 60 * time.Second
	maxMessageSize     = 512
	maxGasHistoryCount = 20
)

type Hub struct {
	clients             map[*Client]bool
	broadcast           chan []byte
	register            chan *Client
	unregister          chan *Client
	gasHistory          []json.RawMessage
	latestFeeStatistics json.RawMessage
}

type websocketMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type gasPredictionHistoryMessage struct {
	Type string            `json:"type"`
	Data []json.RawMessage `json:"data"`
}

func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client, 64),
		unregister: make(chan *Client, 64),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) Run(ctx context.Context) {
	logger.Info(ctx, "Start websocket clients",
		slog.String("system", "websocket"))

	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			h.sendGasHistory(client)
			h.sendLatestFeeStatistics(client)

		case m := <-h.broadcast:
			h.rememberLatestMessage(m)
			h.rememberGasPrediction(m)
			for client := range h.clients {
				select {
				case client.send <- m:
				default:
					// 전송 버퍼가 가득 찬 느린 client 제거
					h.removeClient(client)
				}
			}

		case <-ctx.Done():
			h.closeAllClient(ctx)
			return
		}
	}
}

func (h *Hub) BroadcastMessage(data []byte) {
	msg := make([]byte, len(data))
	copy(msg, data)

	select {
	case h.broadcast <- msg:

	default:
		logger.Warn(
			context.Background(),
			"websocket broadcast buffer full",
			slog.String("system", "websocket"),
		)
	}
}

func (h *Hub) rememberGasPrediction(data []byte) {
	var message websocketMessage
	if err := json.Unmarshal(data, &message); err != nil || message.Type != "gas_prediction" {
		return
	}

	payload := make(json.RawMessage, len(message.Data))
	copy(payload, message.Data)
	h.gasHistory = append(h.gasHistory, payload)
	if len(h.gasHistory) > maxGasHistoryCount {
		h.gasHistory = h.gasHistory[len(h.gasHistory)-maxGasHistoryCount:]
	}
}

func (h *Hub) rememberLatestMessage(data []byte) {
	var message websocketMessage
	if err := json.Unmarshal(data, &message); err != nil {
		return
	}

	switch message.Type {
	case "fee_statistics":
		h.latestFeeStatistics = cloneJSON(message.Data)
	}
}

func cloneJSON(data json.RawMessage) json.RawMessage {
	cloned := make(json.RawMessage, len(data))
	copy(cloned, data)
	return cloned
}

func (h *Hub) sendLatestFeeStatistics(client *Client) {
	if len(h.latestFeeStatistics) == 0 {
		return
	}

	message, err := json.Marshal(websocketMessage{
		Type: "fee_statistics",
		Data: cloneJSON(h.latestFeeStatistics),
	})
	if err != nil {
		logger.Error(
			context.Background(),
			"failed to marshal latest fee statistics",
			err,
			slog.String("system", "websocket"),
		)
		return
	}

	select {
	case client.send <- message:
	default:
		h.removeClient(client)
	}
}

func (h *Hub) sendGasHistory(client *Client) {
	history := make([]json.RawMessage, len(h.gasHistory))
	for i, payload := range h.gasHistory {
		history[i] = make(json.RawMessage, len(payload))
		copy(history[i], payload)
	}

	message, err := json.Marshal(gasPredictionHistoryMessage{
		Type: "gas_prediction_history",
		Data: history,
	})
	if err != nil {
		logger.Error(
			context.Background(),
			"failed to marshal gas prediction history",
			err,
			slog.String("system", "websocket"),
		)
		return
	}

	select {
	case client.send <- message:
	default:
		h.removeClient(client)
	}
}

func (h *Hub) closeAllClient(ctx context.Context) {
	for client := range h.clients {
		h.removeClient(client)
	}

	logger.Info(ctx, "close websocket clients",
		slog.String("system", "websocket"))
}

func (h *Hub) removeClient(client *Client) {
	//map에 nil key 인 경우 exists := h.clients[client] 허용될 수 있음
	if client == nil {
		return
	}

	if _, exists := h.clients[client]; !exists {
		return
	}

	delete(h.clients, client)

	client.Close()
}
