package middleware

import (
	"crypto/tls"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/overiss/vectovm-mapi/internal/model"
)

func RequireTLS() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.TLS == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse{Error: "tls required"})
			return
		}
		c.Next()
	}
}

func ServerTLSConfig(certFile, keyFile string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}

	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.NoClientCert,
		MinVersion:   tls.VersionTLS12,
	}, nil
}
