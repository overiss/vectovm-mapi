package app

import (
	"context"
	"log"

	starter "github.com/overiss/go-starter"
	"github.com/overiss/vectovm-mapi/internal/config"
	"github.com/overiss/vectovm-mapi/internal/server"
	hanlderHttp "github.com/overiss/vectovm-mapi/internal/server/http/handler"
	"github.com/overiss/vectovm-mapi/internal/service"
)

type Application struct {
	cfg              *config.Application
	netContainer     *server.Container
	handlerContainer *hanlderHttp.Container
	serviceContainer *service.Container
	workers          []starter.Worker
}

func Init(ctx context.Context, cfg *config.Application) *Application {
	app := &Application{
		cfg:     cfg,
		workers: make([]starter.Worker, 0),
	}

	app.initNetContainer()
	app.initServiceContainer(ctx)
	app.initHandlerContainer(ctx)
	app.expose(ctx)

	log.Printf("application initialized successfully")
	return app
}

func (a *Application) Workers() []starter.Worker {
	return a.workers
}
