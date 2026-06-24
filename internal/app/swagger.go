package app

import (
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/overiss/vectovm-mapi/api/docs"
)

func (a *Application) registerSwaggerRoutes() {
	a.httpServer.Router().GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
