package ws

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/store"
)

func receive(t *testing.T, client *Client) []byte {
	t.Helper()
	select {
	case msg := <-client.send:
		return msg
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for websocket message")
		return nil
	}
}

func messageType(t *testing.T, raw []byte) string {
	t.Helper()
	var msg store.Message
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatalf("unmarshal message: %v", err)
	}
	return msg.Type
}

func TestHubReplaysAndForwards(t *testing.T) {
	st := store.New()
	hub := NewHub(st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	client := &Client{hub: hub, send: make(chan []byte, 16)}
	hub.register <- client

	// replay order: gas_prediction_history, gap_history (both empty here)
	if got := messageType(t, receive(t, client)); got != store.TypeGasPredictionHistory {
		t.Fatalf("first replay message = %q, want %q", got, store.TypeGasPredictionHistory)
	}
	if got := messageType(t, receive(t, client)); got != store.TypeGapHistory {
		t.Fatalf("second replay message = %q, want %q", got, store.TypeGapHistory)
	}

	gapMessage, err := store.BuildMessage(store.TypeConnectionGap, []byte(`{"fromBlock":"100","toBlock":"130"}`))
	if err != nil {
		t.Fatalf("build gap message: %v", err)
	}
	hub.BroadcastMessage(gapMessage)

	if got := messageType(t, receive(t, client)); got != store.TypeConnectionGap {
		t.Fatalf("broadcast message = %q, want %q", got, store.TypeConnectionGap)
	}

	cancel()
}

func TestHubUnregistersClient(t *testing.T) {
	st := store.New()
	hub := NewHub(st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)

	client := &Client{hub: hub, send: make(chan []byte, 16)}
	hub.register <- client

	// drain replay
	receive(t, client)
	receive(t, client)

	hub.unregister <- client

	// send channel must be closed by removeClient
	select {
	case _, ok := <-client.send:
		if ok {
			t.Fatal("expected client.send to be closed after unregister")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for client.send to close")
	}

	cancel()
}
