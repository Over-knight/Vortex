# Vortex - AWS-Like Cloud Platform on Kubernetes

A cloud infrastructure management platform built on Kubernetes. Provision, manage, and scale cloud resources via REST APIs — inspired by AWS, running on your own infrastructure.
You can checkout the Roadmap: https://docs.google.com/spreadsheets/d/1LBvNUcSjMEJ_dmiHMgr0JmpSTF5JPz7pWGYqtfKusIs/edit?usp=sharing

---

## About

**Vortex** abstracts Kubernetes complexity behind a simple REST API. Users describe what they want (a Postgres database, a Redis cache, a compute instance), and Vortex provisions it automatically inside a Kubernetes cluster — no YAML required.

**Core Philosophy:**
- Users see a cloud platform, not Kubernetes
- Infrastructure is provisioned dynamically on demand
- Each project is isolated in its own K8s namespace
- Credentials auto-generated and securely stored per resource

---

## How It Works (in Plain English)

New to Kubernetes or cloud platforms? Start here.

Think of Vortex as **your own mini-AWS**. On AWS you click a button or send a request saying *"I want a Postgres database"*, and a few minutes later you have one. You never see the servers behind it. Vortex does the same thing on your own Kubernetes cluster.

### The idea in one sentence

A user says:

> **"I want a Postgres database, medium size."**

Vortex turns that one sentence into everything Kubernetes needs to run the database, and hands back an address, a username and a password.

### What that sentence looks like as a request

```bash
POST /v1/projects/<project_id>/resources/databases
Authorization: Bearer <token>
{ "name": "prod-db", "engine": "postgres", "size": "db.medium" }
```

### What Vortex does behind the scenes

| Step | What the user sees | What Vortex does in Kubernetes |
|---|---|---|
| 1 | Nothing yet | Creates a private area for the project: namespace `vortex-project-<projectID>` |
| 2 | Nothing yet | Generates a random password and stores it in a **Secret** |
| 3 | Nothing yet | Creates a **StatefulSet**, which starts Postgres with its own permanent disk |
| 4 | Nothing yet | Creates a **LoadBalancer Service**, so the database can be reached from outside the cluster |
| 5 | `"status": "provisioning"` plus the password | Returns immediately while Kubernetes starts everything |
| 6 | `"status": "running"`, `"endpoint": "203.0.113.5:5432"` | The database is up and has an external address |

The user then connects with any Postgres client (e.g. `psql -h 203.0.113.5 -U vortex`). They never write YAML, and they never need to know Kubernetes exists.

The same pattern applies to the other resources:

| The user says… | Vortex creates… |
|---|---|
| "I want a Postgres database, medium size" | StatefulSet + disk + Secret + LoadBalancer |
| "I want a Redis cache" | Deployment + Service |
| "I want to run my container" | Deployment |

### The two services, in plain terms

- **Auth Service (the receptionist):** handles sign-up and login, organizations, projects and API keys. When you log in, it gives you a **token**, a digital pass you attach to later requests to prove who you are.
- **Infrastructure API (the builder):** receives requests like "I want a Postgres database" and builds them inside Kubernetes.

### Key terms

| Term | Plain meaning |
|---|---|
| **API** | The list of requests a server understands, like a restaurant menu |
| **Docker image / container** | A program packed with everything it needs / a running copy of that package |
| **Kubernetes (K8s)** | A system that runs containers, restarts them when they crash, and connects them |
| **Cluster / Node** | The whole Kubernetes system / one machine in it |
| **Pod** | One running container (or a small group) in Kubernetes |
| **Deployment** | "Keep N copies of this running." Copies are interchangeable and have no permanent disk (used for caches and compute) |
| **StatefulSet** | Like a Deployment, but each copy keeps a fixed name and its own permanent disk (used for databases) |
| **Service** | A stable address for reaching pods |
| **LoadBalancer** | A Service that gets an address reachable from outside the cluster |
| **Namespace** | A separate, isolated area inside the cluster (Vortex uses one per project) |
| **Secret** | Kubernetes' safe storage for passwords |
| **Kind** | Runs a full Kubernetes cluster inside Docker on your laptop, for development |
| **JWT / API key** | Digital passes proving who you are: short-lived after login / long-lived for scripts |

> **Two different Postgres databases:** the *platform* Postgres (in the `vortex` namespace) stores Vortex's own data: users, orgs, projects and API keys. The Postgres databases Vortex creates *for users* live in their own `vortex-project-*` namespaces.

---

## Services

| Service | Port | Purpose |
|---|---|---|
| `auth-service` | 8081 | Auth, org/project management, API keys |
| `infrastructure-api` | 8080 | Resource provisioning (databases, caches, compute) |

---

## Architecture

```
┌──────────────────────────────────────────────────────────────┐
│  Client (REST API calls)                                     │
└──────────┬───────────────────────────────────────────────────┘
           │
     ┌─────┴──────┐
     │            │
     ▼            ▼
┌─────────────┐  ┌─────────────────────────┐
│ Auth Service│  │  Infrastructure API     │
│ :8081       │  │  :8080                  │
│             │  │                         │
│ - Register  │  │ - Databases (CRUD+list) │
│ - Login     │  │ - Caches    (CRUD+list) │
│ - API Keys  │  │ - Compute   (CRUD+list) │
│ - Orgs      │  │                         │
│ - Projects  │  │  Validates project_id   │
└──────┬──────┘  └───────────┬─────────────┘
       │                     │
       │ PostgreSQL           │ client-go (K8s API)
       ▼                     ▼
┌─────────────┐  ┌─────────────────────────────────────────────┐
│  Platform   │  │  Kubernetes Cluster (Kind v1.35.0)          │
│  Database   │  │                                             │
│  (users,    │  │  vortex-project-{projectID}/                │
│  orgs,      │  │  ├── db-{id}-secret                         │
│  projects,  │  │  ├── db-{id}  (StatefulSet)                 │
│  api_keys)  │  │  ├── db-{id}  (LoadBalancer Service)        │
└─────────────┘  │  ├── cache-{id} (Deployment)               │
                 │  └── comp-{id}  (Deployment)                │
                 └─────────────────────────────────────────────┘
```

---

## Project Structure

```
Vortex/
├── k8s/
│   ├── api-deployment.yaml        # Infrastructure API + RBAC
│   ├── postgres/                  # Platform DB (auth-service state)
│   ├── redis/                     # Platform cache
│   ├── auth-service/              # Auth service deployment
│   └── api-gateway/               # API gateway (planned)
│
└── services/
    ├── auth-service/              # Authentication & identity service
    │   ├── main.go
    │   ├── Dockerfile
    │   └── internal/
    │       ├── config/            # Env config
    │       ├── db/                # PostgreSQL connection + migrations
    │       ├── handlers/          # auth.go, projects.go, apikeys.go
    │       ├── middleware/        # JWT + API key validation
    │       └── models/            # User, Org, Project, APIKey types
    │
    └── infrastructure-api/        # Resource provisioning service
        ├── main.go
        ├── Dockerfile
        └── internal/
            ├── vortexkube/        # K8s client
            ├── handlers/          # database.go, cache.go, compute.go
            └── models/            # Request/response types
```

---

## API Reference

### Auth Service (`POST :8081`)

**Public:**
```
POST /v1/auth/register     { email, password, org_name }  → JWT + user
POST /v1/auth/login        { email, password }            → JWT + user
```

**Protected** (`Authorization: Bearer <token>` or `Authorization: ApiKey vrtx_<key>`):
```
POST   /v1/orgs/:org_id/projects              → Create project
GET    /v1/orgs/:org_id/projects              → List projects
GET    /v1/orgs/:org_id/projects/:project_id  → Get project
DELETE /v1/orgs/:org_id/projects/:project_id  → Delete project
GET    /v1/projects/:project_id               → Get project by ID (used for access checks)

POST   /v1/users/api-keys                     → Create API key (returned once)
GET    /v1/users/api-keys                     → List API keys
DELETE /v1/users/api-keys/:key_id             → Revoke API key
```

### Infrastructure API (`POST :8080`)

Every endpoint except `/health` needs the same `Authorization` header as the auth service, and the project must belong to your organization.

```
POST   /v1/projects/:project_id/resources/databases             → Provision database
GET    /v1/projects/:project_id/resources/databases             → List databases
GET    /v1/projects/:project_id/resources/databases/:id         → Get status
DELETE /v1/projects/:project_id/resources/databases/:id         → Delete

POST   /v1/projects/:project_id/resources/caches                → Provision cache
GET    /v1/projects/:project_id/resources/caches                → List caches
GET    /v1/projects/:project_id/resources/caches/:id            → Get status
DELETE /v1/projects/:project_id/resources/caches/:id            → Delete

POST   /v1/projects/:project_id/resources/compute               → Provision compute
GET    /v1/projects/:project_id/resources/compute               → List compute
GET    /v1/projects/:project_id/resources/compute/:id           → Get status
DELETE /v1/projects/:project_id/resources/compute/:id           → Delete
```

---

## Run It Locally

This runs all of Vortex on your own machine inside a Kind cluster. The first run downloads several large images, so it can take a while on a slow connection. Run every command from the project root.

### 1. Install the tools

You need [Docker](https://www.docker.com/products/docker-desktop/), Kind, kubectl, cloud-provider-kind, `jq` and `psql`. On macOS with Homebrew, after installing Docker Desktop:

```bash
brew install kind kubectl cloud-provider-kind jq libpq
brew link --force libpq
```

Go 1.25+ is only needed to work on the code, because the services are built inside Docker.

Start Docker and check that `docker version` shows a **Server** section before continuing.

### 2. Create the cluster

```bash
kind create cluster --config kind-config.yaml
kubectl create namespace vortex
```

### 3. Deploy the platform database and cache

```bash
kubectl apply -f k8s/secrets.yaml -f k8s/postgres/service.yaml -f k8s/postgres/statefulset.yaml -f k8s/redis/
kubectl rollout status statefulset/postgres -n vortex
```

### 4. Build the services and load them into the cluster

```bash
docker build -t vortex-auth:latest services/auth-service
docker build -t vortex-api:latest services/infrastructure-api
kind load docker-image vortex-auth:latest vortex-api:latest --name vortex
```

### 5. Deploy the services

```bash
kubectl apply -f k8s/auth-service/ -f k8s/api-deployment.yaml
kubectl rollout status deployment/auth-service -n vortex
kubectl rollout status deployment/infrastructure-api -n vortex
```

### 6. Open the connections

Run each of these in its own terminal and leave it running:

```bash
kubectl port-forward -n vortex svc/auth-service 8081:8081
```
```bash
kubectl port-forward -n vortex svc/infrastructure-api 8080:8080
```
```bash
sudo cloud-provider-kind   # gives databases an external address
```

Check that both services answer with `{"status":"ok"}`:

```bash
curl http://localhost:8081/health
curl http://localhost:8080/health
```

Now follow the [Usage Example](#usage-example) to create your first database.

### After changing code

Rebuild and reload the image, then restart the service. For example, for the infrastructure API:

```bash
docker build -t vortex-api:latest services/infrastructure-api
kind load docker-image vortex-api:latest --name vortex
kubectl rollout restart deployment/infrastructure-api -n vortex
```

Restart its port-forward afterwards, because it stays attached to the old pod.

### Troubleshooting

| Problem | Likely cause |
|---|---|
| `failed to connect to the docker API` | Docker isn't running |
| `endpoint` stays `pending` | `cloud-provider-kind` isn't running, or is still downloading its proxy image |
| `401` from the infrastructure API | Token missing or expired (tokens last 15 minutes), so log in again |
| `404 project not found` | The project doesn't exist or belongs to another organization |
| `503 auth service unavailable` | Check `kubectl logs -n vortex deploy/auth-service` |

### Clean up

This deletes the cluster **and all data in it**:

```bash
kind delete cluster --name vortex
```

> The passwords and JWT secret in `k8s/` are for local development only. Replace them before deploying anywhere shared.

---

## Usage Example

### 1. Register and get a token
```bash
curl -X POST http://localhost:8081/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"dev@acme.com","password":"secret123","org_name":"Acme Corp"}'

# Response:
# { "access_token": "eyJ...", "expires_in": 900, "user": { "org_id": "<org_id>", ... } }
```

### 2. Create a project
```bash
curl -X POST http://localhost:8081/v1/orgs/<org_id>/projects \
  -H "Authorization: Bearer eyJ..." \
  -H "Content-Type: application/json" \
  -d '{"name":"production","region":"us-east-1"}'

# Response: { "id": "<project_id>", "name": "production", ... }
```

### 3. Provision a database (like RDS)
```bash
curl -X POST http://localhost:8080/v1/projects/<project_id>/resources/databases \
  -H "Authorization: Bearer eyJ..." \
  -H "Content-Type: application/json" \
  -d '{
    "name": "prod-db",
    "engine": "postgres",
    "version": "16",
    "size": "db.medium",
    "config": { "storage_gb": 20 }
  }'

# Response:
# {
#   "id": "db-f8a2c5d1",
#   "engine": "postgres",
#   "status": "provisioning",
#   "endpoint": "pending",
#   "username": "vortex",
#   "password": "7f8a9c2d...",
#   "created_at": "2026-04-23T..."
# }
```

### 4. Poll until running
```bash
curl http://localhost:8080/v1/projects/<project_id>/resources/databases/db-f8a2c5d1 \
  -H "Authorization: Bearer eyJ..."

# Once the LoadBalancer IP is assigned:
# { "status": "running", "endpoint": "203.0.113.5:5432", ... }
```

---

## Database Instance Sizes

| Size | CPU Request | CPU Limit | Memory Request | Memory Limit |
|---|---|---|---|---|
| `db.small` | 100m | 500m | 256Mi | 512Mi |
| `db.medium` | 250m | 1000m | 512Mi | 1Gi |
| `db.large` | 500m | 2000m | 1Gi | 2Gi |

## Supported Engines

| Engine | Versions | Port |
|---|---|---|
| `postgres` | 14, 15, 16 (default) | 5432 |
| `mysql` | 8.0 (default), 8.4 | 3306 |

---

## Development Status

| Feature | Status |
|---|---|
| Kind cluster | Done |
| Infrastructure API (DB, Cache, Compute) | Done |
| Engine/version/size selection | Done |
| External LoadBalancer endpoints | Done |
| List endpoints for all resource types | Done |
| Auth service (JWT + API keys) | Done |
| Org & project management | Done |
| Platform PostgreSQL schema (auto-migrated) | Done |
| Auth middleware for infrastructure-api | Done |
| Storage buckets (MinIO/S3) | Planned |
| Networking (VPC/subnet/firewall) | Planned |
| Serverless functions | Planned |
| Metrics & billing | Planned |

---

## Build

```bash
# Auth service
cd services/auth-service
go mod tidy && go build -o auth-service

# Infrastructure API
cd services/infrastructure-api
go mod tidy && go build -o infrastructure-api
```

## Environment Variables

| Variable | Service | Default | Description |
|---|---|---|---|
| `DATABASE_URL` | auth | `postgres://vortex:vortex@localhost:5432/vortex` | Platform DB connection |
| `JWT_SECRET` | auth | `change-me-in-production` | JWT signing secret |
| `PORT` | auth | `8081` | HTTP port |
| `AUTH_SERVICE_URL` | infrastructure | `http://localhost:8081` | Auth service used to check tokens and project access |

---

**Built as a cloud platform from scratch on Kubernetes.**
