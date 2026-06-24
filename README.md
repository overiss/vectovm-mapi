# vectovm-mapi

Internal management API (**upstream**) for the VectoVM platform. Called only by the public API service over HTTPS. Provisions user **datanodes** over SSH, stores secrets in **mapi-vault**, persists job statuses in **Cassandra**, and deploys HashiCorp Vault as a native **systemd** service on user VMs.

## Architecture

```
                    ┌─────────────────┐
  VectoVM API       │  vectovm-mapi   │
  (TLS + Bearer) ──►│  HTTP API       │
                    └────────┬────────┘
                             │
         ┌───────────────────┼───────────────────┐
         ▼                   ▼                   ▼
   mapi-vault          Cassandra            SSH (datanode)
   (secrets)           (job statuses)       provisioning
```

| Component | Role |
|-----------|------|
| **vectovm-mapi** | Upstream HTTP API; validates TLS + Bearer token; starts async jobs in goroutines |
| **mapi-vault** | Filesystem-backed secret store (`{user_id}/datanodes/{name}/…`) |
| **Cassandra** | Durable store for provisioning job lifecycle (`pending` → `running` → `succeeded`/`failed`) |
| **vectovm-datanode** | User VM; receives SSH commands to prepare the host and run Vault |

### Provisioning flow

1. **Create datanode** — SSH connectivity check, install minimal prerequisites (`curl`, `unzip`), store SSH credentials in mapi-vault.
2. **Deploy Vault** — Install HashiCorp Vault binary, configure `vectovm-vault` systemd unit, start the service, persist the generated root token in mapi-vault.

Long-running operations are **asynchronous**: the handler returns `202 Accepted` with a `job_id` immediately and runs SSH work in a background goroutine. Poll job status in Cassandra until `succeeded` or `failed`.

Live datanode/Vault state (host info, `systemctl` status, journal logs) is fetched on demand over SSH via `/core/datanode/runtime`.

## Requirements

- Go **1.26+**
- TLS server certificate and key
- Writable directory for mapi-vault (`MAPI_VAULT_ROOT`)
- Cassandra cluster (`CASSANDRA_HOSTS`)
- Network access from mapi to user datanode VMs on SSH (default port 22)

## Quick start

```bash
cp .env.example .env
# edit .env — set tokens, TLS paths, vault root, cassandra hosts

make build
./bin/vectovm-mapi
```

Swagger UI (no auth required):

```
https://localhost:8443/swagger/index.html
```

## Configuration

Copy `.env.example` to `.env`. Main variables:

| Variable | Description |
|----------|-------------|
| `HTTP_SERVER_PORT` | Listen address (e.g. `:8443`) |
| `HTTP_SERVER_TLS_*` | Server certificate and key for HTTPS |
| `MAPI_BEARER_TOKEN` | Bearer token for `/core/*` endpoints |
| `MAPI_VAULT_ROOT` | Root directory for mapi-vault secrets |
| `CASSANDRA_HOSTS` | Comma-separated Cassandra contact points |
| `CASSANDRA_KEYSPACE` | Keyspace for job table (default `mapi`) |
| `DATANODE_MAX_CONCURRENT_JOBS` | Max parallel provisioning goroutines (default `64`) |
| `DATANODE_VAULT_LOG_LINES` | Journal lines returned by `/core/datanode/runtime` (default `100`) |
| `DATANODE_SSH_*` | SSH dial timeout, keepalive, retry attempts |

See `.env.example` for the full list.

## Authentication

Protected routes under `/core/*` require **both**:

1. **HTTPS** — requests must arrive over TLS.
2. **Bearer token** — header `Authorization: Bearer <MAPI_BEARER_TOKEN>`.

Public routes (`/healthz`, `/readyz`, `/swagger/*`) do not require authentication.

### Example: create datanode

```bash
curl -X POST https://localhost:8443/core/datanode/create \
  --cacert ca.crt \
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
  --cacert ca.crt \
  -H "Authorization: Bearer ${MAPI_BEARER_TOKEN}"
```

Runtime info (SSH):

```bash
curl "https://localhost:8443/core/datanode/runtime?user_id=550e8400-e29b-41d4-a716-446655440000&datanode_name=primary-datanode" \
  --cacert ca.crt \
  -H "Authorization: Bearer ${MAPI_BEARER_TOKEN}"
```

## API reference

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/healthz` | — | Liveness probe |
| `GET` | `/readyz` | — | Readiness probe (mapi-vault + Cassandra) |
| `GET` | `/swagger/index.html` | — | Swagger UI |
| `POST` | `/core/datanode/create` | TLS + Bearer | Start async datanode provisioning |
| `POST` | `/core/datanode/vault/deploy` | TLS + Bearer | Start async Vault deployment |
| `GET` | `/core/datanode/jobs/:id` | TLS + Bearer | Get job status from Cassandra |
| `GET` | `/core/datanode/runtime` | TLS + Bearer | Live datanode/Vault info over SSH |

### Job statuses

| Status | Meaning |
|--------|---------|
| `pending` | Accepted, goroutine not started yet |
| `running` | SSH provisioning in progress |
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

### Cassandra schema

On startup the service creates (if missing):

- keyspace `mapi` (configurable via `CASSANDRA_KEYSPACE`)
- table `jobs` with columns: `id`, `type`, `status`, `error`, `created_at`, `finished_at`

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

- **Async goroutines** — HTTP handlers return immediately; SSH work runs in background goroutines with a concurrency limit.
- **Backpressure** — returns `503` when `DATANODE_MAX_CONCURRENT_JOBS` is reached.
- **Health probes** — use `/healthz` for liveness and `/readyz` for readiness before sending traffic.
- **Graceful shutdown** — powered by [go-starter](https://github.com/overiss/go-starter).
- **Horizontal scaling** — run multiple instances behind a load balancer with shared `MAPI_VAULT_ROOT` (NFS/EFS) and shared Cassandra. Job status polling works across replicas.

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
  client/cassandra/   # Cassandra client + schema bootstrap
  client/ssh/         # SSH client
  client/vault/       # mapi-vault client
  job/                # job model + Cassandra store
  server/http/        # Gin HTTP server and handlers
  service/datanode/   # business logic + async jobs
  vars/ssh.go         # remote shell scripts
api/docs/             # generated Swagger
```

## License

Proprietary — VectoVM / Overiss.
