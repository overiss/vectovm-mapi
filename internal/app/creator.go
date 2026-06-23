package app

import (
	"context"
	"crypto/tls"
	"log"

	vaultclient "github.com/overiss/vectovm-mapi/internal/client/vault"
	"github.com/overiss/vectovm-mapi/internal/server"
	serverHttp "github.com/overiss/vectovm-mapi/internal/server/http"
	hanlderHttp "github.com/overiss/vectovm-mapi/internal/server/http/handler"
	"github.com/overiss/vectovm-mapi/internal/server/http/middleware"
	"github.com/overiss/vectovm-mapi/internal/service"
)

func (a *Application) initNetContainer() {
	tlsCfg, err := a.buildTLSConfig()
	if err != nil {
		log.Fatalf("http server tls config: %v", err)
	}

	httpServer := serverHttp.NewHttp(a.cfg.HttpServer, a.cfg.IsDebug, tlsCfg)

	a.netContainer = server.NewContainer(httpServer)
	a.workers = append(a.workers, httpServer)
}

func (a *Application) buildTLSConfig() (*tls.Config, error) {
	tlsSettings := a.cfg.HttpServer.TLS()
	if tlsSettings == nil {
		return nil, nil
	}

	if tlsSettings.ClientCAFile == "" {
		log.Fatalf("HTTP_SERVER_TLS_CLIENT_CA_FILE is required for mTLS")
	}

	return middleware.ClientTLSConfig(
		tlsSettings.CertFile,
		tlsSettings.KeyFile,
		tlsSettings.ClientCAFile,
	)
}

func (a *Application) initHandlerContainer(ctx context.Context) {
	if a.serviceContainer == nil {
		log.Printf("serviceContainer is not initialized. use initServiceContainer before initHandlerContainer")
		return
	}

	_ = ctx

	a.handlerContainer = hanlderHttp.NewContainer(
		hanlderHttp.NewHealthHandler(a.cfg.Version),
		hanlderHttp.NewDatanodeHandler(a.serviceContainer.Datanode),
	)
}

func (a *Application) initServiceContainer(ctx context.Context) {
	_ = ctx

	vault, err := vaultclient.NewFilesystem(a.cfg.MapiVaultRoot)
	if err != nil {
		log.Fatalf("mapi-vault client: %v", err)
	}

	a.serviceContainer = service.NewContainer(vault)
}
