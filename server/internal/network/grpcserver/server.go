package grpcserver

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/ws"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"
	"google.golang.org/grpc"
)

type GRPCServer struct {
	addr                string
	lis                 net.Listener
	grpcServer          *grpc.Server
	authServer          *AuthServer
	gasMonitoringServer *GasMonitoringServer
	validator           *JWTValidator
}

func NewGRPCServer(addr, port string, hub *ws.Hub, jwtSecret, issuer, audience, accessTokenTTL, monClient,
	monClientSecret string, enableTls bool, caCertFile, serverCertFile, serverKeyFile string) (*GRPCServer, error) {
	address := fmt.Sprintf("%s:%s", addr, port)

	lis, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("failed to listen grpc port(%s): %w", address, err)
	}

	tokenTimeout, err := time.ParseDuration(accessTokenTTL)
	if err != nil {
		return nil, fmt.Errorf("invalid TOKEN_TIMEOUT: %w", err)
	}

	validator := NewJWTValidator(jwtSecret, issuer, audience)
	authServer := NewAuthServer(jwtSecret, issuer, audience, tokenTimeout)
	if err := authServer.AddClient(monClient, monClientSecret); err != nil {
		return nil, err
	}

	gasMonitoringServer := NewGasMonitoringServer(hub)

	serverOpts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(UnaryAuthInterceptor(validator)),
		grpc.ChainStreamInterceptor(StreamAuthInterceptor(validator)),
	}

	if enableTls {
		tlsCerdentials, err := loadTLSCredentials(caCertFile, serverCertFile, serverKeyFile)
		if err != nil {
			return nil, fmt.Errorf("can not load tls credentials: %v", err)
		}
		serverOpts = append(serverOpts, grpc.Creds(tlsCerdentials))
	}

	grpcServer := grpc.NewServer(serverOpts...)

	pb.RegisterAuthServiceServer(grpcServer, authServer)
	pb.RegisterGasPredictionServiceServer(grpcServer, gasMonitoringServer)

	return &GRPCServer{
		addr:                address,
		lis:                 lis,
		grpcServer:          grpcServer,
		authServer:          authServer,
		gasMonitoringServer: gasMonitoringServer,
		validator:           validator,
	}, nil
}

func (s *GRPCServer) Start() error {
	logger.Info(context.Background(), "start grpc server", slog.String("system", "grpc"),
		slog.String("address", s.addr),
	)
	return s.grpcServer.Serve(s.lis)
}

func (s *GRPCServer) Shutdown(ctx context.Context) error {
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

		s.grpcServer.Stop()

		return ctx.Err()
	}
}
