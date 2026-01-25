# Flows Service

Flows is the CI/CD workflow management service for the Plate platform. It provides pipeline management, workflow orchestration, and deployment automation capabilities.

## Features

- **Pipeline Management**: Create, configure, and manage CI/CD pipelines
- **Workflow Orchestration**: Define and execute multi-step workflows
- **Deployment Automation**: Automate deployments across environments
- **Provider Integration**: Support for GitHub Actions, GitLab CI, Jenkins, and ArgoCD
- **Run History**: Track and manage workflow execution history

## API Endpoints

### Pipelines
- `GET /api/v1/pipelines` - List all pipelines
- `POST /api/v1/pipelines` - Create a new pipeline
- `GET /api/v1/pipelines/{id}` - Get pipeline details
- `PUT /api/v1/pipelines/{id}` - Update a pipeline
- `DELETE /api/v1/pipelines/{id}` - Delete a pipeline

### Workflows
- `GET /api/v1/workflows` - List all workflows
- `POST /api/v1/workflows` - Create a new workflow
- `GET /api/v1/workflows/{id}` - Get workflow details
- `POST /api/v1/workflows/{id}/run` - Trigger a workflow run

### Runs
- `GET /api/v1/runs` - List workflow runs
- `GET /api/v1/runs/{id}` - Get run details
- `POST /api/v1/runs/{id}/cancel` - Cancel a running workflow

## Configuration

The service uses a `config.yaml` file for configuration:

```yaml
server:
  port: 8086
  host: "0.0.0.0"

providers:
  github_actions:
    enabled: true
  argocd:
    enabled: true
    server_url: ""
    auth_token: ""

workflows:
  max_concurrent_runs: 10
  default_timeout_minutes: 60
```

## Running Locally

```bash
# Build the service
go build -o flows

# Run the service
./flows serve
```

## Docker

```bash
# Build the image
docker build -t plate-flows .

# Run the container
docker run -p 8086:8086 plate-flows
```

## Development

```bash
# Run in development mode
go run main.go serve --port 8086
```
