package app

import (
	"context"
	"fmt"
	"log"

	starter "github.com/overiss/go-starter/v2"
	vaultclient "github.com/overiss/vectovm-mapi/internal/client/vault"
	"github.com/overiss/vectovm-mapi/internal/config"
	serverHttp "github.com/overiss/vectovm-mapi/internal/server/http"
	hanlderHttp "github.com/overiss/vectovm-mapi/internal/server/http/handler"
	"github.com/overiss/vectovm-mapi/internal/service"
)

type Application struct {
	cfg              *config.Application
	vault            *vaultclient.Filesystem
	httpServer       *serverHttp.Http
	handlerContainer *hanlderHttp.Container
	serviceContainer *service.Container
	workers          []starter.Worker
}

func Init(ctx context.Context, cfg *config.Application) (*Application, error) {
	app := &Application{
		cfg:     cfg,
		workers: make([]starter.Worker, 0),
	}

	if err := app.initServiceContainer(ctx); err != nil {
		return nil, err
	}
	if err := app.initNetContainer(); err != nil {
		return nil, err
	}
	app.initHandlerContainer(ctx)
	app.registerRoutes(ctx)
	app.registerSwaggerRoutes()

	log.Printf("application initialized successfully")
	return app, nil
}

func (a *Application) Workers() []starter.Worker {
	return a.workers
}

func (a *Application) initServiceContainer(ctx context.Context) error {
	_ = ctx

	vault, err := vaultclient.NewFilesystem(a.cfg.MapiVaultRoot)
	if err != nil {
		return fmt.Errorf("mapi-vault client: %w", err)
	}
	a.vault = vault

	services, provisioner := service.NewContainer(vault, a.cfg.Datanode)
	a.serviceContainer = services
	a.workers = append(a.workers, provisioner)
	return nil
}
