# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Building and Testing
- `make all` - Build all components (karmada-controller-manager, karmada-scheduler, karmada-webhook, etc.)
- `make test` - Run unit tests across all packages with coverage
- `make verify` - Run verification checks including linting and code generation
- `make images` - Build Docker images for all components
- `make clean` - Clean build artifacts

### Local Development Environment
- `hack/local-up-karmada.sh` - Start local Karmada environment with kind clusters
- `hack/local-down-karmada.sh` - Tear down local environment
- `hack/deploy-karmada.sh` - Deploy Karmada to existing cluster

### Code Generation and Verification
- `hack/update-all.sh` - Update all generated code and dependencies
- `hack/verify-all.sh` - Verify all generated code is up-to-date
- `hack/update-codegen.sh` - Update Kubernetes client code generation
- `hack/verify-codegen.sh` - Verify client code is current

## Architecture Overview

Karmada is a multi-cluster Kubernetes orchestration system with the following core components:

### Control Plane Components
- **karmada-apiserver** - Main API server extending Kubernetes API
- **karmada-controller-manager** - Core controllers managing cluster resources
- **karmada-scheduler** - Schedules resources across member clusters
- **karmada-webhook** - Admission webhooks for validation and mutation
- **karmada-aggregated-apiserver** - Aggregated API server for custom resources
- **karmada-search** - Search API for multi-cluster resource discovery

### Key Concepts
- **PropagationPolicy/ClusterPropagationPolicy** - Defines how resources are distributed across clusters
- **OverridePolicy/ClusterOverridePolicy** - Customizes resources for specific clusters
- **ResourceBinding/ClusterResourceBinding** - Binds resources to target clusters
- **Work** - Represents work units to be executed on member clusters

### Package Structure
- `pkg/apis/` - API definitions for all Karmada resources
- `pkg/controllers/` - Controller implementations
- `pkg/scheduler/` - Scheduling logic and algorithms
- `pkg/webhook/` - Admission webhook handlers
- `pkg/karmadactl/` - CLI tool implementation
- `cmd/` - Main entry points for all components
- `operator/` - Karmada operator for lifecycle management

### Testing Structure
- Unit tests are co-located with source files (e.g., `*_test.go`)
- Integration tests in `test/e2e/`
- Test framework utilities in `test/helper/`
- Run tests with `make test` or `gotestsum` for enhanced output

## Development Workflow

### Prerequisites
- Go 1.24.5+ (as defined in go.mod)
- Docker for building images
- kubectl for cluster operations
- kind for local testing environments

### Making Changes
1. Run `make verify` before committing to ensure code standards
2. Run `make test` to verify functionality
3. Use `hack/local-up-karmada.sh` for testing changes locally
4. Follow the patterns established in existing controllers and webhooks

### Code Organization
- Controllers follow standard Kubernetes controller patterns
- API types are defined in `pkg/apis/` with proper validation
- Webhooks are organized by resource type in `pkg/webhook/`
- Utilities are shared across packages in `pkg/util/`
- CLI commands are modular in `pkg/karmadactl/`

### Resource Interpreter System
Karmada uses a resource interpreter system to understand how to handle different Kubernetes resources:
- Default interpreters in `pkg/resourceinterpreter/default/`
- Custom webhook interpreters in `pkg/resourceinterpreter/customized/`
- Interpreter customizations defined via ResourceInterpreterCustomization CRD

### Multi-Cluster Scheduling
The scheduler uses a plugin-based architecture:
- Core scheduling logic in `pkg/scheduler/core/`
- Framework plugins in `pkg/scheduler/framework/`
- Cluster affinity and spread constraints handled via specialized algorithms