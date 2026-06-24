package job

import (
	"context"
	"errors"
	"time"

	"github.com/gocql/gocql"
)

type CassandraStore struct {
	session *gocql.Session
}

func NewCassandraStore(session *gocql.Session) *CassandraStore {
	return &CassandraStore{session: session}
}

func (s *CassandraStore) Create(ctx context.Context, id, jobType string) error {
	now := time.Now().UTC()
	return s.session.Query(
		`INSERT INTO jobs (id, type, status, created_at) VALUES (?, ?, ?, ?) IF NOT EXISTS`,
		id, jobType, StatusPending, now,
	).WithContext(ctx).Exec()
}

func (s *CassandraStore) Get(ctx context.Context, id string) (*Job, error) {
	var (
		job        Job
		finishedAt time.Time
	)

	err := s.session.Query(
		`SELECT id, type, status, error, created_at, finished_at FROM jobs WHERE id = ?`,
		id,
	).WithContext(ctx).Scan(
		&job.ID,
		&job.Type,
		&job.Status,
		&job.Error,
		&job.CreatedAt,
		&finishedAt,
	)
	if errors.Is(err, gocql.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if !finishedAt.IsZero() {
		t := finishedAt.UTC()
		job.FinishedAt = &t
	}

	job.CreatedAt = job.CreatedAt.UTC()
	return &job, nil
}

func (s *CassandraStore) MarkRunning(ctx context.Context, id string) error {
	return s.session.Query(
		`UPDATE jobs SET status = ? WHERE id = ?`,
		StatusRunning, id,
	).WithContext(ctx).Exec()
}

func (s *CassandraStore) MarkSucceeded(ctx context.Context, id string) error {
	now := time.Now().UTC()
	return s.session.Query(
		`UPDATE jobs SET status = ?, finished_at = ?, error = ? WHERE id = ?`,
		StatusSucceeded, now, "", id,
	).WithContext(ctx).Exec()
}

func (s *CassandraStore) MarkFailed(ctx context.Context, id string, err error) error {
	now := time.Now().UTC()
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return s.session.Query(
		`UPDATE jobs SET status = ?, finished_at = ?, error = ? WHERE id = ?`,
		StatusFailed, now, msg, id,
	).WithContext(ctx).Exec()
}
