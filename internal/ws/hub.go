package ws

import (
	"sync"
	"time"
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
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case clinet := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[clinet]; ok {
				delete(h.clients, clinet)
				close(clinet.send)
			}
			h.mu.Unlock()

		case m := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.send <- m:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) BroadcastMessage(data []byte) {
	h.broadcast <- data
}
