package main

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestNormalizeConfigMap(t *testing.T) {
	tests := []struct {
		name     string
		input    *unstructured.Unstructured
		expected *unstructured.Unstructured
	}{
		{
			name: "Normalize CRLF to LF in ConfigMap data",
			input: &unstructured.Unstructured{
				Object: map[string]interface{}{
					"apiVersion": "v1",
					"kind":       "ConfigMap",
					"data": map[string]interface{}{
						"key1": "value1\r\nvalue2\r\n",
						"key2": "value3\nvalue4",
					},
					"binaryData": map[string]interface{}{
						"binKey": "binary\r\ndata",
					},
				},
			},
			expected: &unstructured.Unstructured{
				Object: map[string]interface{}{
					"apiVersion": "v1",
					"kind":       "ConfigMap",
					"data": map[string]interface{}{
						"key1": "value1\nvalue2\n",
						"key2": "value3\nvalue4",
					},
					"binaryData": map[string]interface{}{
						"binKey": "binary\r\ndata",
					},
				},
			},
		},
		{
			name: "Do not touch non-ConfigMap resources",
			input: &unstructured.Unstructured{
				Object: map[string]interface{}{
					"apiVersion": "v1",
					"kind":       "Secret",
					"data": map[string]interface{}{
						"key1": "value1\r\nvalue2\r\n",
					},
				},
			},
			expected: &unstructured.Unstructured{
				Object: map[string]interface{}{
					"apiVersion": "v1",
					"kind":       "Secret",
					"data": map[string]interface{}{
						"key1": "value1\r\nvalue2\r\n",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			NormalizeConfigMap(tt.input)
			inputData, _, _ := unstructured.NestedMap(tt.input.Object, "data")
			expectedData, _, _ := unstructured.NestedMap(tt.expected.Object, "data")
			for k, v := range expectedData {
				if inputData[k] != v {
					t.Errorf("expected key %s to be %q, got %q", k, v, inputData[k])
				}
			}
			inputBin, _, _ := unstructured.NestedMap(tt.input.Object, "binaryData")
			expectedBin, _, _ := unstructured.NestedMap(tt.expected.Object, "binaryData")
			for k, v := range expectedBin {
				if inputBin[k] != v {
					t.Errorf("expected binary key %s to be %q, got %q", k, v, inputBin[k])
				}
			}
		})
	}
}
