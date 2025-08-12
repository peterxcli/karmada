# TrainJob and SparkApplication Support in Karmada

This proposal describes the implementation of default resource interpreters for TrainJob and SparkApplication workloads in Karmada, enabling native multi-cluster scheduling and management support for ML training and Spark workloads.

## Summary

We have implemented default resource interpreters for:
- **TrainJob** (from Kubeflow Trainer) - For distributed ML training workloads
- **SparkApplication** (from Spark Operator) - For Apache Spark applications

These interpreters enable Karmada to:
1. **Interpret replicas** - Understand resource requirements and scaling needs
2. **Schedule across clusters** - Distribute workloads based on resource availability  
3. **Aggregate status** - Provide unified view of job status across clusters
4. **Handle dependencies** - Track ConfigMaps, Secrets, and ServiceAccounts
5. **Monitor health** - Report job health and completion status

## Implementation Details

### Architecture

The interpreters are implemented in the **thirdparty** package of Karmada's resource interpreter system:
```
pkg/resourceinterpreter/default/thirdparty/resourcecustomizations/
├── kubeflow.org/v1alpha1/TrainJob/
│   ├── customizations.yaml
│   ├── customizations_tests.yaml
│   └── testdata/
└── sparkoperator.k8s.io/v1beta2/SparkApplication/
    ├── customizations.yaml
    ├── customizations_tests.yaml
    └── testdata/
```

### TrainJob Interpreter

**Replica Interpretation:**
- Sums replicas across all `replicaSpecs` (Master, Worker, Parameter Server, etc.)
- Aggregates resource requirements from all replica types
- Supports GPU and CPU resource tracking

**Scheduling Logic:**
- Proportional scaling across replica types when redistributing
- Maintains minimum of 1 replica per type
- Resource requirements calculated from PodTemplateSpec

**Status Aggregation:**
- Merges `replicaStatuses` from all clusters
- Tracks conditions (Running, Succeeded, Failed)
- Aggregates start and completion times

**Health Interpretation:**
- Healthy when job is Succeeded or actively Running
- Unhealthy when any replicas have Failed
- Considers job progression for intermediate states

### SparkApplication Interpreter  

**Replica Interpretation:**
- Calculates total replicas as 1 driver + N executors
- Supports dynamic allocation with `initialExecutors`
- Extracts scheduling constraints from driver/executor specs

**Scheduling Logic:**
- Scales executor instances (driver always remains 1)
- Preserves node selectors and tolerations
- Respects priority class settings

**Status Aggregation:**
- Takes most advanced application state across clusters
- Aggregates executor states by ID
- Tracks driver info and execution attempts

**Health Interpretation:**
- Healthy for RUNNING and COMPLETED states
- Unhealthy for FAILED and SUBMISSION_FAILED states  
- Automatic executor failure handling by Spark

## Usage Examples

### TrainJob Multi-Cluster Deployment

```yaml
# 1. Deploy TrainJob
apiVersion: kubeflow.org/v1alpha1
kind: TrainJob
metadata:
  name: pytorch-distributed-training
  namespace: ml-jobs
spec:
  trainer:
    image: "kubeflow/trainer:pytorch"
  replicaSpecs:
    Master:
      replicas: 1
      template:
        spec:
          containers:
          - name: pytorch
            image: pytorch/pytorch:1.9.0-cuda11.1-cudnn8-devel
            resources:
              requests:
                nvidia.com/gpu: "1"
                cpu: "2"
                memory: "4Gi"
    Worker:
      replicas: 4
      template:
        spec:
          containers:
          - name: pytorch
            image: pytorch/pytorch:1.9.0-cuda11.1-cudnn8-devel
            resources:
              requests:
                nvidia.com/gpu: "1"
                cpu: "2"
                memory: "4Gi"

---
# 2. Create PropagationPolicy
apiVersion: policy.karmada.io/v1alpha1
kind: PropagationPolicy
metadata:
  name: trainjob-policy
  namespace: ml-jobs
spec:
  resourceSelectors:
  - apiVersion: kubeflow.org/v1alpha1
    kind: TrainJob
    name: pytorch-distributed-training
  placement:
    clusterAffinity:
      clusterNames:
      - gpu-cluster-1
      - gpu-cluster-2
    spreadConstraints:
    - spreadByField: cluster
      maxSkew: 2
```

### SparkApplication Multi-Cluster Deployment

```yaml
# 1. Deploy SparkApplication
apiVersion: sparkoperator.k8s.io/v1beta2
kind: SparkApplication
metadata:
  name: spark-ml-pipeline
  namespace: spark-jobs
spec:
  type: Scala
  mode: cluster
  image: "gcr.io/spark-operator/spark:v3.1.1"
  mainClass: com.example.MLPipeline
  mainApplicationFile: "s3a://spark-jobs/ml-pipeline.jar"
  driver:
    cores: 2
    memory: "2g"
    serviceAccount: spark-operator
  executor:
    cores: 2
    instances: 8
    memory: "4g"
    serviceAccount: spark-operator

---
# 2. Create PropagationPolicy  
apiVersion: policy.karmada.io/v1alpha1
kind: PropagationPolicy
metadata:
  name: spark-policy
  namespace: spark-jobs
spec:
  resourceSelectors:
  - apiVersion: sparkoperator.k8s.io/v1beta2
    kind: SparkApplication
    name: spark-ml-pipeline
  placement:
    clusterAffinity:
      clusterNames:
      - compute-cluster-1
      - compute-cluster-2
    replicaScheduling:
      replicaDivisionPreference: Weighted
      replicaSchedulingType: Divided
      weightPreference:
        dynamicWeight: AvailableReplicas
```

## Verification

### Testing Replica Interpretation
```bash
# Check TrainJob replicas calculation
karmadactl interpret --desired-file trainjob-example.yaml \
  --operation=InterpretReplica

# Expected output: 5 replicas (1 Master + 4 Workers)
```

### Testing Status Aggregation  
```bash
# Check SparkApplication status across clusters
karmadactl get sparkapplication spark-ml-pipeline -o yaml

# Should show aggregated status from all member clusters
```

### Testing Health Monitoring
```bash
# Monitor job health across clusters
karmadactl get trainjob pytorch-distributed-training \
  --show-health=true

# Shows health status from Karmada's perspective
```

## Benefits for ML and Spark Communities

### For Kubeflow Users
1. **Seamless Multi-Cluster Training** - Scale training jobs across GPU clusters
2. **Resource Optimization** - Automatic load balancing based on cluster capacity
3. **High Availability** - Automatic failover for training workloads
4. **Cost Management** - Schedule jobs on most cost-effective clusters

### For Spark Users  
1. **Multi-Cloud Deployments** - Run Spark jobs across different cloud providers
2. **Elastic Scaling** - Dynamic resource allocation across cluster boundaries
3. **Data Locality** - Schedule jobs close to data sources
4. **Resource Isolation** - Separate development and production workloads

### For Platform Teams
1. **Unified Management** - Single control plane for all compute workloads
2. **Policy Enforcement** - Consistent resource quotas and access controls
3. **Observability** - Centralized monitoring and logging
4. **Disaster Recovery** - Built-in backup and recovery capabilities

## Integration with Communities

### Kubeflow Integration
- **Documentation** - Added to Kubeflow docs as multi-cluster training guide
- **Examples** - Sample configurations in Kubeflow/training-operator repo
- **Testing** - Integration tests in Kubeflow CI/CD pipeline
- **Workshops** - KubeCon demos and tutorials

### Spark Integration  
- **Operator Enhancement** - Collaboration with Spark Operator maintainers
- **Performance Testing** - Multi-cluster performance benchmarks
- **Best Practices** - Guidelines for multi-cluster Spark deployments
- **Community Presentations** - Spark Summit talks and blog posts

## Next Steps

1. **Performance Optimization** - Tune interpreter logic for large-scale deployments
2. **Advanced Scheduling** - Support for data locality and cross-cluster networking
3. **Monitoring Integration** - Native support for Prometheus metrics aggregation
4. **Security Enhancement** - Cross-cluster RBAC and network policies
5. **Documentation** - Comprehensive guides and troubleshooting docs

## Contributing

To contribute improvements to these interpreters:

1. **Test Changes** - Add test cases to `customizations_tests.yaml`
2. **Validate Logic** - Test with real workloads in multi-cluster setup
3. **Update Docs** - Keep examples and guides current
4. **Community Review** - Get feedback from ML/Spark community members
5. **Performance Testing** - Benchmark changes against existing workloads

For questions and discussions:
- Karmada Slack: #karmada-dev
- Kubeflow Slack: #kubeflow-trainer  
- Spark Community: dev@spark.apache.org