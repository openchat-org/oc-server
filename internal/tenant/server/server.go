package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/openchat-org/oc-server/internal/tenant/config"
)

type Server struct {
	cfg        *config.Config
	router     *gin.Engine
	httpServer *http.Server
}

func NewServer(cfg *config.Config) *Server {
	gin.SetMode(gin.ReleaseMode)

	serverCfg := cfg.Server
	r := gin.New()

	hs := &http.Server{
		Addr:           fmt.Sprintf("%s:%d", serverCfg.Host, serverCfg.Port),
		Handler:        r.Handler(),
		ReadTimeout:    serverCfg.ReadTimeout,
		WriteTimeout:   serverCfg.WriteTimeout,
		IdleTimeout:    serverCfg.IdleTimeout,
		MaxHeaderBytes: serverCfg.MaxHeaderBytes,
	}

	return &Server{
		cfg:        cfg,
		router:     r,
		httpServer: hs,
	}
}

func (s *Server) Run() error {
	go func() {
		log.Printf("server starting at %s", fmt.Sprintf("%s:%d", s.cfg.Server.Host, s.cfg.Server.Port))
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown error: %v", err)
	}

	return nil
}

func (s *Server) Router() *gin.Engine {
	return s.router
}

func (s *Server) Config() *config.Config {
	return s.cfg
}
