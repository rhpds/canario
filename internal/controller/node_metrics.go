/*
Copyright 2026 Red Hat Demo Platform.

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

package controller

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var nodeMetricsListGVK = schema.GroupVersionKind{
	Group:   "metrics.k8s.io",
	Version: "v1beta1",
	Kind:    "NodeMetricsList",
}

// nodeMetricsUsage returns per-node CPU/memory usage from metrics.k8s.io.
// On any failure it returns an error starting with "unable to get node metrics"
// (no pod-list fallback — that path OOMs on large clusters).
func (r *CanarioRunReconciler) nodeMetricsUsage(ctx context.Context) (map[string]resourcePair, error) {
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(nodeMetricsListGVK)
	if err := r.List(ctx, list); err != nil {
		return nil, fmt.Errorf("unable to get node metrics: %w", err)
	}
	return parseNodeMetricsUsage(list.Items)
}

func parseNodeMetricsUsage(items []unstructured.Unstructured) (map[string]resourcePair, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("unable to get node metrics: empty NodeMetrics list")
	}
	out := make(map[string]resourcePair, len(items))
	for i := range items {
		name := items[i].GetName()
		if name == "" {
			return nil, fmt.Errorf("unable to get node metrics: NodeMetrics missing metadata.name")
		}
		usage, found, err := unstructured.NestedMap(items[i].Object, "usage")
		if err != nil || !found || usage == nil {
			return nil, fmt.Errorf("unable to get node metrics: %s missing usage", name)
		}
		cpu, err := quantityFromUsage(usage, "cpu")
		if err != nil {
			return nil, fmt.Errorf("unable to get node metrics: %s cpu: %w", name, err)
		}
		mem, err := quantityFromUsage(usage, "memory")
		if err != nil {
			return nil, fmt.Errorf("unable to get node metrics: %s memory: %w", name, err)
		}
		out[name] = resourcePair{CPU: cpu, Memory: mem}
	}
	return out, nil
}

func quantityFromUsage(usage map[string]interface{}, key string) (resource.Quantity, error) {
	raw, ok := usage[key]
	if !ok || raw == nil {
		return resource.Quantity{}, fmt.Errorf("missing %s", key)
	}
	s, ok := raw.(string)
	if !ok {
		s = fmt.Sprint(raw)
	}
	if s == "" {
		return resource.Quantity{}, fmt.Errorf("missing %s", key)
	}
	return resource.ParseQuantity(s)
}
