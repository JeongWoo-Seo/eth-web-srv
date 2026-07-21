package http

import (
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/network/ws"
	"github.com/gin-contrib/cors"
)

func (s *Server) setRouteres() {
	s.router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // 개발용. 운영 환경에서는 특정 프론트엔드 주소(예: "http://localhost:3000") 지정 권장
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	s.router.GET("/ws", ws.HandleWs(s.hub))
}
