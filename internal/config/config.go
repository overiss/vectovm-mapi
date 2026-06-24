package config

import (
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

var Version = "v1.0.0" // would be rewritten on build stage

type (
	Application struct {
		HttpServer *HttpServer `envconfig:"HTTP_SERVER" required:"true"`
		Datanode   Datanode    `envconfig:"DATANODE"`
		Cassandra  Cassandra   `envconfig:"CASSANDRA"`

		MapiBearerToken string `envconfig:"MAPI_BEARER_TOKEN" required:"true"`
		MapiVaultRoot   string `envconfig:"MAPI_VAULT_ROOT" required:"true"`

		Version string
		IsDebug bool `envconfig:"IS_DEBUG"`
	}

	HttpServer struct {
		Name              string        `envconfig:"NAME" required:"true"`
		Port              string        `envconfig:"PORT" required:"true"`
		ReadTimeout       time.Duration `envconfig:"READ_TIMEOUT" default:"10s"`
		ReadHeaderTimeout time.Duration `envconfig:"READ_HEADER_TIMEOUT" default:"5s"`
		WriteTimeout      time.Duration `envconfig:"WRITE_TIMEOUT" default:"15s"`
		IdleTimeout       time.Duration `envconfig:"IDLE_TIMEOUT" default:"120s"`
		MaxHeaderBytes    int           `envconfig:"MAX_HEADER_BYTES" default:"1048576"`

		TLSCertFile string `envconfig:"TLS_CERT_FILE"`
		TLSKeyFile  string `envconfig:"TLS_KEY_FILE"`
	}

	Datanode struct {
		MaxConcurrentJobs int           `envconfig:"MAX_CONCURRENT_JOBS" default:"64"`
		SSHDial           time.Duration `envconfig:"SSH_DIAL_TIMEOUT" default:"10s"`
		SSHKeep           time.Duration `envconfig:"SSH_KEEPALIVE" default:"30s"`
		SSHRetry          int           `envconfig:"SSH_RETRY_ATTEMPTS" default:"3"`
		VaultLogLines     int           `envconfig:"VAULT_LOG_LINES" default:"100"`
	}

	Cassandra struct {
		Hosts              string        `envconfig:"HOSTS" required:"true"`
		Keyspace           string        `envconfig:"KEYSPACE" default:"mapi"`
		Username           string        `envconfig:"USERNAME"`
		Password           string        `envconfig:"PASSWORD"`
		Consistency        string        `envconfig:"CONSISTENCY" default:"QUORUM"`
		ReplicationFactor  int           `envconfig:"REPLICATION_FACTOR" default:"1"`
		ConnectTimeout     time.Duration `envconfig:"CONNECT_TIMEOUT" default:"10s"`
	}

	TLS struct {
		CertFile string
		KeyFile  string
	}
)

func (s *HttpServer) TLS() *TLS {
	if s.TLSCertFile == "" || s.TLSKeyFile == "" {
		return nil
	}
	return &TLS{
		CertFile: s.TLSCertFile,
		KeyFile:  s.TLSKeyFile,
	}
}

func (a *Application) normalize() {
	if a.Datanode.MaxConcurrentJobs <= 0 {
		a.Datanode.MaxConcurrentJobs = 64
	}
	if a.Datanode.SSHRetry <= 0 {
		a.Datanode.SSHRetry = 3
	}
	if a.Datanode.VaultLogLines <= 0 {
		a.Datanode.VaultLogLines = 100
	}
	if a.Cassandra.ReplicationFactor <= 0 {
		a.Cassandra.ReplicationFactor = 1
	}
}

func Init() (*Application, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: error loading .env file")
	}

	cfg := new(Application)
	if err := envconfig.Process("", cfg); err != nil {
		return nil, fmt.Errorf("process config: %w", err)
	}
	cfg.normalize()

	cfg.Version = Version
	return cfg, nil
}
