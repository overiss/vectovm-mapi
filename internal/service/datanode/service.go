package datanode

import (
	"context"
	"errors"
	"fmt"
	"log"

	vaultclient "github.com/overiss/vectovm-mapi/internal/client/vault"
	sshclient "github.com/overiss/vectovm-mapi/internal/client/ssh"
	"github.com/overiss/vectovm-mapi/internal/config"
	"github.com/overiss/vectovm-mapi/internal/job"
	"github.com/overiss/vectovm-mapi/internal/model"
	"github.com/overiss/vectovm-mapi/pkg/crypto"
)

const (
	jobTypeCreate      = "datanode.create"
	jobTypeDeployVault = "datanode.vault.deploy"
)

var (
	ErrQueueSaturated = errors.New("too many concurrent provisioning jobs")
	ErrJobNotFound    = job.ErrNotFound
)

type Service struct {
	vault       vaultclient.Client
	jobs        job.Store
	sshOpts     sshclient.Options
	vaultLogLines int
	sem         chan struct{}
}

func NewService(vault vaultclient.Client, jobs job.Store, cfg *config.Datanode) *Service {
	maxJobs := cfg.MaxConcurrentJobs
	if maxJobs <= 0 {
		maxJobs = 64
	}

	return &Service{
		vault:         vault,
		jobs:          jobs,
		sshOpts:       sshclient.DefaultOptions(cfg),
		vaultLogLines: cfg.VaultLogLines,
		sem:           make(chan struct{}, maxJobs),
	}
}

func (s *Service) GetJob(ctx context.Context, id string) (*job.Job, error) {
	j, err := s.jobs.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return j, nil
}

func (s *Service) startAsync(jobID string, run func(context.Context) error) {
	go func() {
		defer func() { <-s.sem }()

		ctx := context.Background()
		if err := s.jobs.MarkRunning(ctx, jobID); err != nil {
			log.Printf("job %s mark running failed: %v", jobID, err)
		}

		if err := run(ctx); err != nil {
			if markErr := s.jobs.MarkFailed(ctx, jobID, err); markErr != nil {
				log.Printf("job %s mark failed: %v (original: %v)", jobID, markErr, err)
			}
			return
		}

		if err := s.jobs.MarkSucceeded(ctx, jobID); err != nil {
			log.Printf("job %s mark succeeded failed: %v", jobID, err)
		}
	}()
}

func (s *Service) enqueue(ctx context.Context, jobType string, run func(context.Context) error) (string, error) {
	select {
	case s.sem <- struct{}{}:
	default:
		return "", ErrQueueSaturated
	}

	id, err := crypto.GenerateID()
	if err != nil {
		<-s.sem
		return "", err
	}

	if err := s.jobs.Create(ctx, id, jobType); err != nil {
		<-s.sem
		return "", fmt.Errorf("create job record: %w", err)
	}

	s.startAsync(id, run)
	return id, nil
}

func (s *Service) EnqueueCreate(ctx context.Context, req model.CreateDatanodeRequest) (string, error) {
	reqCopy := req
	return s.enqueue(ctx, jobTypeCreate, func(runCtx context.Context) error {
		return s.create(runCtx, reqCopy)
	})
}

func (s *Service) EnqueueDeployVault(ctx context.Context, req model.DeployDatanodeVaultRequest) (string, error) {
	reqCopy := req
	return s.enqueue(ctx, jobTypeDeployVault, func(runCtx context.Context) error {
		return s.deployVault(runCtx, reqCopy)
	})
}

func (s *Service) create(ctx context.Context, req model.CreateDatanodeRequest) error {
	client, err := sshclient.Connect(ctx, sshclient.Credentials{
		Host:     req.Host,
		Port:     req.SSHPort(),
		User:     req.User,
		Password: req.Password,
	}, s.sshOpts)
	if err != nil {
		return fmt.Errorf("connect to datanode vm: %w", err)
	}
	defer client.Close()

	if err := client.PrepareDatanode(ctx); err != nil {
		return fmt.Errorf("prepare datanode: %w", err)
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

func (s *Service) deployVault(ctx context.Context, req model.DeployDatanodeVaultRequest) error {
	token, err := crypto.Generate64BitKey()
	if err != nil {
		return fmt.Errorf("generate vault root token: %w", err)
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
	}, s.sshOpts)
	if err != nil {
		return fmt.Errorf("connect to datanode vm: %w", err)
	}
	defer client.Close()

	if err := client.DeployVault(ctx, token); err != nil {
		return fmt.Errorf("deploy vault service: %w", err)
	}

	if err := vaultclient.PutVaultToken(ctx, s.vault, req.UserID, req.DatanodeName, token); err != nil {
		return fmt.Errorf("store vault token in mapi-vault: %w", err)
	}

	return nil
}

func (s *Service) connectStored(ctx context.Context, userID, datanodeName string) (*sshclient.Client, error) {
	creds, err := vaultclient.GetSSH(ctx, s.vault, userID, datanodeName)
	if err != nil {
		return nil, fmt.Errorf("read datanode ssh credentials: %w", err)
	}

	port := creds.Port
	if port == 0 {
		port = 22
	}

	return sshclient.Connect(ctx, sshclient.Credentials{
		Host:     creds.Host,
		Port:     port,
		User:     creds.User,
		Password: creds.Password,
	}, s.sshOpts)
}

func (s *Service) GetRuntimeInfo(ctx context.Context, req model.DatanodeRuntimeRequest) (*model.DatanodeRuntimeResponse, error) {
	client, err := s.connectStored(ctx, req.UserID, req.DatanodeName)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	resp := &model.DatanodeRuntimeResponse{
		UserID:       req.UserID,
		DatanodeName: req.DatanodeName,
	}

	if resp.Datanode, err = client.DatanodeInfo(ctx); err != nil {
		return nil, fmt.Errorf("collect datanode info: %w", err)
	}
	if resp.VaultStatus, err = client.VaultServiceStatus(ctx); err != nil {
		return nil, fmt.Errorf("collect vault service status: %w", err)
	}
	if resp.VaultLogs, err = client.VaultLogs(ctx, s.vaultLogLines); err != nil {
		return nil, fmt.Errorf("collect vault logs: %w", err)
	}

	return resp, nil
}
