package grpcserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"
	"google.golang.org/grpc"
)

type GasMonitoringServer struct {
	pb.UnimplementedGasPredictionServiceServer
}

func NewGasMonitoringServer() *GasMonitoringServer {
	return &GasMonitoringServer{}
}

func (g *GasMonitoringServer) UploadGasPredictions(stream grpc.ClientStreamingServer[pb.GasPredictionRequest, pb.GasPredictionResponse]) error {
	ctx := stream.Context()
	logger.Info(ctx, "Connect gas monitoring grpc ",
		slog.String("system", "gas monitoring grpc"))

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			logger.Info(ctx, "stream send and close",
				slog.String("system", "gas monitoring grpc"))
			return stream.SendAndClose(&pb.GasPredictionResponse{
				Success: true,
				Message: "Stream closed successfully",
			})
		}

		if err != nil {
			return err
		}

		// proto 메시지를 브라우저용 JSON으로 마샬링
		jsonData, err := json.Marshal(req)
		if err != nil {
			logger.Error(ctx, "failed to marchal grpc message json",
				err,
				slog.String("system", "gas monitoring grpc"),
			)
			continue
		}

		// 웹소켓 실시간 데이터 전송
		if g.broadcastHandler != nil {
			g.broadcastHandler(jsonData)
		}
	}
}

func StartGRPCServer(port string, monitoringServer pb.GasPredictionServiceServer) error {
	address := fmt.Sprintf("0.0.0.0:%s", port)
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("failed to listen TCP port(%s) : %w", address, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterGasPredictionServiceServer(grpcServer, monitoringServer)

	logger.Info(context.Background(), "Start grpc server",
		slog.String("system", "gas monitoring grpc"),
		slog.String("address", address))

	return grpcServer.Serve(lis)
}
