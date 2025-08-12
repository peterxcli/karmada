# Running TrainJob and SparkApplication on Karmada

This guide demonstrates how to run Kubeflow Trainer's TrainJob and Spark Operator's SparkApplication workloads on Karmada using the built-in resource interpreters.

## Overview

Karmada provides default resource interpreters for:
- **TrainJob** (`trainer.kubeflow.org/v1alpha1`): Distributed ML training workloads
- **SparkApplication** (`sparkoperator.k8s.io/v1beta2`): Apache Spark applications

These interpreters handle:
- Health interpretation and status aggregation
- Dependency resolution (ConfigMaps, Secrets, ServiceAccounts)
- Status reflection from member clusters

## Prerequisites

1. Karmada control plane installed and configured
2. Member clusters joined to Karmada
3. Kubeflow Trainer operator installed on target member clusters
4. Spark Operator installed on target member clusters

## TrainJob Example

### 1. Create a TrainJob Resource

```yaml
apiVersion: trainer.kubeflow.org/v1alpha1
kind: TrainJob
metadata:
  name: pytorch-distributed-training
  namespace: kubeflow
spec:
  worker:
    replicas: 3
    template:
      spec:
        containers:
        - name: pytorch
          image: pytorch/pytorch:latest
          command: ["python", "train.py"]
          resources:
            requests:
              cpu: "1"
              memory: "2Gi"
            limits:
              cpu: "2"
              memory: "4Gi"
        nodeSelector:
          accelerator: gpu
        tolerations:
        - key: "nvidia.com/gpu"
          operator: "Exists"
          effect: "NoSchedule"
  ps:
    replicas: 1
    template:
      spec:
        containers:
        - name: pytorch
          image: pytorch/pytorch:latest
          command: ["python", "train.py"]
          resources:
            requests:
              cpu: "0.5"
              memory: "1Gi"
```

### 2. Create Propagation Policy

```yaml
apiVersion: config.karmada.io/v1alpha1
kind: PropagationPolicy
metadata:
  name: trainjob-propagation
  namespace: kubeflow
spec:
  resourceSelectors:
  - apiVersion: trainer.kubeflow.org/v1alpha1
    kind: TrainJob
    name: pytorch-distributed-training
  placement:
    clusterAffinity:
      clusterNames:
      - cluster1
      - cluster2
  replicaScheduling:
    replicaDivisionPreference: Weighted
    replicaSchedulingType: Duplicated
    weightPreference:
      staticWeightList:
      - targetCluster:
          clusterNames: [cluster1]
        weight: 2
      - targetCluster:
          clusterNames: [cluster2]
        weight: 1
```

## SparkApplication Example

### 1. Create a SparkApplication Resource

```yaml
apiVersion: sparkoperator.k8s.io/v1beta2
kind: SparkApplication
metadata:
  name: spark-pi-example
  namespace: spark
spec:
  type: Scala
  mode: cluster
  image: "gcr.io/spark-operator/spark:v3.1.1"
  imagePullPolicy: Always
  mainClass: org.apache.spark.examples.SparkPi
  mainApplicationFile: "local:///opt/spark/examples/jars/spark-examples_2.12-3.1.1.jar"
  sparkVersion: "3.1.1"
  restartPolicy:
    type: Never
  driver:
    cores: 0.1
    coreLimit: "200m"
    memory: "512m"
    labels:
      version: 3.1.1
    serviceAccount: spark
    nodeSelector:
      node-type: compute
  executor:
    cores: 1
    instances: 2
    memory: "512m"
    labels:
      version: 3.1.1
    nodeSelector:
      node-type: compute
  imagePullSecrets:
  - name: spark-registry-secret
```

### 2. Create Propagation Policy

```yaml
apiVersion: config.karmada.io/v1alpha1
kind: PropagationPolicy
metadata:
  name: sparkapplication-propagation
  namespace: spark
spec:
  resourceSelectors:
  - apiVersion: sparkoperator.k8s.io/v1beta2
    kind: SparkApplication
    name: spark-pi-example
  placement:
    clusterAffinity:
      clusterNames:
      - cluster1
  replicaScheduling:
    replicaSchedulingType: Duplicated
```

## Key Features

### TrainJob Interpreter

- **Replica Management**: Supports worker, PS (Parameter Server), chief, and launcher replicas
- **Resource Requirements**: Extracts CPU/memory requirements from pod templates
- **Health Interpretation**: Considers Succeeded/Running conditions as healthy
- **Dependencies**: Automatically discovers ConfigMaps, Secrets, and ServiceAccounts

### SparkApplication Interpreter

- **Health Interpretation**: Considers RUNNING/COMPLETED states as healthy
- **Status Reflection**: Captures application state, driver info, and execution attempts
- **Dependencies**: Resolves image pull secrets and service accounts
- **Note**: Intentionally omits replica splitting to maintain driver-executor co-location

## Best Practices

1. **Cluster Selection**: Choose clusters with appropriate GPU/CPU resources for ML workloads
2. **Resource Limits**: Set appropriate resource requests/limits for training jobs
3. **Node Affinity**: Use node selectors to target specific hardware (GPUs, high-memory nodes)
4. **Monitoring**: Monitor job status through Karmada's aggregated status
5. **Dependencies**: Ensure all required ConfigMaps, Secrets, and ServiceAccounts are propagated

## Troubleshooting

### Common Issues

1. **Job Stuck in Pending**: Check cluster resource availability and node selectors
2. **Image Pull Errors**: Ensure image pull secrets are properly configured and propagated
3. **Service Account Issues**: Verify ServiceAccount exists in target namespaces
4. **Network Connectivity**: Ensure inter-cluster networking allows pod-to-pod communication

### Debugging Commands

```bash
# Check TrainJob status
kubectl get trainjob -n kubeflow
karmadactl get trainjob -n kubeflow

# Check SparkApplication status  
kubectl get sparkapplication -n spark
karmadactl get sparkapplication -n spark

# View propagation status
karmadactl get work -n karmada-system
```

## Integration with Communities

This implementation provides seamless integration between:

- **Kubeflow Trainer**: Distributed ML training workloads
- **Spark Operator**: Apache Spark applications  
- **Karmada**: Multi-cluster orchestration

The resource interpreters enable these workloads to run across multiple Kubernetes clusters while maintaining proper scheduling, health monitoring, and status aggregation.

## References

- [Kubeflow Trainer Documentation](https://github.com/kubeflow/trainer)
- [Spark Operator Documentation](https://github.com/GoogleCloudPlatform/spark-on-k8s-operator)
- [Karmada Resource Interpreter](https://karmada.io/docs/userguide/globalview/resource-interpreter-webhook/)
