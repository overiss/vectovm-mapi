package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func Generate64BitKey() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random key: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
