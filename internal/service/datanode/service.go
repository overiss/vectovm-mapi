package datanode

import (
	"context"
	"fmt"

	vaultclient "github.com/overiss/vectovm-mapi/internal/client/vault"
	sshclient "github.com/overiss/vectovm-mapi/internal/client/ssh"
	"github.com/overiss/vectovm-mapi/internal/model"
	"github.com/overiss/vectovm-mapi/pkg/crypto"
)

type Service struct {
	vault vaultclient.Client
}

func NewService(vault vaultclient.Client) *Service {
	return &Service{vault: vault}
}

func (s *Service) Create(ctx context.Context, req model.CreateDatanodeRequest) error {
	client, err := sshclient.Connect(ctx, sshclient.Credentials{
		Host:     req.Host,
		Port:     req.SSHPort(),
		User:     req.User,
		Password: req.Password,
	})
	if err != nil {
		return fmt.Errorf("connect to datanode vm: %w", err)
	}
	defer client.Close()

	if err := client.ProvisionDatanode(ctx); err != nil {
		return fmt.Errorf("provision datanode: %w", err)
	}

	if err := vaultclient.PutSSH(ctx, s.vault, req.UserID, req.Name, vaultclient.SSHCredentials{
		Host:     req.Host,
		Port:     req.SSHPort(),
		User:     req.User,
		Password: req.Password,
	}); err != nil {
		return fmt.Errorf("store ssh credentials in mapi-vault: %w", err)
	}

	return nil
}

func (s *Service) DeployVault(ctx context.Context, req model.DeployDatanodeVaultRequest) error {
	token, err := crypto.Generate64BitKey()
	if err != nil {
		return fmt.Errorf("generate vault root token: %w", err)
	}

	if err := vaultclient.PutVaultToken(ctx, s.vault, req.UserID, req.DatanodeName, token); err != nil {
		return fmt.Errorf("store vault token in mapi-vault: %w", err)
	}

	creds, err := vaultclient.GetSSH(ctx, s.vault, req.UserID, req.DatanodeName)
	if err != nil {
		return fmt.Errorf("read datanode ssh credentials: %w", err)
	}

	port := creds.Port
	if port == 0 {
		port = 22
	}

	client, err := sshclient.Connect(ctx, sshclient.Credentials{
		Host:     creds.Host,
		Port:     port,
		User:     creds.User,
		Password: creds.Password,
	})
	if err != nil {
		return fmt.Errorf("connect to datanode vm: %w", err)
	}
	defer client.Close()

	if err := client.RunVaultContainer(ctx, token); err != nil {
		return fmt.Errorf("start vault container: %w", err)
	}

	return nil
}
