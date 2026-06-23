package vars

import (
	"bytes"
	"fmt"
	"text/template"
)

const (
	VaultContainerName = "vectovm-vault"
	VaultContainerPort = 8200
)

const ProvisionDatanodeScript = `set -e
export DEBIAN_FRONTEND=noninteractive
if command -v docker >/dev/null 2>&1; then
  docker --version
else
  if command -v apt-get >/dev/null 2>&1; then
    apt-get update -qq
    apt-get install -y -qq ca-certificates curl
    curl -fsSL https://get.docker.com | sh
  elif command -v yum >/dev/null 2>&1; then
    yum install -y docker
    systemctl enable --now docker 2>/dev/null || service docker start
  else
    echo "unsupported package manager" >&2
    exit 1
  fi
fi
if ! docker compose version >/dev/null 2>&1; then
  if command -v apt-get >/dev/null 2>&1; then
    apt-get install -y -qq docker-compose-plugin 2>/dev/null || apt-get install -y -qq docker-compose 2>/dev/null || true
  fi
fi
docker --version
docker compose version 2>/dev/null || docker-compose --version 2>/dev/null || true
`

var vaultContainerScript = template.Must(template.New("vault").Parse(`set -e
docker rm -f {{.ContainerName}} 2>/dev/null || true
docker run -d \
  --restart unless-stopped \
  --name {{.ContainerName}} \
  -p {{.Port}}:8200 \
  -e VAULT_DEV_ROOT_TOKEN_ID='{{.RootToken}}' \
  hashicorp/vault:latest \
  server -dev -dev-root-token-id='{{.RootToken}}' -dev-listen-address=0.0.0.0:8200
docker ps --filter name={{.ContainerName}}
`))

func RunVaultContainerScript(rootToken string) (string, error) {
	var script bytes.Buffer
	if err := vaultContainerScript.Execute(&script, map[string]any{
		"ContainerName": VaultContainerName,
		"Port":          VaultContainerPort,
		"RootToken":     rootToken,
	}); err != nil {
		return "", fmt.Errorf("render vault container script: %w", err)
	}
	return script.String(), nil
}
