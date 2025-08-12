# TrainJob and SparkApplication Multi-Cluster Examples

This directory contains comprehensive examples for running ML training workloads (TrainJob) and data processing workloads (SparkApplication) across multiple Kubernetes clusters using Karmada.

## Examples Overview

### 1. TrainJob PyTorch Multi-Cluster (`trainjob-pytorch-multicluster.yaml`)

Demonstrates distributed PyTorch training across GPU clusters with:
- **5 total replicas**: 1 Master + 4 Workers
- **GPU requirements**: NVIDIA Tesla V100/A100 
- **Multi-cluster distribution**: Spread across 3 GPU clusters
- **Resource optimization**: Dynamic resource allocation based on cluster capacity
- **Data management**: Shared datasets via PersistentVolumes

### 2. SparkApplication ML Pipeline (`sparkapplication-ml-pipeline-multicluster.yaml`)

Shows large-scale data processing across compute clusters with:
- **Dynamic allocation**: 2-20 executors based on workload
- **Multi-cloud support**: Different AWS regions and S3 endpoints  
- **Performance optimization**: Adaptive query execution and memory management
- **Monitoring integration**: Prometheus metrics and observability

## Prerequisites

### Karmada Setup
```bash
# Install Karmada control plane
curl -s https://raw.githubusercontent.com/karmada-io/karmada/master/hack/local-up-karmada.sh | bash

# Join member clusters
karmadactl join gpu-cluster-us-west --cluster-kubeconfig=/path/to/kubeconfig
karmadactl join gpu-cluster-us-east --cluster-kubeconfig=/path/to/kubeconfig  
karmadactl join compute-cluster-us-west-1 --cluster-kubeconfig=/path/to/kubeconfig
```

### Operator Installation

**For TrainJob support:**
```bash
# Install Kubeflow Trainer on each cluster
kubectl apply -f https://github.com/kubeflow/trainer/releases/latest/download/install.yaml
```

**For SparkApplication support:**
```bash  
# Install Spark Operator on each cluster
helm repo add spark-operator https://googlecloudplatform.github.io/spark-on-k8s-operator
helm install spark-operator spark-operator/spark-operator --namespace spark-operator --create-namespace
```

### GPU Setup (for TrainJob)
```bash
# Install NVIDIA device plugin on GPU clusters
kubectl apply -f https://raw.githubusercontent.com/NVIDIA/k8s-device-plugin/v0.14.0/nvidia-device-plugin.yml
```

## Quick Start

### Deploy TrainJob Example

1. **Create namespace and resources:**
```bash
kubectl create namespace ml-workloads

# Apply the complete example
kubectl apply -f trainjob-pytorch-multicluster.yaml
```

2. **Monitor training progress:**
```bash
# Check job status across clusters
karmadactl get trainjob pytorch-distributed-training -o wide

# View detailed status
karmadactl describe trainjob pytorch-distributed-training

# Check replica distribution
karmadactl get resourcebinding -n ml-workloads
```

3. **View training logs:**
```bash
# Get logs from master replica
karmadactl logs -f deployment/pytorch-distributed-training-master -c pytorch

# Monitor worker progress  
karmadactl logs -f deployment/pytorch-distributed-training-worker -c pytorch
```

### Deploy SparkApplication Example

1. **Create namespace and setup:**
```bash
kubectl create namespace data-processing

# Create AWS credentials secret (replace with your credentials)
kubectl create secret generic aws-credentials \
  --from-literal=access-key-id=YOUR_ACCESS_KEY \
  --from-literal=secret-access-key=YOUR_SECRET_KEY \
  -n data-processing

# Apply the complete example
kubectl apply -f sparkapplication-ml-pipeline-multicluster.yaml
```

2. **Monitor Spark job:**
```bash
# Check application status
karmadactl get sparkapplication spark-ml-feature-pipeline -o yaml

# View driver logs
karmadactl logs -f sparkapplication/spark-ml-feature-pipeline

# Check resource distribution
karmadactl get work -n data-processing
```

3. **Access Spark UI:**
```bash
# Port forward to Spark UI (adjust cluster context)
kubectl port-forward svc/spark-ml-feature-pipeline-ui-svc 4040:4040 -n data-processing
```

## Understanding the Examples

### TrainJob Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Karmada Control Plane               │
│  ┌─────────────────┐  ┌──────────────────────────────┐ │
│  │   TrainJob      │  │    PropagationPolicy         │ │
│  │  (5 replicas)   │  │  - Spread across 3 clusters  │ │
│  │                 │  │  - Weight by AvailableReplicas│ │
│  └─────────────────┘  └──────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
                               │
            ┌──────────────────┼──────────────────┐
            │                  │                  │
    ┌───────▼─────────┐ ┌──────▼──────┐ ┌────────▼────────┐
    │ GPU Cluster     │ │GPU Cluster  │ │ GPU Cluster     │
    │   US-West       │ │  US-East    │ │   EU-West       │
    │                 │ │             │ │                 │
    │ Master(1) +     │ │Worker(2)    │ │ Worker(2)       │
    │ Worker(0)       │ │             │ │                 │
    └─────────────────┘ └─────────────┘ └─────────────────┘
```

### SparkApplication Architecture

```
┌─────────────────────────────────────────────────────────┐
│                 Karmada Control Plane                   │
│  ┌─────────────────┐  ┌──────────────────────────────┐ │
│  │SparkApplication │  │    PropagationPolicy         │ │
│  │ (Dynamic: 2-20) │  │  - Replicated deployment     │ │
│  │                 │  │  - Cluster selection         │ │
│  └─────────────────┘  └──────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
                               │
            ┌──────────────────┼──────────────────┐
            │                  │                  │
    ┌───────▼─────────┐ ┌──────▼──────┐ ┌────────▼────────┐
    │  Compute        │ │ Compute     │ │  Compute        │
    │ Cluster-1       │ │ Cluster-2   │ │ Cluster-3       │
    │  US-West-1      │ │ US-West-2   │ │  US-East-1      │
    │                 │ │             │ │                 │
    │ Driver(1) +     │ │  Standby    │ │   Standby       │
    │ Executors(4-16) │ │             │ │                 │
    └─────────────────┘ └─────────────┘ └─────────────────┘
```

## Advanced Scenarios

### 1. Cross-Region Training with Data Locality

```yaml
# Override for data locality
apiVersion: policy.karmada.io/v1alpha1
kind: OverridePolicy  
metadata:
  name: data-locality-override
spec:
  overrideRules:
  - targetCluster:
      clusterNames: ["gpu-cluster-us-west"]
    overriders:
    - op: replace
      path: "/spec/replicaSpecs/Worker/template/spec/volumes/0/persistentVolumeClaim/claimName"
      value: "dataset-us-west-pvc"
```

### 2. Cost Optimization with Spot Instances

```yaml
# Node affinity for spot instances  
nodeSelector:
  karmada.io/cluster: "spot-cluster"
  kubernetes.io/arch: "amd64"
  node.kubernetes.io/instance-type: "spot"

tolerations:
- key: "spot-instance"
  operator: "Equal"
  value: "true"
  effect: "NoSchedule"
```

### 3. Auto-scaling Based on Queue Length

```yaml
# HPA for dynamic scaling
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: trainjob-hpa
spec:
  scaleTargetRef:
    apiVersion: kubeflow.org/v1alpha1
    kind: TrainJob
    name: pytorch-distributed-training
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: External
    external:
      metric:
        name: queue_length
      target:
        type: AverageValue
        averageValue: "5"
```

## Monitoring and Observability

### TrainJob Metrics
```bash
# Check training metrics
kubectl get --raw "/apis/metrics.k8s.io/v1beta1/pods" | jq '.items[] | select(.metadata.labels.role=="master")'

# Training progress
kubectl logs -f trainjob/pytorch-distributed-training-master | grep "Epoch\|Loss\|Accuracy"
```

### SparkApplication Metrics
```bash
# Spark metrics endpoint
curl http://localhost:4040/api/v1/applications

# Resource utilization
kubectl top pods -n data-processing -l app=spark-ml-feature-pipeline
```

## Troubleshooting

### Common Issues

**TrainJob not scheduling:**
```bash
# Check resource requirements vs availability
karmadactl describe resourcebinding trainjob-binding
karmadactl get clusters -o yaml | grep -A5 "allocatable"
```

**SparkApplication stuck in SUBMITTED:**
```bash
# Check operator logs
kubectl logs -n spark-operator deployment/spark-operator

# Verify ServiceAccount permissions
kubectl auth can-i create pods --as=system:serviceaccount:data-processing:spark-operator
```

**Cross-cluster networking issues:**
```bash
# Test connectivity between clusters
kubectl run test-pod --image=busybox --restart=Never -- ping spark-driver-service.data-processing.svc.cluster.local
```

### Performance Tuning

**For TrainJob:**
- Use NVLink-connected GPUs for better communication
- Tune NCCL parameters for network topology
- Use shared memory for inter-process communication

**For SparkApplication:**
- Enable adaptive query execution
- Tune partition sizes based on data volume
- Use columnar formats (Parquet/Delta) for better I/O

## Contributing

To contribute improvements or additional examples:

1. **Test with real workloads** in multi-cluster setup
2. **Add monitoring dashboards** for specific use cases  
3. **Document performance benchmarks** and optimization tips
4. **Share community feedback** from production deployments

For questions and discussions:
- Karmada Community: [Slack](https://slack.cncf.io) #karmada
- Kubeflow Community: [Slack](https://kubeflow.slack.com) #kubeflow-trainer
- Spark Community: [GitHub Discussions](https://github.com/kubeflow/spark-operator/discussions)