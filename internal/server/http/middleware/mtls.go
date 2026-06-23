package middleware

import (
	"crypto/tls"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/overiss/vectovm-mapi/internal/model"
)

func RequireClientCert() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.TLS == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse{Error: "tls required"})
			return
		}

		if len(c.Request.TLS.PeerCertificates) == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse{Error: "client certificate required"})
			return
		}

		if c.Request.TLS.VerifiedChains == nil || len(c.Request.TLS.VerifiedChains) == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse{Error: "client certificate not trusted"})
			return
		}

		c.Next()
	}
}

func ClientTLSConfig(certFile, keyFile, clientCAFile string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS12,
	}

	if clientCAFile != "" {
		pool, err := loadCertPool(clientCAFile)
		if err != nil {
			return nil, err
		}
		tlsConfig.ClientCAs = pool
	}

	return tlsConfig, nil
}
