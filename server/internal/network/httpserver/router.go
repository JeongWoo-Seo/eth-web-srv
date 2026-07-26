package httpserver

import (
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/ws"
	"github.com/gin-contrib/cors"
)

func (s *Server) setRouteres() {
	s.router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	s.router.GET("/ws", ws.HandleWs(s.hub))
}
