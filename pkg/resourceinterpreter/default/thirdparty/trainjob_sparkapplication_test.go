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

	"k8s.io/apimachinery/pkg/runtime/schema"

	configv1alpha1 "github.com/karmada-io/karmada/pkg/apis/config/v1alpha1"
)

func TestTrainJobSparkApplicationSupport(t *testing.T) {
	manager := NewThirdPartyConfigManager()
	
	// Wait for config to be loaded
	if !manager.HasSynced() {
		t.Error("Config manager should have synced")
		return
	}
	
	accessors := manager.CustomAccessors()
	
	// Test TrainJob interpreter
	trainJobGVK := schema.GroupVersionKind{
		Group:   "trainer.kubeflow.org",
		Version: "v1alpha1",
		Kind:    "TrainJob",
	}
	
	trainJobAccessor, exists := accessors[trainJobGVK]
	if !exists {
		t.Errorf("TrainJob interpreter not found for GVK: %v", trainJobGVK)
	} else {
		// Test that required operations are supported
		testOperations := []configv1alpha1.InterpreterOperation{
			configv1alpha1.InterpreterOperationInterpretReplica,
			configv1alpha1.InterpreterOperationReviseReplica,
			configv1alpha1.InterpreterOperationAggregateStatus,
			configv1alpha1.InterpreterOperationInterpretHealth,
			configv1alpha1.InterpreterOperationInterpretDependency,
			configv1alpha1.InterpreterOperationInterpretStatus,
		}
		
		for _, op := range testOperations {
			switch op {
			case configv1alpha1.InterpreterOperationInterpretReplica:
				if script := trainJobAccessor.GetReplicaResourceLuaScript(); script == "" {
					t.Errorf("TrainJob missing replica resource script")
				}
			case configv1alpha1.InterpreterOperationReviseReplica:
				if script := trainJobAccessor.GetReplicaRevisionLuaScript(); script == "" {
					t.Errorf("TrainJob missing replica revision script")
				}
			case configv1alpha1.InterpreterOperationAggregateStatus:
				if script := trainJobAccessor.GetStatusAggregationLuaScript(); script == "" {
					t.Errorf("TrainJob missing status aggregation script")
				}
			case configv1alpha1.InterpreterOperationInterpretHealth:
				if script := trainJobAccessor.GetHealthInterpretationLuaScript(); script == "" {
					t.Errorf("TrainJob missing health interpretation script")
				}
			case configv1alpha1.InterpreterOperationInterpretDependency:
				if scripts := trainJobAccessor.GetDependencyInterpretationLuaScripts(); len(scripts) == 0 {
					t.Errorf("TrainJob missing dependency interpretation scripts")
				}
			case configv1alpha1.InterpreterOperationInterpretStatus:
				if script := trainJobAccessor.GetStatusReflectionLuaScript(); script == "" {
					t.Errorf("TrainJob missing status reflection script")
				}
			}
		}
	}
	
	// Test SparkApplication interpreter
	sparkAppGVK := schema.GroupVersionKind{
		Group:   "sparkoperator.k8s.io",
		Version: "v1beta2",
		Kind:    "SparkApplication",
	}
	
	sparkAccessor, exists := accessors[sparkAppGVK]
	if !exists {
		t.Errorf("SparkApplication interpreter not found for GVK: %v", sparkAppGVK)
	} else {
		// Test core operations for SparkApplication
		if script := sparkAccessor.GetHealthInterpretationLuaScript(); script == "" {
			t.Errorf("SparkApplication missing health interpretation script")
		}
		
		if script := sparkAccessor.GetStatusReflectionLuaScript(); script == "" {
			t.Errorf("SparkApplication missing status reflection script")
		}
		
		if script := sparkAccessor.GetStatusAggregationLuaScript(); script == "" {
			t.Errorf("SparkApplication missing status aggregation script")
		}
		
		if scripts := sparkAccessor.GetDependencyInterpretationLuaScripts(); len(scripts) == 0 {
			t.Errorf("SparkApplication missing dependency interpretation scripts")
		}
		
		if script := sparkAccessor.GetRetentionLuaScript(); script == "" {
			t.Errorf("SparkApplication missing retention script")
		}
	}
	
	t.Logf("Successfully validated TrainJob and SparkApplication interpreter configurations")
}