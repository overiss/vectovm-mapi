package vaultclient

import (
	"os"
	"path/filepath"
)

func (f *Filesystem) Ready() error {
	if err := os.MkdirAll(f.root, 0o700); err != nil {
		return err
	}

	probe := filepath.Join(f.root, ".ready")
	if err := os.WriteFile(probe, []byte("ok"), 0o600); err != nil {
		return err
	}
	return os.Remove(probe)
}
