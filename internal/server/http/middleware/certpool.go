package middleware

import (
	"crypto/x509"
	"errors"
	"fmt"
	"os"
)

func loadCertPool(caFile string) (*x509.CertPool, error) {
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("parse ca cert %s: %w", caFile, errors.New("no certificates found"))
	}

	return pool, nil
}
