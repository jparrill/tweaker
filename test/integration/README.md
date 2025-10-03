# Integration Tests

This directory contains integration tests for the Tweaker CLI tool that run against a real Kubernetes cluster.

## Overview

The integration tests validate the complete functionality of Tweaker by:

1. Setting up a Kind (Kubernetes in Docker) cluster
2. Deploying test applications with various configurations
3. Running Tweaker commands against real Kubernetes resources
4. Verifying that the changes are correctly applied

## Prerequisites

- **Docker**: Required for Kind to create Kubernetes cluster
- **Kind**: Kubernetes in Docker tool for local clusters
- **kubectl**: Kubernetes command-line tool
- **Go**: For running the tests

### Installation

**macOS:**
```bash
# Install Kind
brew install kind

# Install kubectl
brew install kubectl
```

**Linux:**
```bash
# Install Kind
curl -Lo ./kind https://kind.sigs.k8s.io/dl/v0.20.0/kind-linux-amd64
chmod +x ./kind
sudo mv ./kind /usr/local/bin/kind

# Install kubectl
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
chmod +x kubectl
sudo mv kubectl /usr/local/bin/
```

## Running Integration Tests

### Quick Start

```bash
# Run the complete integration workflow
make integration-workflow
```

This command will:
1. Set up a Kind cluster
2. Build the Tweaker binary
3. Run all integration tests
4. Leave the cluster running for manual testing

### Step-by-Step

```bash
# 1. Setup Kind cluster
make setup-kind

# 2. Build Tweaker binary
make build

# 3. Run integration tests
make test-integration

# 4. Cleanup when done
make cleanup-kind
```

### Manual Testing

After setting up the cluster, you can manually test Tweaker commands:

```bash
# Check cluster status
kubectl get nodes

# View test deployments
kubectl get deployments

# Test environment variable management
./bin/tweaker env -d test-app -e "MANUAL_TEST=success"

# Test resource management
./bin/tweaker resources -d test-app --cpu-limit 600m --memory-limit 768Mi

# Verify changes
kubectl describe deployment test-app
```

## Test Structure

### Test Deployments

The integration tests use several test deployments defined in `test/manifests/test-deployment.yaml`:

- **test-app**: Single deployment with 2 containers (app + sidecar) in default namespace
- **multi-app**: Multi-container deployment with 3 containers (web + api + worker)
- **namespaced-app**: Simple deployment in `test-namespace`

### Environment Variable Tests (`env_integration_test.go`)

- ✅ Add new environment variables
- ✅ Override existing variables with `--override` flag
- ✅ Remove environment variables with `--remove` flag
- ✅ Apply to all containers with `--all-containers` flag
- ✅ Apply to multiple deployments
- ✅ Work with different namespaces
- ✅ Handle multiple variables in single command
- ✅ Validate input errors and edge cases

### Resource Management Tests (`resources_integration_test.go`)

- ✅ Set CPU limits and requests
- ✅ Set memory limits and requests
- ✅ Override existing resources with `--override` flag
- ✅ Remove resources with `--remove` flag
- ✅ Apply to all containers with `--all-containers` flag
- ✅ Apply to specific containers with `--container` flag
- ✅ Apply to multiple deployments
- ✅ Work with different namespaces
- ✅ Handle complete resource specifications
- ✅ Validate different resource formats (millicores, cores, Mi, Gi, Ki)
- ✅ Validate input errors and edge cases

## Test Features

### Real Kubernetes Integration

- Tests run against actual Kubernetes API
- Validates that deployments are correctly modified
- Ensures Kubernetes resource validation works
- Tests real kubectl/kubeconfig integration

### Comprehensive Coverage

- Tests all CLI flags and combinations
- Validates error handling and edge cases
- Tests multiple container scenarios
- Covers namespace isolation
- Tests batch operations (multiple deployments)

### Automatic Cleanup

- Test deployments are automatically cleaned up after tests
- Kind cluster can be easily reset or removed
- No persistent state between test runs

## Development

### Adding New Tests

1. Create test functions following the pattern `TestComponentIntegration_Feature`
2. Use the helper functions provided:
   - `setupKubernetesClient(t)`: Get authenticated Kubernetes client
   - `buildTweakerBinary(t)`: Build the CLI binary
   - `applyTestDeployments(t)`: Deploy test resources
   - `runTweakerCommand(t, args...)`: Execute Tweaker commands
   - `getDeployment(t, clientset, namespace, name)`: Retrieve deployments

3. Always include cleanup: `defer cleanupTestDeployments(t)`

### Build Tags

Integration tests use the `integration` build tag to separate them from unit tests:

```go
// +build integration
```

This allows running unit tests without requiring a Kubernetes cluster.

## Troubleshooting

### Kind Cluster Issues

```bash
# Check if cluster exists
kind get clusters

# Check cluster status
kubectl cluster-info --context kind-tweaker-test

# Reset cluster
make cleanup-kind && make setup-kind
```

### Test Deployment Issues

```bash
# Check deployments
kubectl get deployments -A

# Check deployment details
kubectl describe deployment test-app

# Check pod status
kubectl get pods

# View pod logs
kubectl logs deployment/test-app
```

### Binary Issues

```bash
# Rebuild binary
make clean && make build

# Check binary exists
ls -la bin/tweaker

# Test binary manually
./bin/tweaker --help
```

## CI/CD Integration

The integration tests can be integrated into CI/CD pipelines:

```yaml
# Example GitHub Actions step
- name: Run Integration Tests
  run: |
    make integration-workflow
    make cleanup-kind
```

The tests are designed to be deterministic and can run in parallel CI environments.