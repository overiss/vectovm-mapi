package service

import (
	vaultclient "github.com/overiss/vectovm-mapi/internal/client/vault"
	"github.com/overiss/vectovm-mapi/internal/config"
	"github.com/overiss/vectovm-mapi/internal/service/datanode"
)

type Container struct {
	Datanode *datanode.Service
}

func NewContainer(vault vaultclient.Client, cfg config.Datanode) (*Container, *datanode.Worker) {
	svc := datanode.NewService(vault, &cfg)
	worker := datanode.NewWorker(svc, cfg.Workers)
	return &Container{Datanode: svc}, worker
}
