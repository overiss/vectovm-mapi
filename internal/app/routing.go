package app

import (
	"context"

	"github.com/overiss/vectovm-mapi/internal/server/http/middleware"
)

func (a *Application) expose(ctx context.Context) {
	if a.handlerContainer == nil || a.netContainer == nil {
		return
	}
	a.registerRoutes(ctx)
}

func (a *Application) registerRoutes(ctx context.Context) {
	_ = ctx

	router := a.netContainer.Http().Router()

	router.GET("/healthz", a.handlerContainer.Health.Liveness)

	core := router.Group("/core")
	core.Use(
		middleware.RequireClientCert(),
		middleware.BearerToken(a.cfg.MapiBearerToken),
	)
	core.POST("/datanode/create", a.handlerContainer.Datanode.Create)
	core.POST("/datanode/vault/deploy", a.handlerContainer.Datanode.DeployVault)
}
