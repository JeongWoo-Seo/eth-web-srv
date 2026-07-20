package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/config"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/grpcserver"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
)

func main() {
	//////////////////////////
	// load config
	//////////////////////////
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.LoadConfig(ctx)

	logger.New(logger.Config{
		Service: cfg.Service,
		Env:     cfg.Env,
		Level:   slog.LevelInfo,
	})

	//////////////////////////
	// web socket
	//////////////////////////

	//////////////////////////
	// grpc
	//////////////////////////
	monitoringServer := grpcserver.NewGasMonitoringServer()
	err := grpcserver.StartGRPCServer(cfg.ServerPort, monitoringServer)
	if err != nil {
		logger.Error(ctx, "failed to start grpc server",
			err,
			slog.String("system", "gas monitoring grpc"),
		)
		panic(err)
	}

	//////////////////////////
	// server shutdown
	//////////////////////////
	<-ctx.Done()

	logger.Info(context.Background(), "Shutting down eth web server...")

	time.Sleep(2 * time.Second)
}
