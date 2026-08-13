package ws

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestGasPredictionHistoryKeepsLatestTwenty(t *testing.T) {
	hub := NewHub()
	for block := range 25 {
		message, err := json.Marshal(websocketMessage{
			Type: "gas_prediction",
			Data: json.RawMessage(fmt.Sprintf(`{"block":%d}`, block)),
		})
		if err != nil {
			t.Fatalf("marshal gas prediction: %v", err)
		}
		hub.rememberGasPrediction(message)
	}

	client := &Client{send: make(chan []byte, 1)}
	hub.sendGasHistory(client)

	var history gasPredictionHistoryMessage
	if err := json.Unmarshal(<-client.send, &history); err != nil {
		t.Fatalf("unmarshal history: %v", err)
	}

	if len(history.Data) != maxGasHistoryCount {
		t.Fatalf("history length = %d, want %d", len(history.Data), maxGasHistoryCount)
	}

	var first, last map[string]int
	if err := json.Unmarshal(history.Data[0], &first); err != nil {
		t.Fatalf("unmarshal first prediction: %v", err)
	}
	if err := json.Unmarshal(history.Data[len(history.Data)-1], &last); err != nil {
		t.Fatalf("unmarshal last prediction: %v", err)
	}

	if first["block"] != 5 || last["block"] != 24 {
		t.Fatalf("history range = %d..%d, want 5..24", first["block"], last["block"])
	}
}

func TestGasPredictionHistoryIgnoresOtherMessages(t *testing.T) {
	hub := NewHub()
	hub.rememberGasPrediction([]byte(`{"type":"fee_statistics","data":{"buckets":[]}}`))

	client := &Client{send: make(chan []byte, 1)}
	hub.sendGasHistory(client)

	var history gasPredictionHistoryMessage
	if err := json.Unmarshal(<-client.send, &history); err != nil {
		t.Fatalf("unmarshal history: %v", err)
	}
	if len(history.Data) != 0 {
		t.Fatalf("history length = %d, want 0", len(history.Data))
	}
}

func TestLatestFeeStatisticsSentToNewClient(t *testing.T) {
	hub := NewHub()
	feeMessage := []byte(`{"type":"fee_statistics","data":{"buckets":[{"bucket":3}]}}`)
	hub.rememberLatestMessage(feeMessage)

	client := &Client{send: make(chan []byte, 1)}
	hub.sendLatestFeeStatistics(client)

	var received websocketMessage
	if err := json.Unmarshal(<-client.send, &received); err != nil {
		t.Fatalf("unmarshal latest fee statistics: %v", err)
	}
	if received.Type != "fee_statistics" {
		t.Fatalf("message type = %q, want fee_statistics", received.Type)
	}
	if string(received.Data) != `{"buckets":[{"bucket":3}]}` {
		t.Fatalf("message data = %s", received.Data)
	}
}

func TestLatestFeeStatisticsReplacesPreviousMessage(t *testing.T) {
	hub := NewHub()
	hub.rememberLatestMessage([]byte(`{"type":"fee_statistics","data":{"version":1}}`))
	hub.rememberLatestMessage([]byte(`{"type":"fee_statistics","data":{"version":2}}`))

	client := &Client{send: make(chan []byte, 1)}
	hub.sendLatestFeeStatistics(client)

	var received websocketMessage
	if err := json.Unmarshal(<-client.send, &received); err != nil {
		t.Fatalf("unmarshal latest fee statistics: %v", err)
	}
	var data map[string]int
	if err := json.Unmarshal(received.Data, &data); err != nil {
		t.Fatalf("unmarshal fee statistics data: %v", err)
	}
	if data["version"] != 2 {
		t.Fatalf("version = %d, want 2", data["version"])
	}
}
