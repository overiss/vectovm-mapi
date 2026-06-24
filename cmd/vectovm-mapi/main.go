// @title           VectoVM MAPI
// @version         1.0
// @description     Internal management API (upstream) for the VectoVM platform API service. Provisions user datanodes over SSH and stores secrets in mapi-vault. Job statuses are persisted in Cassandra.
// @description     Protected endpoints require HTTPS and a Bearer token.
// @termsOfService  https://overiss.github.io/terms

// @contact.name   VectoVM Team
// @contact.url    https://github.com/overiss/vectovm-mapi

// @license.name  Proprietary

// @host      localhost:8443
// @BasePath  /
// @schemes   https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Provide the value as: Bearer {token}

package main

import (
	"context"
	"log"

	starter "github.com/overiss/go-starter/v2"
	"github.com/overiss/vectovm-mapi/internal/app"
	"github.com/overiss/vectovm-mapi/internal/config"
)

func main() {
	cfg, err := config.Init()
	if err != nil {
		log.Fatal(err)
	}

	application, err := app.Init(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}

	runner := starter.Init(application.Workers()...)
	if err := runner.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
