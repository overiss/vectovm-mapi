package sshclient

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"time"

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
	conn *ssh.Client
}

func Connect(ctx context.Context, creds Credentials) (*Client, error) {
	config := &ssh.ClientConfig{
		User: creds.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(creds.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // TODO: pin host keys for production
		Timeout:         15 * time.Second,
	}

	addr := net.JoinHostPort(creds.Host, fmt.Sprintf("%d", creds.Port))

	dialer := &net.Dialer{Timeout: 15 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("ssh dial %s: %w", addr, err)
	}

	sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, config)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ssh handshake %s: %w", addr, err)
	}

	return &Client{conn: ssh.NewClient(sshConn, chans, reqs)}, nil
}

func (c *Client) Close() error {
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
			return "", fmt.Errorf("run command %q: %w (stderr: %s)", command, err, stderr.String())
		}
		return stdout.String(), nil
	}
}

func (c *Client) ProvisionDatanode(ctx context.Context) error {
	_, err := c.Run(ctx, vars.ProvisionDatanodeScript)
	return err
}

func (c *Client) RunVaultContainer(ctx context.Context, rootToken string) error {
	script, err := vars.RunVaultContainerScript(rootToken)
	if err != nil {
		return err
	}

	_, err = c.Run(ctx, script)
	return err
}
