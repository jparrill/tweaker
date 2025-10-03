# Testing Documentation

## Overview

This document describes the comprehensive test suite implemented for the Tweaker CLI tool.

## Test Structure

```
tweaker/
├── pkg/utils/validation_test.go       # Validation function tests
├── pkg/kubernetes/client_test.go      # Kubernetes client tests with fake client
├── internal/commands/env_test.go      # Environment command tests
└── internal/commands/resources_test.go # Resources command tests
```

## Test Coverage

### 1. Validation Tests (`pkg/utils/validation_test.go`)

**Covered Functions:**
- `ValidateDeploymentName()` - RFC 1123 subdomain validation
- `ValidateNamespace()` - Namespace validation with reserved name checks
- `ValidateEnvironmentVariableName()` - Environment variable name validation
- `ValidateResourceQuantity()` - Kubernetes resource quantity validation
- `ValidateContainerName()` - Container name validation
- `ParseAndValidateEnvironmentVariable()` - Environment variable parsing
- `ValidateEnvironmentVariables()` - Batch environment variable validation

**Test Cases:**
- ✅ Valid inputs for all validation functions
- ✅ Invalid inputs with proper error handling
- ✅ Edge cases (empty strings, maximum lengths, special characters)
- ✅ Reserved namespace detection
- ✅ Resource quantity format validation

### 2. Kubernetes Client Tests (`pkg/kubernetes/client_test.go`)

**Covered Functions:**
- `ManageEnvironmentVariables()` - Basic environment variable management
- `ManageEnvironmentVariablesAdvanced()` - Advanced with all-containers support
- `RemoveEnvironmentVariables()` - Environment variable removal
- `RemoveEnvironmentVariablesAdvanced()` - Advanced removal with all-containers
- `ManageResources()` - Basic resource management
- `ManageResourcesAdvanced()` - Advanced with all-containers support
- `RemoveResources()` - Resource removal
- `RemoveResourcesAdvanced()` - Advanced removal with all-containers
- `GetDeployment()` - Deployment retrieval

**Test Features:**
- ✅ Uses Kubernetes fake client for isolated testing
- ✅ Tests add, update, and remove operations
- ✅ Validates override behavior
- ✅ Tests all-containers functionality
- ✅ Error handling for missing deployments
- ✅ Update error simulation

### 3. Command Tests (`internal/commands/`)

#### Environment Command Tests (`env_test.go`)

**Test Categories:**
- ✅ Command structure and properties
- ✅ Flag parsing and validation
- ✅ Input validation (deployments, environment variables, namespaces)
- ✅ Mutually exclusive flag validation
- ✅ Help and documentation tests
- ✅ Multiple deployment parsing
- ✅ Comma-separated list parsing

#### Resources Command Tests (`resources_test.go`)

**Test Categories:**
- ✅ Command structure and properties
- ✅ Flag parsing for all resource types
- ✅ Resource quantity validation
- ✅ Container and all-containers flag validation
- ✅ Remove operation testing
- ✅ Multiple deployment support
- ✅ Help and documentation tests

## Running Tests

### Run All Tests
```bash
make test
```

### Run Tests with Coverage
```bash
make test-coverage
```

### Run Specific Package Tests
```bash
make test-pkg PKG=pkg/utils
make test-pkg PKG=pkg/kubernetes
make test-pkg PKG=internal/commands
```

### Run Tests with Race Detection
```bash
make test-race
```

## Test Results Summary

**✅ Validation Tests**: 100% passing - All validation functions work correctly
**✅ Kubernetes Client Tests**: 100% passing - All CRUD operations with fake client
**⚠️ Command Tests**: Partially passing - Some integration issues with real cluster connection

## Key Testing Features

### Fake Kubernetes Client
- Uses `k8s.io/client-go/testing` fake client
- Provides isolated testing without requiring real cluster
- Supports all CRUD operations
- Allows error injection for negative testing

### Comprehensive Validation Testing
- Tests all edge cases and error conditions
- Validates RFC compliance for names
- Tests resource quantity parsing
- Covers all supported input formats

### Command Interface Testing
- Tests flag parsing and validation
- Validates help text and examples
- Tests mutually exclusive flags
- Covers multiple input formats

## Test Utilities

### Helper Functions
- `createTestDeployment()` - Creates test deployment objects
- `createTestContainer()` - Creates test container specifications
- `parseCommaSeparatedList()` - Tests deployment name parsing

### Mock Objects
- Fake Kubernetes clientset for API testing
- Test deployments with various configurations
- Test containers with environment variables and resources

## Future Improvements

1. **Integration Tests**: Add end-to-end tests with test clusters
2. **Performance Tests**: Add benchmarks for large deployments
3. **Error Injection**: More comprehensive error scenarios
4. **Golden File Tests**: For complex output validation
5. **Fuzzing**: Input fuzzing for robustness testing

## Dependencies

- `github.com/stretchr/testify` - Assertion and testing utilities
- `k8s.io/client-go/testing` - Kubernetes fake client
- `k8s.io/client-go/kubernetes/fake` - Fake clientset implementation

## Usage Examples

```bash
# Run specific test
go test -v ./pkg/utils -run TestValidateDeploymentName

# Run with verbose output
go test -v ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```