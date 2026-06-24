package cassandraclient

import (
	"fmt"
	"strings"

	"github.com/gocql/gocql"
	"github.com/overiss/vectovm-mapi/internal/config"
)

const (
	schemaJobsTable = `CREATE TABLE IF NOT EXISTS jobs (
		id text PRIMARY KEY,
		type text,
		status text,
		error text,
		created_at timestamp,
		finished_at timestamp
	)`
)

type Client struct {
	session *gocql.Session
}

func New(cfg config.Cassandra) (*Client, error) {
	hosts := parseHosts(cfg.Hosts)
	if len(hosts) == 0 {
		return nil, fmt.Errorf("cassandra hosts are required")
	}

	cluster := gocql.NewCluster(hosts...)
	cluster.Timeout = cfg.ConnectTimeout
	cluster.ConnectTimeout = cfg.ConnectTimeout
	cluster.Consistency = parseConsistency(cfg.Consistency)
	if cfg.Username != "" {
		cluster.Authenticator = gocql.PasswordAuthenticator{
			Username: cfg.Username,
			Password: cfg.Password,
		}
	}

	admin := *cluster
	admin.Keyspace = ""
	adminSession, err := admin.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("cassandra admin session: %w", err)
	}
	defer adminSession.Close()

	if err := adminSession.Query(fmt.Sprintf(
		"CREATE KEYSPACE IF NOT EXISTS %s WITH replication = {'class': 'SimpleStrategy', 'replication_factor': %d}",
		cfg.Keyspace,
		cfg.ReplicationFactor,
	)).Exec(); err != nil {
		return nil, fmt.Errorf("create keyspace %s: %w", cfg.Keyspace, err)
	}

	cluster.Keyspace = cfg.Keyspace
	session, err := cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("cassandra session: %w", err)
	}

	if err := session.Query(schemaJobsTable).Exec(); err != nil {
		session.Close()
		return nil, fmt.Errorf("create jobs table: %w", err)
	}

	return &Client{session: session}, nil
}

func (c *Client) Session() *gocql.Session {
	return c.session
}

func (c *Client) Close() {
	if c.session != nil {
		c.session.Close()
	}
}

func (c *Client) Ready() error {
	if c.session == nil {
		return fmt.Errorf("cassandra session is closed")
	}
	return c.session.Query("SELECT now() FROM system.local").Exec()
}

func parseHosts(raw string) []string {
	parts := strings.Split(raw, ",")
	hosts := make([]string, 0, len(parts))
	for _, part := range parts {
		host := strings.TrimSpace(part)
		if host != "" {
			hosts = append(hosts, host)
		}
	}
	return hosts
}

func parseConsistency(raw string) gocql.Consistency {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "ONE":
		return gocql.One
	case "LOCAL_ONE":
		return gocql.LocalOne
	case "LOCAL_QUORUM":
		return gocql.LocalQuorum
	case "ALL":
		return gocql.All
	default:
		return gocql.Quorum
	}
}
