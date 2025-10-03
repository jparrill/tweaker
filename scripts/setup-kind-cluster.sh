#!/bin/bash

# Setup Kind Kubernetes cluster for integration testing
set -e

CLUSTER_NAME="tweaker-test"
KIND_CONFIG_FILE="scripts/kind-config.yaml"

echo "🚀 Setting up Kind cluster for Tweaker integration tests..."

# Check if kind is installed
if ! command -v kind &> /dev/null; then
    echo "❌ Kind is not installed. Please install it first:"
    echo "   For macOS: brew install kind"
    echo "   For Linux: https://kind.sigs.k8s.io/docs/user/quick-start/#installation"
    exit 1
fi

# Check if kubectl is installed
if ! command -v kubectl &> /dev/null; then
    echo "❌ kubectl is not installed. Please install it first:"
    echo "   For macOS: brew install kubectl"
    echo "   For Linux: https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/"
    exit 1
fi

# Create kind config if it doesn't exist
if [ ! -f "$KIND_CONFIG_FILE" ]; then
    echo "📝 Creating Kind cluster configuration..."
    mkdir -p scripts
    cat > "$KIND_CONFIG_FILE" << EOF
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
name: $CLUSTER_NAME
nodes:
- role: control-plane
  image: kindest/node:v1.29.0
  kubeadmConfigPatches:
  - |
    kind: InitConfiguration
    nodeRegistration:
      kubeletExtraArgs:
        node-labels: "ingress-ready=true"
  extraPortMappings:
  - containerPort: 80
    hostPort: 80
    protocol: TCP
  - containerPort: 443
    hostPort: 443
    protocol: TCP
EOF
fi

# Check if cluster already exists
if kind get clusters | grep -q "^$CLUSTER_NAME$"; then
    echo "⚠️  Kind cluster '$CLUSTER_NAME' already exists"
    read -p "Do you want to delete and recreate it? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "🗑️  Deleting existing cluster..."
        kind delete cluster --name "$CLUSTER_NAME"
    else
        echo "✅ Using existing cluster"
        kubectl cluster-info --context "kind-$CLUSTER_NAME"
        exit 0
    fi
fi

# Create the cluster
echo "🏗️  Creating Kind cluster '$CLUSTER_NAME'..."
kind create cluster --config "$KIND_CONFIG_FILE"

# Wait for cluster to be ready
echo "⏳ Waiting for cluster to be ready..."
kubectl wait --for=condition=Ready nodes --all --timeout=300s

# Set kubectl context
kubectl config use-context "kind-$CLUSTER_NAME"

# Export kubeconfig for integration tests
KUBECONFIG_PATH="$(pwd)/test/integration/kind-kubeconfig.yaml"
echo "📝 Exporting kubeconfig to $KUBECONFIG_PATH..."
kind get kubeconfig --name "$CLUSTER_NAME" > "$KUBECONFIG_PATH"
chmod 600 "$KUBECONFIG_PATH"

# Verify cluster is working
echo "🔍 Verifying cluster..."
kubectl cluster-info
kubectl get nodes

echo ""
echo "✅ Kind cluster '$CLUSTER_NAME' is ready!"
echo "📋 Cluster info:"
echo "   Context: kind-$CLUSTER_NAME"
echo "   Nodes: $(kubectl get nodes --no-headers | wc -l | tr -d ' ')"
echo "   Kubernetes version: $(kubectl version --short --client=false | grep Server | cut -d' ' -f3)"
echo "   Kubeconfig: $KUBECONFIG_PATH"
echo ""
echo "🧪 Ready for integration testing!"
echo "   Run: make test-integration"
echo "   Cleanup: kind delete cluster --name $CLUSTER_NAME"