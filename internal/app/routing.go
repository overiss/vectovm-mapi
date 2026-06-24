package app

import (
	"context"

	"github.com/overiss/vectovm-mapi/internal/server/http/middleware"
)

func (a *Application) registerRoutes(ctx context.Context) {
	_ = ctx

	router := a.httpServer.Router()

	router.GET("/healthz", a.handlerContainer.Health.Liveness)
	router.GET("/readyz", a.handlerContainer.Health.Readiness)

	core := router.Group("/core")
	core.Use(
		middleware.RequireTLS(),
		middleware.BearerToken(a.cfg.MapiBearerToken),
	)
	core.POST("/datanode/create", a.handlerContainer.Datanode.Create)
	core.POST("/datanode/vault/deploy", a.handlerContainer.Datanode.DeployVault)
	core.GET("/datanode/jobs/:id", a.handlerContainer.Datanode.JobStatus)
	core.GET("/datanode/runtime", a.handlerContainer.Datanode.Runtime)
}
