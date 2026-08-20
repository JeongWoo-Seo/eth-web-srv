// Package store keeps the in-memory state of gas-monitoring data received
// over gRPC so it can be replayed to newly connected websocket clients.
//
// It lives outside internal/network on purpose: it owns data, not transport.
package store

import (
	"encoding/json"
	"sync"
)

const (
	// maxGasHistoryCount is how many recent gas predictions are kept for replay.
	maxGasHistoryCount = 20
	// maxGapHistoryCount is how many recent connection gaps are kept for replay.
	maxGapHistoryCount = 20
)

// Websocket message types exchanged with the frontend.
const (
	TypeGasPrediction        = "gas_prediction"
	TypeFeeStatistics        = "fee_statistics"
	TypeConnectionGap        = "connection_gap"
	TypeGasPredictionHistory = "gas_prediction_history"
	TypeGapHistory           = "gap_history"
)

// Message is the envelope for every websocket message.
type Message struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type historyMessage struct {
	Type string            `json:"type"`
	Data []json.RawMessage `json:"data"`
}

// Store holds the latest gas-monitoring data received over gRPC.
type Store struct {
	mu                  sync.RWMutex
	gasHistory          []json.RawMessage
	gapHistory          []json.RawMessage
	latestFeeStatistics json.RawMessage
}

// New returns an empty Store.
func New() *Store {
	return &Store{}
}

// BuildMessage wraps raw payload bytes into a typed websocket message.
func BuildMessage(messageType string, data []byte) ([]byte, error) {
	return json.Marshal(Message{
		Type: messageType,
		Data: json.RawMessage(data),
	})
}

// Remember ingests a raw websocket message and updates stored state
// according to its type.
func (s *Store) Remember(data []byte) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	switch msg.Type {
	case TypeGasPrediction:
		s.gasHistory = appendHistory(s.gasHistory, msg.Data, maxGasHistoryCount)
	case TypeConnectionGap:
		s.gapHistory = appendHistory(s.gapHistory, msg.Data, maxGapHistoryCount)
	case TypeFeeStatistics:
		s.latestFeeStatistics = msg.Data
	}
}

// Replay returns the messages a newly connected client needs to rebuild
// current state: gas prediction history, gap history, and the latest fee
// statistics (when present).
func (s *Store) Replay() [][]byte {
	s.mu.RLock()
	defer s.mu.RUnlock()

	messages := make([][]byte, 0, 3)

	if history, err := marshalHistory(TypeGasPredictionHistory, s.gasHistory); err == nil {
		messages = append(messages, history)
	}
	if gaps, err := marshalHistory(TypeGapHistory, s.gapHistory); err == nil {
		messages = append(messages, gaps)
	}
	if len(s.latestFeeStatistics) > 0 {
		if fee, err := BuildMessage(TypeFeeStatistics, s.latestFeeStatistics); err == nil {
			messages = append(messages, fee)
		}
	}

	return messages
}

func appendHistory(history []json.RawMessage, payload json.RawMessage, max int) []json.RawMessage {
	history = append(history, payload)
	if len(history) > max {
		history = history[len(history)-max:]
	}
	return history
}

func marshalHistory(messageType string, payloads []json.RawMessage) ([]byte, error) {
	return json.Marshal(historyMessage{Type: messageType, Data: payloads})
}
