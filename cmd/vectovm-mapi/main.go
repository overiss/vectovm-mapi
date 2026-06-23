package main

import (
	"context"
	"log"

	starter "github.com/overiss/go-starter"
	"github.com/overiss/vectovm-mapi/internal/app"
	"github.com/overiss/vectovm-mapi/internal/config"
)

func main() {
	cfg := config.Init()
	application := app.Init(context.Background(), cfg)

	runner := starter.Init(application.Workers()...)
	if err := runner.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
