package service

import (
	vaultclient "github.com/overiss/vectovm-mapi/internal/client/vault"
	"github.com/overiss/vectovm-mapi/internal/service/datanode"
)

type Container struct {
	Datanode *datanode.Service
}

func NewContainer(vault vaultclient.Client) *Container {
	return &Container{
		Datanode: datanode.NewService(vault),
	}
}
