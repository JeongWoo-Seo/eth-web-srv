package grpcserver

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/ws"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	MessageTypeGasPrediction = "gas_prediction"
	MessageTypeFeeStatistics = "fee_statistics"
)

type GasMonitoringServer struct {
	pb.UnimplementedGasPredictionServiceServer
	addr       string
	lis        net.Listener
	grpcServer *grpc.Server
	wsHub      *ws.Hub
}

func NewGasMonitoringServer(addr string, port string, hub *ws.Hub) (*GasMonitoringServer, error) {
	address := fmt.Sprintf("%s:%s", addr, port)
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to listen grpc port(%s): %w", address, err)
	}

	grpcServer := grpc.NewServer()

	server := &GasMonitoringServer{
		wsHub:      hub,
		addr:       address,
		lis:        lis,
		grpcServer: grpcServer,
	}

	pb.RegisterGasPredictionServiceServer(grpcServer, server)

	return server, nil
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

		logger.Info(ctx, "Recieve gas prediction to grpc",
			slog.String("system", "gas monitoring grpc"))

		// proto 메시지를 브라우저용 JSON으로 마샬링
		jsonData, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(req)
		if err != nil {
			logger.Error(ctx, "failed to marchal grpc message json",
				err,
				slog.String("system", "gas monitoring grpc"),
			)
			continue
		}

		wsData, err := createWSMessage(MessageTypeGasPrediction, jsonData)
		if err != nil {
			logger.Error(ctx, "failed to create websocket message",
				err,
				slog.String("system", "gas monitoring grpc"),
			)
			continue
		}

		// 웹소켓 실시간 데이터 전송
		g.wsHub.BroadcastMessage(wsData)
	}
}

func (g *GasMonitoringServer) UploadFeeBuckets(ctx context.Context, req *pb.FeeStatisticsRequest) (*pb.CommonResponse, error) {
	if req == nil {
		return response(false, "req is nil"), nil
	}

	if len(req.GetBuckets()) == 0 {
		return response(false, "fee bucket is empty"), nil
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
		return response(false, "failed to marshal fee statistics"), nil
	}

	wsData, err := createWSMessage(MessageTypeFeeStatistics, jsonData)
	if err != nil {
		return response(false, "failed to create websocket message"), nil
	}

	// ws 전송
	g.wsHub.BroadcastMessage(wsData)

	return response(true, "fee statistisc updated"), nil
}

func (s *GasMonitoringServer) Start() error {
	logger.Info(context.Background(), "start grpc server",
		slog.String("system", "grpc"),
		slog.String("address", s.addr),
	)

	return s.grpcServer.Serve(s.lis)
}

func (s *GasMonitoringServer) Shutdown(ctx context.Context) error {
	done := make(chan struct{})

	go func() {
		s.grpcServer.GracefulStop()
		close(done)
	}()

	select {

	case <-done:
		logger.Info(ctx, "grpc server stopped gracefully",
			slog.String("system", "grpc"),
		)
		return nil

	case <-ctx.Done():
		logger.Warn(context.Background(), "grpc graceful shutdown timeout",
			slog.String("system", "grpc"),
		)

		// 강제 종료
		s.grpcServer.Stop()

		return ctx.Err()
	}
}
