# Third-Party Resource Interpreter Customizations

This directory contains built-in resource interpreter customizations for third-party Kubernetes operators that are commonly used with Karmada.

## Supported Workloads

### TrainJob (trainer.kubeflow.org/v1alpha1)

**Location**: `trainer.kubeflow.org/v1alpha1/TrainJob/`

> **Note**: This implementation supports the modern Kubeflow Training Operator v2.0+ API. The legacy `kubeflow.org/v1alpha1` API is no longer supported as it's deprecated in favor of `trainer.kubeflow.org/v1alpha1`.

**Features**:
- **Replica Management**: Supports worker, PS (Parameter Server), chief, and launcher replicas
- **Resource Requirements**: Extracts CPU/memory requirements from pod templates
- **Health Interpretation**: Considers Succeeded/Running conditions as healthy
- **Dependencies**: Automatically discovers ConfigMaps, Secrets, and ServiceAccounts
- **Status Reflection**: Captures training job conditions and metrics

**Use Cases**:
- Distributed ML training with PyTorch, TensorFlow, JAX
- Multi-cluster training job orchestration
- GPU resource scheduling across clusters

### SparkApplication (sparkoperator.k8s.io/v1beta2)

**Location**: `sparkoperator.k8s.io/v1beta2/SparkApplication/`

**Features**:
- **Health Interpretation**: Considers RUNNING/COMPLETED states as healthy
- **Status Reflection**: Captures application state, driver info, and execution attempts
- **Dependencies**: Resolves image pull secrets and service accounts
- **Note**: Intentionally omits replica splitting to maintain driver-executor co-location

**Use Cases**:
- Apache Spark applications on Kubernetes
- Data processing workloads across clusters
- Spark job monitoring and status aggregation

## Implementation Details

### TrainJob Interpreter

The TrainJob interpreter provides comprehensive support for distributed training workloads:

```lua
-- Replica calculation: sum of worker + ps + chief + launcher replicas
function GetReplicas(obj)
  local total = 0
  if obj.spec.worker ~= nil then
    total = total + obj.spec.worker.replicas
  end
  -- ... similar for ps, chief, launcher
  return total, requirements
end

-- Health based on job conditions
function InterpretHealth(observedObj)
  if observedObj.status.conditions ~= nil then
    for i, cond in pairs(observedObj.status.conditions) do
      if cond.type == 'Succeeded' and cond.status == 'True' then
        return true
      end
      -- ... similar for Running, Failed
    end
  end
  return false
end
```

### SparkApplication Interpreter

The SparkApplication interpreter focuses on application lifecycle management:

```lua
-- Health based on application state
function InterpretHealth(observedObj)
  local state = observedObj.status.applicationState.state
  if state == 'RUNNING' or state == 'COMPLETED' then
    return true
  end
  if state == 'FAILED' or state == 'SUBMISSION_FAILED' then
    return false
  end
  return false
end

-- Status reflection for monitoring
function ReflectStatus(observedObj)
  local status = {}
  status.applicationState = observedObj.status.applicationState
  status.driverInfo = observedObj.status.driverInfo
  status.executionAttempts = observedObj.status.executionAttempts
  return status
end
```

## Usage

These interpreters are automatically loaded by Karmada and require no additional configuration. Simply create TrainJob or SparkApplication resources and apply appropriate PropagationPolicies.

### Example Propagation Policy

```yaml
apiVersion: config.karmada.io/v1alpha1
kind: PropagationPolicy
metadata:
  name: trainjob-propagation
spec:
  resourceSelectors:
  - apiVersion: trainer.kubeflow.org/v1alpha1
    kind: TrainJob
    name: my-training-job
  placement:
    clusterAffinity:
      clusterNames: [cluster1, cluster2]
  replicaScheduling:
    replicaSchedulingType: Duplicated
```

## Testing

Each workload type includes test data and validation:

- `testdata/desired-*.yaml`: Sample resource definitions
- `testdata/observed-*.yaml`: Sample status objects
- `customizations_tests.yaml`: Test cases for interpreter functions

## Community Integration

This implementation enables seamless integration between:

- **Kubeflow Trainer**: Distributed ML training workloads
- **Spark Operator**: Apache Spark applications
- **Karmada**: Multi-cluster orchestration

The interpreters handle the complexity of workload-specific scheduling, health monitoring, and status aggregation, allowing users to focus on their applications rather than multi-cluster infrastructure.

## References

- [Kubeflow Trainer Documentation](https://github.com/kubeflow/trainer)
- [Spark Operator Documentation](https://github.com/GoogleCloudPlatform/spark-on-k8s-operator)
- [Karmada Resource Interpreter Guide](../docs/user-guide/workloads/trainjob-sparkapplication.md)
