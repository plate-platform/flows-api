# Flows API - Build Pipeline Integration

Flows API manages the build pipeline: VCS integration → kpack builds → container images.

## Quick Start

### 1. Install Harbor Registry

```bash
cd /Users/bramha/development/workspace/plate-platform/bootstrap-plate/harbor
./install-harbor.sh
```

### 2. Configure Docker for Harbor

Add to `/etc/hosts`:
```
127.0.0.1 harbor.local
```

Add to Docker `daemon.json`:
```json
{
  "insecure-registries": ["harbor.local:30002"]
}
```

### 3. Create kpack Secret

```bash
kubectl create secret docker-registry harbor-registry-creds \
  --docker-server=harbor.local:30002 \
  --docker-username=admin \
  --docker-password=Harbor12345 \
  --namespace=kpack

kubectl patch serviceaccount kpack -n kpack \
  -p '{"secrets":[{"name":"harbor-registry-creds"}],"imagePullSecrets":[{"name":"harbor-registry-creds"}]}'
```

### 4. Start Flows API

```bash
cd /Users/bramha/development/workspace/plate-platform/apis/flows
export GITHUB_TOKEN=your_github_token_here
export KPACK_NAMESPACE=kpack
./flows-service serve --port 8086
```

## API Flow

### 1. Connect GitHub

```bash
POST /api/v1/vcs-providers
{
  "name": "github-main",
  "type": "github",
  "access_token": "ghp_xxx..."
}
```

### 2. Browse Repositories

```bash
GET /api/v1/repositories/browse?provider_id=1
```

### 3. Import Repository

```bash
POST /api/v1/repositories
{
  "provider_id": 1,
  "full_name": "owner/repo"
}
```

### 4. Create Build

```bash
POST /api/v1/builds
{
  "repository_id": 1,
  "name": "my-app-build",
  "image_tag": "harbor.local:30002/library/my-app:latest",
  "branch": "main",
  "builder_name": "default"
}
```

### 5. Check Build Status

```bash
GET /api/v1/builds/1
```

### 6. List Available Apps (for Workloads)

```bash
GET /api/v1/available-apps
```

## Environment Variables

- `DATABASE_PATH`: SQLite database path (default: `flows.db`)
- `KPACK_NAMESPACE`: Kubernetes namespace for kpack (default: `kpack`)
- `GITHUB_TOKEN`: Default GitHub token (optional, can be per-provider)

## Integration with Workloads

Workloads can query available apps:

```bash
# From Workloads API
curl http://localhost:8086/api/v1/available-apps

# Returns apps ready for deployment with image tags
```

## Database Schema

- `vcs_providers`: GitHub/Bitbucket connections
- `repositories`: Imported source repositories
- `builds`: kpack Image configurations
- `build_runs`: Individual build executions
- `image_registries`: Container registry configs

## Next Steps

1. Start Flows API
2. Connect GitHub account
3. Import a repository
4. Create a build configuration
5. Wait for kpack to build the image
6. Deploy from Workloads UI using the built image
