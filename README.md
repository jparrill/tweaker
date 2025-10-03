# Tweaker

A Go CLI tool for modifying Kubernetes deployments, allowing you to add environment variables and configure resource limits/requests.

## Installation

```bash
# Build from source
go build -o tweaker cmd/tweaker/main.go
```

## Usage

### `env` Command - Manage Environment Variables

Add, modify, or remove environment variables in one or more deployments.

```bash
# Add a single environment variable to a deployment
tweaker env -d my-app -e "API_KEY=secret123"

# Add multiple environment variables to multiple deployments
tweaker env -d app1,app2 -e "API_KEY=secret123" -e "DEBUG=true" -e "LOG_LEVEL=info"

# Force update existing variables
tweaker env -d my-app -e "API_KEY=newsecret123" --override

# Remove specific environment variables
tweaker env -d my-app -e "API_KEY" -e "DEBUG" --remove

# Specify namespace and kubeconfig
tweaker env -n production -k ~/.kube/config -d my-app -e "ENV=prod"

# Use multiple deployment flags
tweaker env -d app1 -d app2 -d app3 -e "SHARED_CONFIG=value"
```

#### `env` command parameters:
- `-d, --deployment`: Deployment names (comma-separated or multiple flags)
- `-e, --env`: Environment variables in KEY=VALUE format (for add/modify) or KEY (for removal)
- `-o, --override`: Force update of existing variables
- `-r, --remove`: Remove specified variables
- `-a, --all-containers`: Apply changes to all containers in the deployment
- `-n, --namespace`: Kubernetes namespace (default: "default")
- `-k, --kubeconfig`: Path to kubeconfig file

### `resources` Command - Manage Limits and Requests

Configure, update, or remove CPU and memory limits and requests for one or more deployments.

```bash
# Configure limits and requests for a deployment
tweaker resources -d my-app --cpu-limit="500m" --memory-limit="512Mi" --cpu-request="100m" --memory-request="128Mi"

# Configure only limits for multiple deployments
tweaker resources -d app1,app2 --cpu-limit="1" --memory-limit="1Gi"

# Force update existing resources
tweaker resources -d my-app --cpu-limit="2" --memory-limit="2Gi" --override

# Remove specific limits
tweaker resources -d my-app --cpu-limit --memory-limit --remove

# Remove only requests
tweaker resources -d my-app --cpu-request --memory-request --remove

# Apply to all containers in deployment
tweaker resources -d my-app --cpu-limit="500m" --all-containers

# Specify container name and namespace
tweaker resources -n production -d my-app -c worker --cpu-limit="2" --memory-limit="2Gi"

# Configure only requests
tweaker resources -d my-app --cpu-request="200m" --memory-request="256Mi"
```

#### `resources` command parameters:
- `-d, --deployment`: Deployment names (comma-separated or multiple flags)
- `-c, --container`: Container name (defaults to first container)
- `--cpu-limit`: CPU limit (e.g., "500m", "1", "2")
- `--memory-limit`: Memory limit (e.g., "512Mi", "1Gi", "2Gi")
- `--cpu-request`: CPU request (e.g., "100m", "500m")
- `--memory-request`: Memory request (e.g., "128Mi", "512Mi")
- `-o, --override`: Force update of existing resources
- `-r, --remove`: Remove specified resources
- `-a, --all-containers`: Apply changes to all containers in the deployment
- `-n, --namespace`: Kubernetes namespace (default: "default")
- `-k, --kubeconfig`: Path to kubeconfig file

**Note**: The `-c, --container` and `-a, --all-containers` flags are mutually exclusive.

## Advanced Examples

### Complete Application Configuration

```bash
# 1. Add configuration environment variables
tweaker env -n production -d web-app \
  -e "DATABASE_URL=postgres://..." \
  -e "REDIS_URL=redis://..." \
  -e "LOG_LEVEL=info" \
  -e "ENV=production"

# 2. Configure resources for performance optimization
tweaker resources -n production -d web-app \
  --cpu-limit="1" \
  --memory-limit="1Gi" \
  --cpu-request="200m" \
  --memory-request="256Mi"
```

### Change Management and Updates

```bash
# Update existing environment variable (requires --override)
tweaker env -d web-app -e "LOG_LEVEL=debug" --override

# Remove unnecessary environment variables
tweaker env -d web-app -e "OLD_CONFIG" -e "DEPRECATED_VAR" --remove

# Update existing resources
tweaker resources -d web-app --cpu-limit="2" --memory-limit="2Gi" --override

# Remove specific limits (keep requests)
tweaker resources -d web-app --cpu-limit --memory-limit --remove
```

### Multiple Services Configuration

```bash
# Configure shared environment variables for microservices
tweaker env -d user-service,order-service,payment-service \
  -e "SHARED_SECRET=abc123" \
  -e "LOG_LEVEL=debug" \
  -e "TRACE_ENABLED=true"

# Configure different resources per service
tweaker resources -d user-service --cpu-limit="500m" --memory-limit="512Mi"
tweaker resources -d order-service --cpu-limit="1" --memory-limit="1Gi"
tweaker resources -d payment-service --cpu-limit="2" --memory-limit="2Gi"

# Remove debug configuration from all services
tweaker env -d user-service,order-service,payment-service \
  -e "TRACE_ENABLED" --remove
```

### Multiple Container Management

```bash
# Apply configuration to all containers in a deployment
tweaker env -d multi-container-app -e "SHARED_CONFIG=value" --all-containers

# Configure resources for all containers
tweaker resources -d multi-container-app \
  --cpu-limit="500m" \
  --memory-limit="512Mi" \
  --all-containers

# If a container already has the variable, a warning will appear
tweaker env -d multi-container-app -e "EXISTING_VAR=newvalue" --all-containers
# ⚠️ Warning: Environment variable 'EXISTING_VAR' already exists in container 'web'. Skipping. Use --override to update it.

# Force update in all containers
tweaker env -d multi-container-app -e "EXISTING_VAR=newvalue" --all-containers --override
```

### Specific Container

```bash
# If the deployment has multiple containers
tweaker resources -d my-app -c worker-container \
  --cpu-limit="2" \
  --memory-limit="4Gi" \
  --cpu-request="500m" \
  --memory-request="1Gi"

# Remove limits only from worker container
tweaker resources -d my-app -c worker-container \
  --cpu-limit --memory-limit --remove
```

### Common Workflows

```bash
# Configuration migration
# 1. Add new variable
tweaker env -d api-service -e "NEW_API_ENDPOINT=https://api.v2.com"

# 2. Update application to use both

# 3. Force update when ready
tweaker env -d api-service -e "API_ENDPOINT=https://api.v2.com" --override

# 4. Remove old variable
tweaker env -d api-service -e "OLD_API_ENDPOINT" --remove

# Resource scaling
# 1. Increase limits
tweaker resources -d app --cpu-limit="2" --memory-limit="2Gi" --override

# 2. Monitor performance

# 3. Adjust requests if needed
tweaker resources -d app --cpu-request="500m" --memory-request="512Mi" --override
```

## Resource Formats

### CPU
- `100m` = 0.1 CPU cores
- `500m` = 0.5 CPU cores
- `1` = 1 CPU core
- `2` = 2 CPU cores

### Memory
- `128Mi` = 128 Mebibytes
- `512Mi` = 512 Mebibytes
- `1Gi` = 1 Gibibyte
- `2Gi` = 2 Gibibytes

## Kubeconfig Configuration

**REQUIRED**: The CLI requires explicit Kubernetes configuration for CI/CD compatibility.

Configuration is resolved in the following priority order:

1. **`-k/--kubeconfig` flag** (highest priority)
   ```bash
   tweaker env -k /path/to/kubeconfig -d my-app -e "VAR=value"
   ```

2. **`KUBECONFIG` environment variable**
   ```bash
   export KUBECONFIG=/path/to/kubeconfig
   tweaker env -d my-app -e "VAR=value"
   ```

**Note**: Unlike kubectl, tweaker does NOT fall back to `~/.kube/config` or in-cluster config to ensure explicit configuration in CI/CD environments.

## Validations

The CLI includes validations for:

- Valid deployment names (RFC 1123)
- Valid namespace names
- Valid environment variable names
- Valid resource formats
- Warnings for dangerous environment variables (PATH, HOME, etc.)
- Warnings for reserved system namespaces

## Project Structure

```
tweaker/
├── cmd/tweaker/          # Application entry point
├── internal/commands/    # CLI commands (env, resources)
├── pkg/kubernetes/       # Kubernetes client
├── pkg/utils/           # Utilities and validations
└── go.mod               # Module dependencies
```

## Development

```bash
# Run from source
go run cmd/tweaker/main.go env --help
go run cmd/tweaker/main.go resources --help

# Build
go build -o tweaker cmd/tweaker/main.go

# Install globally
go install cmd/tweaker/main.go

# Run tests
make test                # Unit tests
make test-integration    # Integration tests (requires Kind cluster)
make integration-workflow # Full setup + integration tests

# Setup development environment
make setup-kind          # Create Kind cluster for testing
make cleanup-kind        # Remove Kind cluster
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes with signed commits (`git commit -s -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [Cobra](https://github.com/spf13/cobra) for CLI framework
- Uses [client-go](https://github.com/kubernetes/client-go) for Kubernetes integration
- Tested with [Kind](https://kind.sigs.k8s.io/) for local Kubernetes clusters