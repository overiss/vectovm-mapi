package vaultclient

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Client interface {
	Put(ctx context.Context, secretPath string, data []byte) error
	Get(ctx context.Context, secretPath string) ([]byte, error)
}

type Filesystem struct {
	root string
}

func NewFilesystem(root string) (*Filesystem, error) {
	if root == "" {
		return nil, fmt.Errorf("mapi-vault root path is required")
	}
	return &Filesystem{root: root}, nil
}

func (f *Filesystem) absPath(secretPath string) (string, error) {
	clean := filepath.Clean(secretPath)
	abs, err := filepath.Abs(filepath.Join(f.root, clean))
	if err != nil {
		return "", fmt.Errorf("resolve secret path: %w", err)
	}

	rootAbs, err := filepath.Abs(f.root)
	if err != nil {
		return "", fmt.Errorf("resolve vault root: %w", err)
	}

	rel, err := filepath.Rel(rootAbs, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid secret path: %s", secretPath)
	}

	return abs, nil
}

func (f *Filesystem) Put(ctx context.Context, secretPath string, data []byte) error {
	_ = ctx

	abs, err := f.absPath(secretPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return fmt.Errorf("create secret dir: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(abs), ".secret-*")
	if err != nil {
		return fmt.Errorf("create temp secret file: %w", err)
	}
	tmpName := tmp.Name()

	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	defer cleanup()

	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("write secret: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		return fmt.Errorf("chmod secret: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp secret: %w", err)
	}

	if err := os.Rename(tmpName, abs); err != nil {
		return fmt.Errorf("commit secret: %w", err)
	}

	return nil
}

func (f *Filesystem) Get(ctx context.Context, secretPath string) ([]byte, error) {
	_ = ctx

	abs, err := f.absPath(secretPath)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("secret not found: %s", secretPath)
		}
		return nil, fmt.Errorf("read secret: %w", err)
	}

	return data, nil
}

type SSHCredentials struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
}

func PutSSH(ctx context.Context, client Client, userID, datanodeName string, creds SSHCredentials) error {
	if err := ValidatePathSegment(userID, "user_id"); err != nil {
		return err
	}
	if err := ValidatePathSegment(datanodeName, "datanode_name"); err != nil {
		return err
	}

	data, err := json.Marshal(creds)
	if err != nil {
		return fmt.Errorf("marshal ssh credentials: %w", err)
	}

	return client.Put(ctx, DatanodeSSHSecret(userID, datanodeName), data)
}

func GetSSH(ctx context.Context, client Client, userID, datanodeName string) (SSHCredentials, error) {
	if err := ValidatePathSegment(userID, "user_id"); err != nil {
		return SSHCredentials{}, err
	}
	if err := ValidatePathSegment(datanodeName, "datanode_name"); err != nil {
		return SSHCredentials{}, err
	}

	data, err := client.Get(ctx, DatanodeSSHSecret(userID, datanodeName))
	if err != nil {
		return SSHCredentials{}, err
	}

	var creds SSHCredentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return SSHCredentials{}, fmt.Errorf("unmarshal ssh credentials: %w", err)
	}

	return creds, nil
}

type VaultRootToken struct {
	Token string `json:"token"`
}

func PutVaultToken(ctx context.Context, client Client, userID, datanodeName, token string) error {
	if err := ValidatePathSegment(userID, "user_id"); err != nil {
		return err
	}
	if err := ValidatePathSegment(datanodeName, "datanode_name"); err != nil {
		return err
	}

	data, err := json.Marshal(VaultRootToken{Token: token})
	if err != nil {
		return fmt.Errorf("marshal vault token: %w", err)
	}

	return client.Put(ctx, DatanodeVaultTokenSecret(userID, datanodeName), data)
}
