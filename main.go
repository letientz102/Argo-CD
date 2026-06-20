package main

import (
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// NormalizeConfigMap normalizes line endings (converting \r\n to \n) for ConfigMap data string values.
func NormalizeConfigMap(un *unstructured.Unstructured) {
	if un == nil {
		return
	}
	if un.GetKind() != "ConfigMap" || un.GetAPIVersion() != "v1" {
		return
	}
	data, exists, err := unstructured.NestedMap(un.Object, "data")
	if err != nil || !exists || data == nil {
		return
	}
	for k, v := range data {
		if valStr, ok := v.(string); ok {
			data[k] = strings.ReplaceAll(valStr, "\r\n", "\n")
		}
	}
	_ = unstructured.SetNestedMap(un.Object, data, "data")
}

func main() {
	fmt.Println("Argo CD ConfigMap Normalizer")
}
