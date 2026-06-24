package app

import (
	"context"
	"crypto/tls"
	"fmt"

	serverHttp "github.com/overiss/vectovm-mapi/internal/server/http"
	hanlderHttp "github.com/overiss/vectovm-mapi/internal/server/http/handler"
	"github.com/overiss/vectovm-mapi/internal/server/http/middleware"
)

func (a *Application) initNetContainer() error {
	tlsCfg, err := a.buildTLSConfig()
	if err != nil {
		return fmt.Errorf("http server tls config: %w", err)
	}

	a.httpServer = serverHttp.NewHttp(a.cfg.HttpServer, a.cfg.IsDebug, tlsCfg)
	a.workers = append(a.workers, a.httpServer)
	return nil
}

func (a *Application) buildTLSConfig() (*tls.Config, error) {
	tlsSettings := a.cfg.HttpServer.TLS()
	if tlsSettings == nil {
		return nil, nil
	}

	if tlsSettings.ClientCAFile == "" {
		return nil, fmt.Errorf("HTTP_SERVER_TLS_CLIENT_CA_FILE is required for mTLS")
	}

	return middleware.ClientTLSConfig(
		tlsSettings.CertFile,
		tlsSettings.KeyFile,
		tlsSettings.ClientCAFile,
	)
}

func (a *Application) initHandlerContainer(ctx context.Context) {
	_ = ctx

	a.handlerContainer = hanlderHttp.NewContainer(
		hanlderHttp.NewHealthHandler(a.cfg.Version, a.vault),
		hanlderHttp.NewDatanodeHandler(a.serviceContainer.Datanode),
	)
}
