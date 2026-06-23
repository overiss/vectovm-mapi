package vaultclient

import (
	"fmt"
	"path"
)

const datanodesDir = "datanodes"

func DatanodeBase(userID, datanodeName string) string {
	return path.Join(userID, datanodesDir, datanodeName)
}

func DatanodeSSHSecret(userID, datanodeName string) string {
	return path.Join(DatanodeBase(userID, datanodeName), "ssh")
}

func DatanodeVaultTokenSecret(userID, datanodeName string) string {
	return path.Join(DatanodeBase(userID, datanodeName), "vault-root-token")
}

func ValidatePathSegment(name, label string) error {
	if name == "" {
		return fmt.Errorf("%s is required", label)
	}
	if name == "." || name == ".." {
		return fmt.Errorf("invalid %s", label)
	}
	return nil
}
