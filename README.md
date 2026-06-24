# vectovm-mapi

Management API for the [VectoVM](https://github.com/overiss/vectovm-mapi) platform. The service provisions user **datanodes** over SSH, stores secrets in **mapi-vault**, and deploys HashiCorp Vault as a native **systemd** service on user VMs.

## Architecture

```
                    ┌─────────────────┐
  Client (mTLS +    │  vectovm-mapi   │
  Bearer token) ──► │  HTTP API       │
                    └────────┬────────┘
                             │
              ┌──────────────┼──────────────┐
              ▼              ▼              ▼
        mapi-vault     SSH (datanode)   job queue
        (secrets)      provisioning     (async workers)
```

| Component | Role |
|-----------|------|
| **vectovm-mapi** | HTTP entry point; validates mTLS + Bearer token; enqueues provisioning jobs |
| **mapi-vault** | Filesystem-backed secret store (`{user_id}/datanodes/{name}/…`) |
| **vectovm-datanode** | User VM; receives SSH commands to prepare the host and run Vault |

### Provisioning flow

1. **Create datanode** — SSH connectivity check, install minimal prerequisites (`curl`, `unzip`), store SSH credentials in mapi-vault.
2. **Deploy Vault** — Install HashiCorp Vault binary, configure `vectovm-vault` systemd unit, start the service, persist the generated root token in mapi-vault.

Long-running operations are **asynchronous**: the API returns `202 Accepted` with a `job_id`. Poll job status until `succeeded` or `failed`.

## Requirements

- Go **1.26+**
- TLS server certificate and key
- Client CA for mutual TLS (mTLS)
- Writable directory for mapi-vault (`MAPI_VAULT_ROOT`)
- Network access from mapi to user datanode VMs on SSH (default port 22)

## Quick start

```bash
cp .env.example .env
# edit .env — set tokens, TLS paths, vault root

make build
./bin/vectovm-mapi
```

Swagger UI (no mTLS required):

```
https://localhost:8443/swagger/index.html
```

## Configuration

Copy `.env.example` to `.env`. Main variables:

| Variable | Description |
|----------|-------------|
| `HTTP_SERVER_PORT` | Listen address (e.g. `:8443`) |
| `HTTP_SERVER_TLS_*` | Server cert, key, and client CA for mTLS |
| `MAPI_BEARER_TOKEN` | Bearer token for `/core/*` endpoints |
| `MAPI_VAULT_ROOT` | Root directory for mapi-vault secrets |
| `DATANODE_WORKERS` | Background worker count (default `4`) |
| `DATANODE_QUEUE_SIZE` | Max queued jobs (default `256`) |
| `DATANODE_SSH_*` | SSH dial timeout, keepalive, retry attempts |

See `.env.example` for the full list.

## Authentication

Protected routes under `/core/*` require **both**:

1. **Mutual TLS** — a client certificate signed by the configured CA (`HTTP_SERVER_TLS_CLIENT_CA_FILE`).
2. **Bearer token** — header `Authorization: Bearer <MAPI_BEARER_TOKEN>`.

Public routes (`/healthz`, `/readyz`, `/swagger/*`) do not require authentication.

### Example: create datanode

```bash
curl -X POST https://localhost:8443/core/datanode/create \
  --cert client.crt --key client.key --cacert ca.crt \
  -H "Authorization: Bearer ${MAPI_BEARER_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "primary-datanode",
    "host": "10.0.0.5",
    "port": 22,
    "user": "root",
    "password": "secret"
  }'
```

Response (`202 Accepted`):

```json
{
  "job_id": "a1b2c3d4e5f6789012345678abcdef01",
  "status": "pending",
  "message": "datanode provisioning accepted"
}
```

Poll status:

```bash
curl https://localhost:8443/core/datanode/jobs/{job_id} \
  --cert client.crt --key client.key --cacert ca.crt \
  -H "Authorization: Bearer ${MAPI_BEARER_TOKEN}"
```

## API reference

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/healthz` | — | Liveness probe |
| `GET` | `/readyz` | — | Readiness probe (mapi-vault writable) |
| `GET` | `/swagger/index.html` | — | Swagger UI |
| `POST` | `/core/datanode/create` | mTLS + Bearer | Enqueue datanode provisioning |
| `POST` | `/core/datanode/vault/deploy` | mTLS + Bearer | Enqueue Vault deployment |
| `GET` | `/core/datanode/jobs/:id` | mTLS + Bearer | Get job status |

### Job statuses

| Status | Meaning |
|--------|---------|
| `pending` | Queued, not started yet |
| `running` | Worker is executing SSH commands |
| `succeeded` | Completed successfully |
| `failed` | Finished with error (see `error` field) |

### mapi-vault layout

```
{MAPI_VAULT_ROOT}/
  {user_id}/
    datanodes/
      {datanode_name}/
        ssh                 # {"host","port","user","password"}
        vault-root-token    # {"token":"..."}
```

## Swagger / OpenAPI

Interactive docs are served at `/swagger/index.html`.

Regenerate specs after changing handler annotations:

```bash
make swagger
```

Generated artifacts:

- `api/docs/swagger.json`
- `api/docs/swagger.yaml`
- `api/docs/docs.go`

## High availability

- **Async job queue** — HTTP handlers return immediately; SSH work runs in a worker pool.
- **Backpressure** — returns `503` when the queue is full.
- **Health probes** — use `/healthz` for liveness and `/readyz` for readiness before sending traffic.
- **Graceful shutdown** — powered by [go-starter](https://github.com/overiss/go-starter).
- **Horizontal scaling** — run multiple instances behind a load balancer with a **shared** `MAPI_VAULT_ROOT` (NFS/EFS). Job status is in-memory per instance today; use sticky sessions or a shared job store for multi-replica status polling.

## Development

```bash
make tidy      # go mod tidy
make vendor    # go mod vendor
make swagger   # regenerate OpenAPI
make build     # build binary to bin/vectovm-mapi
make run       # build and run
```

### Project layout

```
cmd/vectovm-mapi/     # entrypoint
internal/
  app/                # wiring, routes
  client/ssh/         # SSH client
  client/vault/       # mapi-vault client
  job/                # in-memory job registry
  server/http/        # Gin HTTP server and handlers
  service/datanode/   # business logic + worker pool
  vars/ssh.go         # remote shell scripts
api/docs/             # generated Swagger
```

## License

Proprietary — VectoVM / Overiss.
