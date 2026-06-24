package sshclient

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"time"

	"github.com/overiss/vectovm-mapi/internal/config"
	"github.com/overiss/vectovm-mapi/internal/vars"
	"golang.org/x/crypto/ssh"
)

type Credentials struct {
	Host     string
	Port     int
	User     string
	Password string
}

type Client struct {
	conn   *ssh.Client
	cancel context.CancelFunc
}

type Options struct {
	DialTimeout time.Duration
	KeepAlive   time.Duration
	Retry       int
}

func DefaultOptions(cfg *config.Datanode) Options {
	if cfg == nil {
		return Options{
			DialTimeout: 10 * time.Second,
			KeepAlive:   30 * time.Second,
			Retry:       3,
		}
	}
	return Options{
		DialTimeout: cfg.SSHDial,
		KeepAlive:   cfg.SSHKeep,
		Retry:       cfg.SSHRetry,
	}
}

func Connect(ctx context.Context, creds Credentials, opts Options) (*Client, error) {
	if opts.Retry <= 0 {
		opts.Retry = 1
	}

	var lastErr error
	for attempt := 1; attempt <= opts.Retry; attempt++ {
		client, err := dial(ctx, creds, opts)
		if err == nil {
			return client, nil
		}
		lastErr = err
		if attempt == opts.Retry || ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
		}
	}

	return nil, lastErr
}

func dial(ctx context.Context, creds Credentials, opts Options) (*Client, error) {
	sshConfig := &ssh.ClientConfig{
		User: creds.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(creds.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // TODO: pin host keys for production
		Timeout:         opts.DialTimeout,
	}

	addr := net.JoinHostPort(creds.Host, fmt.Sprintf("%d", creds.Port))

	dialer := &net.Dialer{Timeout: opts.DialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("ssh dial %s: %w", addr, err)
	}

	sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, sshConfig)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ssh handshake %s: %w", addr, err)
	}

	client := ssh.NewClient(sshConn, chans, reqs)

	keepAliveCtx, cancel := context.WithCancel(context.Background())
	wrapped := &Client{conn: client, cancel: cancel}

	if opts.KeepAlive > 0 {
		go keepAlive(keepAliveCtx, client, opts.KeepAlive)
	}

	return wrapped, nil
}

func keepAlive(ctx context.Context, client *ssh.Client, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
			if err != nil {
				return
			}
		}
	}
}

func (c *Client) Close() error {
	if c.cancel != nil {
		c.cancel()
	}
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) Run(ctx context.Context, command string) (string, error) {
	session, err := c.conn.NewSession()
	if err != nil {
		return "", fmt.Errorf("create ssh session: %w", err)
	}
	defer session.Close()

	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	done := make(chan error, 1)
	go func() {
		done <- session.Run(command)
	}()

	select {
	case <-ctx.Done():
		_ = session.Signal(ssh.SIGTERM)
		return "", ctx.Err()
	case err := <-done:
		if err != nil {
			return "", fmt.Errorf("run command: %w (stderr: %s)", err, stderr.String())
		}
		return stdout.String(), nil
	}
}

func (c *Client) PrepareDatanode(ctx context.Context) error {
	_, err := c.Run(ctx, vars.PrepareDatanodeScript)
	return err
}

func (c *Client) DeployVault(ctx context.Context, rootToken string) error {
	script, err := vars.DeployVaultScript(rootToken)
	if err != nil {
		return err
	}
	_, err = c.Run(ctx, script)
	return err
}

func (c *Client) DatanodeInfo(ctx context.Context) (string, error) {
	return c.Run(ctx, `hostname && uptime && df -h / && (free -h 2>/dev/null || true)`)
}

func (c *Client) VaultServiceStatus(ctx context.Context) (string, error) {
	cmd := fmt.Sprintf("systemctl status %s --no-pager || true", vars.VaultServiceName)
	return c.Run(ctx, cmd)
}

func (c *Client) VaultLogs(ctx context.Context, lines int) (string, error) {
	if lines <= 0 {
		lines = 100
	}
	cmd := fmt.Sprintf("journalctl -u %s -n %d --no-pager || true", vars.VaultServiceName, lines)
	return c.Run(ctx, cmd)
}
