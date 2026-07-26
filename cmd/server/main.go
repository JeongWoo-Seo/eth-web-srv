package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/config"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/grpcserver"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/http"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/ws"
)

func main() {
	//////////////////////////
	// Root Context & OS Signal Handling
	//////////////////////////
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	//////////////////////////
	// Load Config & Initialize Logger
	//////////////////////////
	cfg := config.LoadConfig(ctx)

	logger.New(logger.Config{
		Service: cfg.Service,
		Env:     cfg.Env,
		Level:   slog.LevelInfo,
	})

	//////////////////////////
	// Initialize WebSocket Hub
	//////////////////////////
	hub := ws.NewHub()
	go hub.Run(ctx)

	//////////////////////////
	// New network server
	//////////////////////////
	httpServer := http.New(cfg.ServerHost, cfg.ServerPort, hub)
	monitoringServer := grpcserver.NewGasMonitoringServer(hub)

	//////////////////////////
	//Start network Server
	//////////////////////////

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()

		if err := grpcserver.StartGRPCServer(cfg.ServerHost, cfg.GRPCPort, monitoringServer); err != nil { // GRPCPort 분리 추천
			logger.Error(ctx, "failed to start grpc server",
				err,
				slog.String("system", "gas monitoring grpc"),
			)
			stop() // gRPC 가동 실패 시 전체 애플리케이션 종료 시그널 전발
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := httpServer.Start(ctx); err != nil {
			logger.Error(ctx, "failed to start http network", err)
			stop() // gRPC 가동 실패 시 전체 애플리케이션 종료 시그널 전발
		}
	}()

	logger.Info(ctx, "Starting eth web server...", slog.String("env", cfg.Env))

	//////////////////////////
	// Graceful Shutdown Wait Zone
	//////////////////////////
	<-ctx.Done()
	logger.Info(context.Background(), "Shutdown signal received, starting graceful shutdown...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error(shutdownCtx, "failed to shutdown http network gracefully", err)
	}

	logger.Info(context.Background(), "eth web server stopped successfully")
}
