package grpcserver

import (
	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/store"
	"google.golang.org/protobuf/proto"
)

func response(success bool, message string, code pb.ResponseCode) *pb.CommonResponse {
	return &pb.CommonResponse{
		Success: success,
		Message: message,
		Code:    code,
	}
}

func extractEvent(req *pb.GasPredictionStream) (proto.Message, string) {
	switch {
	case req.GetPrediction() != nil:
		return req.GetPrediction(), store.TypeGasPrediction

	case req.GetGap() != nil:
		return req.GetGap(), store.TypeConnectionGap

	default:
		return nil, ""
	}
}
