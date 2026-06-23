package config

import (
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

var Version = "v1.0.0" // would be rewritten on build stage

type (
	Application struct {
		HttpServer *HttpServer `envconfig:"HTTP_SERVER" required:"true"`

		MapiBearerToken string `envconfig:"MAPI_BEARER_TOKEN" required:"true"`
		MapiVaultRoot   string `envconfig:"MAPI_VAULT_ROOT" required:"true"`

		Version string
		IsDebug bool `envconfig:"IS_DEBUG"`
	}

	HttpServer struct {
		Name         string        `envconfig:"NAME" required:"true"`
		Port         string        `envconfig:"PORT" required:"true"`
		ReadTimeout  time.Duration `envconfig:"READ_TIMEOUT" default:"15s"`
		WriteTimeout time.Duration `envconfig:"WRITE_TIMEOUT" default:"30s"`
		IdleTimeout  time.Duration `envconfig:"IDLE_TIMEOUT" default:"10s"`

		TLSCertFile     string `envconfig:"TLS_CERT_FILE"`
		TLSKeyFile      string `envconfig:"TLS_KEY_FILE"`
		TLSClientCAFile string `envconfig:"TLS_CLIENT_CA_FILE"`
	}

	TLS struct {
		CertFile     string
		KeyFile      string
		ClientCAFile string
	}
)

func (s *HttpServer) TLS() *TLS {
	if s.TLSCertFile == "" || s.TLSKeyFile == "" {
		return nil
	}
	return &TLS{
		CertFile:     s.TLSCertFile,
		KeyFile:      s.TLSKeyFile,
		ClientCAFile: s.TLSClientCAFile,
	}
}

func Init() *Application {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: error loading .env file")
	}

	vectovmMapi := new(Application)
	if err := envconfig.Process("", vectovmMapi); err != nil {
		log.Fatalf("cannot process config for vectovm-mapi: %v", err)
	}

	vectovmMapi.Version = Version

	return vectovmMapi
}
