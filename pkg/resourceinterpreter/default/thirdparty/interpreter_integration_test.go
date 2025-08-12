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

package thirdparty

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/yaml"

	"github.com/karmada-io/karmada/pkg/resourceinterpreter/customized/declarative/luavm"
)

func TestTrainJobInterpreterFunctions(t *testing.T) {
	// Sample TrainJob for testing (using exact test data structure)
	trainJobYAML := `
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
`

	var trainJob unstructured.Unstructured
	err := yaml.Unmarshal([]byte(trainJobYAML), &trainJob)
	if err != nil {
		t.Fatalf("Failed to unmarshal TrainJob: %v", err)
	}

	manager := NewThirdPartyConfigManager()
	accessors := manager.CustomAccessors()
	
	trainJobGVK := schema.GroupVersionKind{
		Group:   "trainer.kubeflow.org",
		Version: "v1alpha1", 
		Kind:    "TrainJob",
	}
	
	accessor, exists := accessors[trainJobGVK]
	if !exists {
		t.Fatalf("TrainJob accessor not found")
	}
	
	vm := luavm.New(false, 10)
	
	// Test replica interpretation
	t.Run("TrainJob Replica Interpretation", func(t *testing.T) {
		script := accessor.GetReplicaResourceLuaScript()
		if script == "" {
			t.Fatal("No replica resource script found")
		}
		
		replicas, requirements, err := vm.GetReplicas(&trainJob, script)
		if err != nil {
			t.Fatalf("GetReplicas failed: %v", err)
		}
		
		if replicas != 4 { // 3 Workers + 1 PS
			t.Errorf("Expected 4 replicas, got %d", replicas)
		}
		
		// Verify requirements contain expected resources
		if requirements == nil {
			t.Error("Requirements should not be nil")
		}
		
		t.Logf("TrainJob replicas: %d, requirements: %+v", replicas, requirements)
	})
	
	// Test replica revision
	t.Run("TrainJob Replica Revision", func(t *testing.T) {
		script := accessor.GetReplicaRevisionLuaScript()
		if script == "" {
			t.Fatal("No replica revision script found")
		}
		
		revised, err := vm.ReviseReplica(&trainJob, 6, script) // Scale to 6 replicas
		if err != nil {
			t.Fatalf("ReviseReplica failed: %v", err)
		}
		
		if revised == nil {
			t.Fatal("Revised object should not be nil")
		}
		
		// Verify scaling worked
		replicaSpecs, exists, _ := unstructured.NestedMap(revised.Object, "spec", "replicaSpecs")
		if !exists {
			t.Fatal("ReplicaSpecs not found in revised object")
		}
		
		totalReplicas := 0
		for _, spec := range replicaSpecs {
			if specMap, ok := spec.(map[string]interface{}); ok {
				if replicas, exists, _ := unstructured.NestedInt64(specMap, "replicas"); exists {
					totalReplicas += int(replicas)
				}
			}
		}
		
		if totalReplicas != 6 {
			t.Errorf("Expected total replicas to be 6, got %d", totalReplicas)
		}
		
		t.Logf("TrainJob successfully scaled to %d replicas", totalReplicas)
	})
}

func TestSparkApplicationInterpreterFunctions(t *testing.T) {
	// Sample SparkApplication for testing
	sparkAppYAML := `
apiVersion: sparkoperator.k8s.io/v1beta2
kind: SparkApplication
metadata:
  name: spark-pi
  namespace: default
spec:
  driver:
    cores: 1
    memory: "512m"
    serviceAccount: spark-operator
  executor:
    cores: 1
    instances: 2
    memory: "512m"
status:
  applicationState:
    state: RUNNING
`

	var sparkApp unstructured.Unstructured
	err := yaml.Unmarshal([]byte(sparkAppYAML), &sparkApp)
	if err != nil {
		t.Fatalf("Failed to unmarshal SparkApplication: %v", err)
	}

	manager := NewThirdPartyConfigManager()
	accessors := manager.CustomAccessors()
	
	sparkAppGVK := schema.GroupVersionKind{
		Group:   "sparkoperator.k8s.io",
		Version: "v1beta2",
		Kind:    "SparkApplication",
	}
	
	accessor, exists := accessors[sparkAppGVK]
	if !exists {
		t.Fatalf("SparkApplication accessor not found")
	}
	
	vm := luavm.New(false, 10)
	
	// Test health interpretation
	t.Run("SparkApplication Health Interpretation", func(t *testing.T) {
		script := accessor.GetHealthInterpretationLuaScript()
		if script == "" {
			t.Fatal("No health interpretation script found")
		}
		
		healthy, err := vm.InterpretHealth(&sparkApp, script)
		if err != nil {
			t.Fatalf("InterpretHealth failed: %v", err)
		}
		
		if !healthy {
			t.Error("SparkApplication should be healthy when RUNNING")
		}
		
		t.Logf("SparkApplication health status: %t", healthy)
	})
	
	// Test dependency interpretation
	t.Run("SparkApplication Dependency Interpretation", func(t *testing.T) {
		scripts := accessor.GetDependencyInterpretationLuaScripts()
		if len(scripts) == 0 {
			t.Fatal("No dependency interpretation scripts found")
		}
		
		dependencies, err := vm.GetDependencies(&sparkApp, scripts[0])
		if err != nil {
			t.Fatalf("GetDependencies failed: %v", err)
		}
		
		// Should find the ServiceAccount dependency
		found := false
		for _, dep := range dependencies {
			if dep.Kind == "ServiceAccount" && dep.Name == "spark-operator" {
				found = true
				break
			}
		}
		
		if !found {
			t.Error("Expected ServiceAccount 'spark-operator' dependency not found")
		}
		
		t.Logf("SparkApplication dependencies: %+v", dependencies)
	})
}

func TestInterpreterConfigurationValidity(t *testing.T) {
	manager := NewThirdPartyConfigManager()
	accessors := manager.CustomAccessors()
	
	// Test that our configurations are properly loaded
	expectedConfigs := map[schema.GroupVersionKind]string{
		{Group: "trainer.kubeflow.org", Version: "v1alpha1", Kind: "TrainJob"}:               "TrainJob",
		{Group: "sparkoperator.k8s.io", Version: "v1beta2", Kind: "SparkApplication"}:        "SparkApplication",
	}
	
	for gvk, name := range expectedConfigs {
		t.Run(name+" Configuration", func(t *testing.T) {
			accessor, exists := accessors[gvk]
			if !exists {
				t.Fatalf("%s configuration not loaded for GVK: %v", name, gvk)
			}
			
			// Verify at least one operation is supported
			hasOperation := false
			if accessor.GetHealthInterpretationLuaScript() != "" {
				hasOperation = true
			}
			if accessor.GetStatusReflectionLuaScript() != "" {
				hasOperation = true
			}
			if accessor.GetStatusAggregationLuaScript() != "" {
				hasOperation = true
			}
			if len(accessor.GetDependencyInterpretationLuaScripts()) > 0 {
				hasOperation = true
			}
			
			if !hasOperation {
				t.Errorf("%s has no supported operations", name)
			}
			
			t.Logf("%s configuration loaded successfully", name)
		})
	}
}