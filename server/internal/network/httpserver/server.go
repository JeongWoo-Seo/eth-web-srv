package httpserver

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/logger"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/ws"
	"github.com/gin-gonic/gin"
)

type Server struct {
	httpServer *http.Server
	router     *gin.Engine
	hub        *ws.Hub
}

func New(host, port string, hub *ws.Hub) *Server {
	router := gin.Default()

	s := &Server{
		router: router,
		hub:    hub,
		httpServer: &http.Server{
			Addr:    host + ":" + port,
			Handler: router,
		},
	}

	//router
	s.setRouteres()

	return s
}

func (s *Server) Start(ctx context.Context) error {
	logger.Info(ctx, "[gin] web server start",
		slog.String("address", s.httpServer.Addr))
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	logger.Info(ctx, "[gin] web server shutdown",
		slog.String("address", s.httpServer.Addr))
	return s.httpServer.Shutdown(ctx)
}
