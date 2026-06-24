package vars

import (
	"bytes"
	"fmt"
	"text/template"
)

const (
	VaultServiceName = "vectovm-vault"
	VaultListenPort  = 8200
	VaultVersion     = "1.17.2"
)

// PrepareDatanodeScript installs only what is required for native vault deployment.
const PrepareDatanodeScript = `set -e
export DEBIAN_FRONTEND=noninteractive
if command -v curl >/dev/null 2>&1 && command -v unzip >/dev/null 2>&1; then
  exit 0
fi
if command -v apt-get >/dev/null 2>&1; then
  apt-get update -qq
  apt-get install -y -qq ca-certificates curl unzip
elif command -v yum >/dev/null 2>&1; then
  yum install -y ca-certificates curl unzip
else
  echo "unsupported package manager" >&2
  exit 1
fi
`

var deployVaultScript = template.Must(template.New("vault").Parse(`set -e
export DEBIAN_FRONTEND=noninteractive
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) VAULT_ARCH=amd64 ;;
  aarch64|arm64) VAULT_ARCH=arm64 ;;
  *) echo "unsupported architecture: $ARCH" >&2; exit 1 ;;
esac
if ! command -v vault >/dev/null 2>&1; then
  curl -fsSL "https://releases.hashicorp.com/vault/{{.Version}}/vault_{{.Version}}_linux_${VAULT_ARCH}.zip" -o /tmp/vault.zip
  unzip -o /tmp/vault.zip -d /usr/local/bin
  chmod 0755 /usr/local/bin/vault
  rm -f /tmp/vault.zip
fi
id -u vault >/dev/null 2>&1 || useradd --system --home /var/lib/vault --shell /usr/sbin/nologin vault
install -d -o vault -g vault -m 0750 /var/lib/vault
cat >/etc/systemd/system/{{.ServiceName}}.service <<'UNIT'
[Unit]
Description=VectoVM Vault
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=vault
Group=vault
Environment=VAULT_DEV_ROOT_TOKEN_ID={{.RootToken}}
ExecStart=/usr/local/bin/vault server -dev -dev-root-token-id={{.RootToken}} -dev-listen-address=0.0.0.0:8200
Restart=on-failure
RestartSec=3
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable {{.ServiceName}}
systemctl restart {{.ServiceName}}
systemctl is-active --quiet {{.ServiceName}}
`))

func DeployVaultScript(rootToken string) (string, error) {
	var script bytes.Buffer
	if err := deployVaultScript.Execute(&script, map[string]any{
		"ServiceName": VaultServiceName,
		"Version":     VaultVersion,
		"RootToken":   rootToken,
	}); err != nil {
		return "", fmt.Errorf("render vault deploy script: %w", err)
	}
	return script.String(), nil
}
