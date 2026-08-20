package store

import (
	"encoding/json"
	"fmt"
	"testing"
)

func mustMessage(messageType, data string) []byte {
	message, err := BuildMessage(messageType, []byte(data))
	if err != nil {
		panic(err)
	}
	return message
}

func replayByType(replay [][]byte) map[string][]byte {
	out := make(map[string][]byte)
	for _, message := range replay {
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}
		out[msg.Type] = message
	}
	return out
}

func unmarshalHistory(t *testing.T, raw []byte) historyMessage {
	t.Helper()
	var history historyMessage
	if err := json.Unmarshal(raw, &history); err != nil {
		t.Fatalf("unmarshal history message: %v", err)
	}
	return history
}

func TestGasHistoryKeepsLatestTwenty(t *testing.T) {
	s := New()
	for block := range 25 {
		s.Remember(mustMessage(TypeGasPrediction, fmt.Sprintf(`{"block":%d}`, block)))
	}

	history := unmarshalHistory(t, replayByType(s.Replay())[TypeGasPredictionHistory])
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

func TestGasHistoryIgnoresOtherMessages(t *testing.T) {
	s := New()
	s.Remember(mustMessage(TypeFeeStatistics, `{"buckets":[]}`))
	s.Remember(mustMessage(TypeConnectionGap, `{"fromBlock":"10"}`))

	history := unmarshalHistory(t, replayByType(s.Replay())[TypeGasPredictionHistory])
	if len(history.Data) != 0 {
		t.Fatalf("history length = %d, want 0", len(history.Data))
	}
}

func TestGapHistoryKeepsLatestGaps(t *testing.T) {
	s := New()
	for block := range 25 {
		s.Remember(mustMessage(TypeConnectionGap, fmt.Sprintf(`{"fromBlock":"%d"}`, block)))
	}

	history := unmarshalHistory(t, replayByType(s.Replay())[TypeGapHistory])
	if len(history.Data) != maxGapHistoryCount {
		t.Fatalf("gap history length = %d, want %d", len(history.Data), maxGapHistoryCount)
	}
}

func TestLatestFeeStatisticsSentToNewClient(t *testing.T) {
	s := New()
	s.Remember(mustMessage(TypeFeeStatistics, `{"buckets":[{"bucket":3}]}`))

	fee := replayByType(s.Replay())[TypeFeeStatistics]
	var received Message
	if err := json.Unmarshal(fee, &received); err != nil {
		t.Fatalf("unmarshal latest fee statistics: %v", err)
	}
	if received.Type != TypeFeeStatistics {
		t.Fatalf("message type = %q, want %s", received.Type, TypeFeeStatistics)
	}
	if string(received.Data) != `{"buckets":[{"bucket":3}]}` {
		t.Fatalf("message data = %s", received.Data)
	}
}

func TestLatestFeeStatisticsReplacesPrevious(t *testing.T) {
	s := New()
	s.Remember(mustMessage(TypeFeeStatistics, `{"version":1}`))
	s.Remember(mustMessage(TypeFeeStatistics, `{"version":2}`))

	fee := replayByType(s.Replay())[TypeFeeStatistics]
	var received Message
	if err := json.Unmarshal(fee, &received); err != nil {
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
