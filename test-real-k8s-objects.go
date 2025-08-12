/*
Copyright 2024 The Karmada Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// This program tests TrainJob and SparkApplication interpreters with real Kubernetes objects
package main

import (
	"fmt"
	"log"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/yaml"

	"github.com/karmada-io/karmada/pkg/resourceinterpreter/customized/declarative/configmanager"
	"github.com/karmada-io/karmada/pkg/resourceinterpreter/customized/declarative/luavm"
	"github.com/karmada-io/karmada/pkg/resourceinterpreter/default/thirdparty"
)

func main() {
	fmt.Println("🚀 Testing TrainJob and SparkApplication Interpreters with Real K8s Objects")

	// Initialize the third-party config manager
	manager := thirdparty.NewThirdPartyConfigManager()
	if !manager.HasSynced() {
		log.Fatal("❌ Config manager failed to sync")
	}
	fmt.Println("✅ Config manager initialized successfully")

	accessors := manager.CustomAccessors()
	vm := luavm.New(false, 10)

	// Test TrainJob
	testTrainJob(accessors, vm)

	// Test SparkApplication  
	testSparkApplication(accessors, vm)

	fmt.Println("🎉 All tests completed successfully!")
}

func testTrainJob(accessors map[schema.GroupVersionKind]configmanager.CustomAccessor, vm *luavm.VM) {
	fmt.Println("\n🤖 Testing TrainJob Interpreter...")

	// Sample TrainJob YAML (realistic PyTorch training job)
	trainJobYAML := `
apiVersion: kubeflow.org/v1alpha1
kind: TrainJob
metadata:
  name: bert-finetuning-job
  namespace: ml-training
  labels:
    framework: pytorch
    model: bert-base
    experiment: sentiment-analysis
spec:
  trainer:
    image: "kubeflow/trainer:pytorch-1.13"
    command: ["python", "-m", "trainer.main"]
  replicaSpecs:
    Master:
      replicas: 1
      restartPolicy: OnFailure
      template:
        metadata:
          labels:
            role: master
            framework: pytorch
        spec:
          containers:
          - name: pytorch
            image: pytorch/pytorch:1.13.0-cuda11.6-cudnn8-devel
            command: ["python", "/workspace/train_bert.py"]
            args: ["--role=master", "--world-size=5", "--epochs=10"]
            resources:
              requests:
                cpu: "4"
                memory: "8Gi"
                nvidia.com/gpu: "1"
              limits:
                cpu: "8"
                memory: "16Gi"
                nvidia.com/gpu: "1"
            env:
            - name: NCCL_DEBUG
              value: "INFO"
            - name: CUDA_VISIBLE_DEVICES
              value: "0"
          nodeSelector:
            accelerator: nvidia-tesla-v100
          tolerations:
          - key: nvidia.com/gpu
            operator: Exists
            effect: NoSchedule
    Worker:
      replicas: 4
      restartPolicy: OnFailure  
      template:
        metadata:
          labels:
            role: worker
            framework: pytorch
        spec:
          containers:
          - name: pytorch
            image: pytorch/pytorch:1.13.0-cuda11.6-cudnn8-devel
            command: ["python", "/workspace/train_bert.py"]
            args: ["--role=worker", "--world-size=5", "--epochs=10"]
            resources:
              requests:
                cpu: "4"
                memory: "8Gi"
                nvidia.com/gpu: "1"
              limits:
                cpu: "8"
                memory: "16Gi"
                nvidia.com/gpu: "1"
            env:
            - name: NCCL_DEBUG
              value: "INFO"
            - name: CUDA_VISIBLE_DEVICES
              value: "0"
          nodeSelector:
            accelerator: nvidia-tesla-v100
          tolerations:
          - key: nvidia.com/gpu
            operator: Exists
            effect: NoSchedule
status:
  conditions:
  - type: "Running"
    status: "True"
    lastTransitionTime: "2024-01-15T10:00:00Z"
    reason: "TrainingStarted"
    message: "Distributed training started successfully"
  replicaStatuses:
    Master:
      Running: 1
    Worker:
      Running: 4
  startTime: "2024-01-15T10:00:00Z"
`

	var trainJob unstructured.Unstructured
	if err := yaml.Unmarshal([]byte(trainJobYAML), &trainJob); err != nil {
		log.Fatalf("❌ Failed to unmarshal TrainJob: %v", err)
	}
	fmt.Println("✅ TrainJob object created from YAML")

	trainJobGVK := schema.GroupVersionKind{
		Group:   "kubeflow.org",
		Version: "v1alpha1",
		Kind:    "TrainJob",
	}

	accessor, exists := accessors[trainJobGVK]
	if !exists {
		log.Fatal("❌ TrainJob accessor not found")
	}
	fmt.Println("✅ TrainJob interpreter accessor found")

	// Use the accessor directly since it implements CustomAccessor interface
	configAccessor := accessor

	// Test replica interpretation
	script := configAccessor.GetReplicaResourceLuaScript()
	if script == "" {
		log.Fatal("❌ TrainJob replica script not found")
	}

	replicas, requirements, err := vm.GetReplicas(&trainJob, script)
	if err != nil {
		log.Fatalf("❌ TrainJob GetReplicas failed: %v", err)
	}

	expectedReplicas := int32(5) // 1 Master + 4 Workers
	if replicas != expectedReplicas {
		log.Fatalf("❌ Expected %d replicas, got %d", expectedReplicas, replicas)
	}
	fmt.Printf("✅ TrainJob replicas correctly calculated: %d\n", replicas)

	// Check resource requirements
	if requirements == nil {
		log.Fatal("❌ TrainJob requirements should not be nil")
	}
	fmt.Printf("✅ TrainJob resource requirements calculated: %+v\n", requirements.ResourceRequest)

	// Test replica revision (scaling)
	revisionScript := configAccessor.GetReplicaRevisionLuaScript()
	if revisionScript == "" {
		log.Fatal("❌ TrainJob revision script not found")  
	}

	revised, err := vm.ReviseReplica(&trainJob, 10, revisionScript) // Scale to 10
	if err != nil {
		log.Fatalf("❌ TrainJob ReviseReplica failed: %v", err)
	}

	// Verify scaling worked
	replicaSpecs, exists, _ := unstructured.NestedMap(revised.Object, "spec", "replicaSpecs")
	if !exists {
		log.Fatal("❌ ReplicaSpecs not found in revised TrainJob")
	}

	totalReplicas := int64(0)
	for _, spec := range replicaSpecs {
		if specMap, ok := spec.(map[string]interface{}); ok {
			if replicas, exists, _ := unstructured.NestedInt64(specMap, "replicas"); exists {
				totalReplicas += replicas
			}
		}
	}

	if totalReplicas != 10 {
		log.Fatalf("❌ Expected 10 total replicas after scaling, got %d", totalReplicas)
	}
	fmt.Printf("✅ TrainJob successfully scaled to %d replicas\n", totalReplicas)

	// Test health interpretation
	healthScript := configAccessor.GetHealthInterpretationLuaScript()
	if healthScript == "" {
		log.Fatal("❌ TrainJob health script not found")
	}

	healthy, err := vm.InterpretHealth(&trainJob, healthScript)
	if err != nil {
		log.Fatalf("❌ TrainJob InterpretHealth failed: %v", err)
	}

	if !healthy {
		log.Fatal("❌ TrainJob should be healthy when running")
	}
	fmt.Println("✅ TrainJob health status correctly interpreted as healthy")
}

func testSparkApplication(accessors map[schema.GroupVersionKind]configmanager.CustomAccessor, vm *luavm.VM) {
	fmt.Println("\n⚡ Testing SparkApplication Interpreter...")

	// Sample SparkApplication YAML (realistic ML pipeline)
	sparkAppYAML := `
apiVersion: sparkoperator.k8s.io/v1beta2
kind: SparkApplication
metadata:
  name: feature-engineering-pipeline
  namespace: data-processing
  labels:
    app: spark-ml-pipeline
    component: feature-engineering
    version: v2.1.0
spec:
  type: Scala
  mode: cluster
  image: "gcr.io/spark-operator/spark:v3.4.0"
  imagePullPolicy: Always
  mainClass: com.company.ml.FeatureEngineeringPipeline
  mainApplicationFile: "s3a://ml-artifacts/feature-pipeline-2.1.0.jar"
  arguments:
  - "--input-path=s3a://raw-data/events/"
  - "--output-path=s3a://processed/features/"
  - "--date=2024-01-15"
  sparkConf:
    "spark.sql.adaptive.enabled": "true"
    "spark.sql.adaptive.coalescePartitions.enabled": "true"
    "spark.kubernetes.allocation.batch.size": "10"
  sparkVersion: "3.4.0"
  restartPolicy:
    type: OnFailure
    onFailureRetries: 3
    onFailureRetryInterval: 10
  dynamicAllocation:
    enabled: true
    initialExecutors: 4
    minExecutors: 2
    maxExecutors: 20
  driver:
    cores: 2
    coreLimit: "2000m"
    memory: "4g"
    memoryOverhead: "1g"
    labels:
      version: "3.4.0"
      component: driver
    serviceAccount: spark-operator
    env:
    - name: AWS_REGION
      value: "us-west-2"
    nodeSelector:
      workload-type: compute-optimized
  executor:
    cores: 4
    coreLimit: "4000m"
    memory: "8g"
    memoryOverhead: "2g"
    instances: 4
    labels:
      version: "3.4.0"
      component: executor
    serviceAccount: spark-operator
    env:
    - name: AWS_REGION
      value: "us-west-2"
    nodeSelector:
      workload-type: memory-optimized
status:
  applicationState:
    state: RUNNING
  driverInfo:
    podName: feature-engineering-pipeline-driver
    webUIServiceName: feature-engineering-pipeline-ui-svc
    webUIPort: 4040
  executionAttempts: 1
  submissionTime: "2024-01-15T14:00:00Z"
  lastSubmissionAttemptTime: "2024-01-15T14:00:00Z"
`

	var sparkApp unstructured.Unstructured
	if err := yaml.Unmarshal([]byte(sparkAppYAML), &sparkApp); err != nil {
		log.Fatalf("❌ Failed to unmarshal SparkApplication: %v", err)
	}
	fmt.Println("✅ SparkApplication object created from YAML")

	sparkAppGVK := schema.GroupVersionKind{
		Group:   "sparkoperator.k8s.io",
		Version: "v1beta2",
		Kind:    "SparkApplication",
	}

	accessor, exists := accessors[sparkAppGVK]
	if !exists {
		log.Fatal("❌ SparkApplication accessor not found")
	}
	fmt.Println("✅ SparkApplication interpreter accessor found")

	// Use the accessor directly since it implements CustomAccessor interface
	configAccessor := accessor

	// Test health interpretation
	healthScript := configAccessor.GetHealthInterpretationLuaScript()
	if healthScript == "" {
		log.Fatal("❌ SparkApplication health script not found")
	}

	healthy, err := vm.InterpretHealth(&sparkApp, healthScript)
	if err != nil {
		log.Fatalf("❌ SparkApplication InterpretHealth failed: %v", err)
	}

	if !healthy {
		log.Fatal("❌ SparkApplication should be healthy when RUNNING")
	}
	fmt.Println("✅ SparkApplication health status correctly interpreted as healthy")

	// Test dependency interpretation
	depScripts := configAccessor.GetDependencyInterpretationLuaScripts()
	if len(depScripts) == 0 {
		log.Fatal("❌ SparkApplication dependency scripts not found")
	}

	dependencies, err := vm.GetDependencies(&sparkApp, depScripts[0])
	if err != nil {
		log.Fatalf("❌ SparkApplication GetDependencies failed: %v", err)
	}

	// Should find ServiceAccount dependencies
	foundServiceAccount := false
	for _, dep := range dependencies {
		if dep.Kind == "ServiceAccount" && dep.Name == "spark-operator" {
			foundServiceAccount = true
			break
		}
	}

	if !foundServiceAccount {
		log.Fatal("❌ Expected ServiceAccount 'spark-operator' dependency not found")
	}
	fmt.Printf("✅ SparkApplication dependencies correctly identified: %d dependencies\n", len(dependencies))

	// Test status reflection  
	statusScript := configAccessor.GetStatusReflectionLuaScript()
	if statusScript == "" {
		log.Fatal("❌ SparkApplication status reflection script not found")
	}

	status, err := vm.ReflectStatus(&sparkApp, statusScript)
	if err != nil {
		log.Fatalf("❌ SparkApplication ReflectStatus failed: %v", err)
	}

	if status == nil {
		log.Fatal("❌ SparkApplication status should not be nil")
	}
	fmt.Println("✅ SparkApplication status reflection successful")
}