package job

import (
	"sync"
	"time"
)

// Status represents the lifecycle state of a background job.
type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)

// Job describes an asynchronous provisioning task.
type Job struct {
	ID         string     `json:"id" example:"a1b2c3d4e5f6789012345678abcdef01"`
	Type       string     `json:"type" example:"datanode.create"`
	Status     Status     `json:"status" example:"pending"`
	Error      string     `json:"error,omitempty" example:""`
	CreatedAt  time.Time  `json:"created_at" example:"2026-06-24T12:00:00Z"`
	FinishedAt *time.Time `json:"finished_at,omitempty" example:"2026-06-24T12:01:00Z"`
}

type Registry struct {
	mu   sync.RWMutex
	jobs map[string]*Job
}

func NewRegistry() *Registry {
	return &Registry{jobs: make(map[string]*Job)}
}

func (r *Registry) Create(id, jobType string) *Job {
	job := &Job{
		ID:        id,
		Type:      jobType,
		Status:    StatusPending,
		CreatedAt: time.Now().UTC(),
	}

	r.mu.Lock()
	r.jobs[id] = job
	r.mu.Unlock()

	return job
}

func (r *Registry) Get(id string) (*Job, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	job, ok := r.jobs[id]
	if !ok {
		return nil, false
	}

	copy := *job
	return &copy, true
}

func (r *Registry) MarkRunning(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if job, ok := r.jobs[id]; ok {
		job.Status = StatusRunning
	}
}

func (r *Registry) MarkSucceeded(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	if job, ok := r.jobs[id]; ok {
		job.Status = StatusSucceeded
		job.FinishedAt = &now
	}
}

func (r *Registry) MarkFailed(id string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	if job, ok := r.jobs[id]; ok {
		job.Status = StatusFailed
		job.Error = err.Error()
		job.FinishedAt = &now
	}
}
