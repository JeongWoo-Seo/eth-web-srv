package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/config"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/grpcserver"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/httpserver"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/ws"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/store"
)

func main() {
	//////////////////////////
	// Root Context & OS Signal Handling
	//////////////////////////
	enableTls := flag.Bool("tls", false, "enable tls")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup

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
	st := store.New()
	hub := ws.NewHub(st)
	wg.Add(1)
	go func() {
		defer wg.Done()
		hub.Run(ctx)
	}()

	//////////////////////////
	// New network server
	//////////////////////////
	httpServer := httpserver.New(cfg.ServerHost, cfg.ServerPort, hub)
	grpcServer, err := grpcserver.NewGRPCServer(cfg.ServerHost, cfg.GRPCPort, hub,
		cfg.JwtSecret, cfg.Service, cfg.Service,
		cfg.TokenTimeout, cfg.GrpcClientId, cfg.GrpcClinetSecret, *enableTls)
	if err != nil {
		logger.Error(ctx, "failed to create grpc server",
			err,
			slog.String("system", "grpc"),
		)
		stop()
	}

	//////////////////////////
	//Start network Server
	//////////////////////////
	wg.Add(1)
	go func() {
		defer wg.Done()

		if err := grpcServer.Start(); err != nil {
			logger.Error(ctx, "failed to start grpc server",
				err,
				slog.String("system", "grpc"),
			)
			stop() // gRPC 가동 실패 시 전체 애플리케이션 종료 시그널 전발
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := httpServer.Start(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error(ctx, "failed to start http network", err)
			stop() // 가동 실패 시 전체 애플리케이션 종료 시그널 전발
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

	if err := grpcServer.Shutdown(shutdownCtx); err != nil {
		logger.Error(shutdownCtx, "failed to shutdown grpc network gracefully", err)
	}

	if err := httpServer.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error(shutdownCtx, "failed to shutdown http network gracefully", err)
	}

	wg.Wait()

	logger.Info(context.Background(), "eth web server stopped successfully")
}
