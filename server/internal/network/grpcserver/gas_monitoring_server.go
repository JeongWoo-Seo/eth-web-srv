package grpcserver

import (
	"context"
	"io"
	"log/slog"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/ws"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/store"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
)

type GasMonitoringServer struct {
	pb.UnimplementedGasPredictionServiceServer

	wsHub *ws.Hub
}

func NewGasMonitoringServer(hub *ws.Hub) *GasMonitoringServer {
	return &GasMonitoringServer{
		wsHub: hub,
	}
}

func (g *GasMonitoringServer) UploadGasPredictions(stream grpc.BidiStreamingServer[pb.GasPredictionStream, pb.GasPredictionResponse]) error {
	ctx := stream.Context()
	logger.Info(ctx, "Connect gas monitoring grpc ",
		slog.String("system", "gas monitoring grpc"))

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			logger.Info(ctx, "stream close",
				slog.String("system", "gas monitoring grpc"))
			return nil
		}

		if err != nil {
			return err
		}

		logger.Info(ctx, "Recieve gas monitoring event to grpc",
			slog.String("system", "gas monitoring grpc"))

		event, messageType := extractEvent(req)
		if event == nil {
			if err := stream.Send(&pb.GasPredictionResponse{
				Success: false,
				Message: "unknown gas monitoring event",
			}); err != nil {
				return err
			}
			continue
		}

		// 이벤트 본문을 브라우저용 JSON으로 마샬링
		jsonData, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(event)
		if err != nil {
			logger.Error(ctx, "failed to marshal grpc event json",
				err,
				slog.String("system", "gas monitoring grpc"),
			)
			if err := stream.Send(&pb.GasPredictionResponse{
				Success: false,
				Message: "failed to marshal gas monitoring event",
			}); err != nil {
				return err
			}
			continue
		}

		wsData, err := store.BuildMessage(messageType, jsonData)
		if err != nil {
			logger.Error(ctx, "failed to create websocket message",
				err,
				slog.String("system", "gas monitoring grpc"),
			)
			if err := stream.Send(&pb.GasPredictionResponse{
				Success: false,
				Message: "failed to create websocket message",
			}); err != nil {
				return err
			}

			continue
		}

		// 웹소켓 실시간 데이터 전송
		g.wsHub.BroadcastMessage(wsData)

		res := &pb.GasPredictionResponse{
			Success: true,
			Message: "ok",
		}

		if p := req.GetPrediction(); p != nil {
			res.AckBlock = p.NextBlockNumber
		}

		if err := stream.Send(res); err != nil {
			return err
		}
	}
}

func (g *GasMonitoringServer) UploadFeeBuckets(ctx context.Context, req *pb.FeeStatisticsRequest) (*pb.CommonResponse, error) {
	if req == nil {
		return response(false, "req is nil", pb.ResponseCode_INVALID_REQUEST), nil
	}

	if len(req.GetBuckets()) == 0 {
		return response(false, "fee bucket is empty", pb.ResponseCode_INVALID_DATA), nil
	}

	logger.Info(ctx, "received fee statistics from grpc",
		slog.String("system", "gas monitoring grpc"))

	//protobuf -> json
	jsonData, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(req)
	if err != nil {
		logger.Error(
			ctx,
			"failed to marshal fee statistics to json",
			err,
			slog.String("system", "gas monitoring grpc"),
		)
		return response(false, "failed to marshal fee statistics", pb.ResponseCode_INTERNAL_ERROR), nil
	}

	wsData, err := store.BuildMessage(store.TypeFeeStatistics, jsonData)
	if err != nil {
		return response(false, "failed to create websocket message", pb.ResponseCode_INTERNAL_ERROR), nil
	}

	// ws 전송
	g.wsHub.BroadcastMessage(wsData)

	return response(true, "fee statistisc updated", pb.ResponseCode_SUCCESS), nil
}
