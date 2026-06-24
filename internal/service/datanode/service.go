package datanode

import (
	"context"
	"errors"
	"fmt"
	"sync"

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

var ErrQueueSaturated = errors.New("provision queue is saturated")

type task struct {
	jobID string
	run   func(context.Context) error
}

type Service struct {
	vault   vaultclient.Client
	jobs    *job.Registry
	queue   chan task
	sshOpts sshclient.Options
}

func NewService(vault vaultclient.Client, cfg *config.Datanode) *Service {
	return &Service{
		vault:   vault,
		jobs:    job.NewRegistry(),
		queue:   make(chan task, cfg.QueueSize),
		sshOpts: sshclient.DefaultOptions(cfg),
	}
}

func (s *Service) Jobs() *job.Registry {
	return s.jobs
}

func (s *Service) RunWorkers(ctx context.Context, workers int) error {
	if workers <= 0 {
		workers = 1
	}

	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			s.worker(ctx)
		}()
	}

	<-ctx.Done()
	wg.Wait()
	return ctx.Err()
}

func (s *Service) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case item, ok := <-s.queue:
			if !ok {
				return
			}
			s.runTask(ctx, item)
		}
	}
}

func (s *Service) runTask(ctx context.Context, item task) {
	s.jobs.MarkRunning(item.jobID)
	if err := item.run(ctx); err != nil {
		s.jobs.MarkFailed(item.jobID, err)
		return
	}
	s.jobs.MarkSucceeded(item.jobID)
}

func (s *Service) enqueue(ctx context.Context, jobType string, run func(context.Context) error) (string, error) {
	id, err := crypto.GenerateID()
	if err != nil {
		return "", err
	}

	s.jobs.Create(id, jobType)

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case s.queue <- task{jobID: id, run: run}:
		return id, nil
	default:
		s.jobs.MarkFailed(id, ErrQueueSaturated)
		return "", ErrQueueSaturated
	}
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

type Worker struct {
	service *Service
	workers int
}

func NewWorker(service *Service, workers int) *Worker {
	return &Worker{service: service, workers: workers}
}

func (w *Worker) Name() string {
	return "datanode-provisioner"
}

func (w *Worker) Start(ctx context.Context) error {
	return w.service.RunWorkers(ctx, w.workers)
}

func (w *Worker) Stop(context.Context) error {
	return nil
}
