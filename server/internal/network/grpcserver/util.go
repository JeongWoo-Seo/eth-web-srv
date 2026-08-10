package grpcserver

import (
	"encoding/json"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"
)

func response(success bool, message string) *pb.CommonResponse {
	return &pb.CommonResponse{
		Success: success,
		Message: message,
	}
}

func createWSMessage(mType string, data []byte) ([]byte, error) {
	m := struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}{
		Type: mType,
		Data: json.RawMessage(data),
	}

	return json.Marshal(m)
}
