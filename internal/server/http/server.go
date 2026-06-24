package serverHttp

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/overiss/vectovm-mapi/internal/config"
)

type Http struct {
	server *http.Server
	router *gin.Engine
	name   string
}

func NewHttp(cfg *config.HttpServer, isDebug bool, tlsConfig *tls.Config) *Http {
	if isDebug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	maxHeader := cfg.MaxHeaderBytes
	if maxHeader <= 0 {
		maxHeader = 1 << 20
	}

	server := &http.Server{
		Addr:              cfg.Port,
		Handler:           router,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    maxHeader,
		TLSConfig:         tlsConfig,
		BaseContext: func(_ net.Listener) context.Context {
			return context.Background()
		},
	}

	return &Http{
		name:   cfg.Name,
		server: server,
		router: router,
	}
}

func (s *Http) Name() string {
	return s.name
}

func (s *Http) Start(ctx context.Context) error {
	log.Printf("%s starting on %s", s.name, s.server.Addr)

	errCh := make(chan error, 1)
	go func() {
		if s.server.TLSConfig != nil {
			errCh <- s.server.ListenAndServeTLS("", "")
			return
		}
		errCh <- s.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("%s failed: %w", s.name, err)
		}
		return nil
	}
}

func (s *Http) Stop(ctx context.Context) error {
	log.Printf("shutting down server %s", s.name)

	if err := s.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown %s: %w", s.name, err)
	}

	log.Printf("%s stopped successfully", s.name)
	return nil
}

func (s *Http) Router() *gin.Engine {
	return s.router
}
