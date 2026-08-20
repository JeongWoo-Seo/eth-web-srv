package ws

import (
	"context"
	"log/slog"
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/store"
)

const (
	writeWait      = 10 * time.Second
	pingPeriod     = 50 * time.Second
	pongWait       = 60 * time.Second
	maxMessageSize = 512
)

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	store      *store.Store
}

func NewHub(s *store.Store) *Hub {
	return &Hub{
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client, 64),
		unregister: make(chan *Client, 64),
		clients:    make(map[*Client]bool),
		store:      s,
	}
}

func (h *Hub) Run(ctx context.Context) {
	logger.Info(ctx, "Start websocket clients",
		slog.String("system", "websocket"))

	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			h.replay(client)

		case client := <-h.unregister:
			h.removeClient(client)

		case m := <-h.broadcast:
			h.store.Remember(m)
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

func (h *Hub) replay(client *Client) {
replayLoop:
	for _, message := range h.store.Replay() {
		select {
		case client.send <- message:
		default:
			h.removeClient(client)
			break replayLoop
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
