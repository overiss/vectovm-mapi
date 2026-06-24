package job

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("job not found")

// Store persists asynchronous job lifecycle state.
type Store interface {
	Create(ctx context.Context, id, jobType string) error
	Get(ctx context.Context, id string) (*Job, error)
	MarkRunning(ctx context.Context, id string) error
	MarkSucceeded(ctx context.Context, id string) error
	MarkFailed(ctx context.Context, id string, err error) error
}
