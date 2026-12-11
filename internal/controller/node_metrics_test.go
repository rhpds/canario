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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var _ = Describe("parseNodeMetricsUsage", func() {
	It("parses cpu and memory usage per node", func() {
		items := []unstructured.Unstructured{
			*nodeMetricsObj("worker-a", "2500m", "8Gi"),
			*nodeMetricsObj("worker-b", "1", "512Mi"),
		}
		got, err := parseNodeMetricsUsage(items)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(HaveLen(2))
		a := got["worker-a"]
		b := got["worker-b"]
		Expect((&a.CPU).Cmp(resource.MustParse("2500m"))).To(Equal(0))
		Expect((&a.Memory).Cmp(resource.MustParse("8Gi"))).To(Equal(0))
		Expect((&b.CPU).Cmp(resource.MustParse("1"))).To(Equal(0))
		Expect((&b.Memory).Cmp(resource.MustParse("512Mi"))).To(Equal(0))
	})

	It("fails when the list is empty", func() {
		_, err := parseNodeMetricsUsage(nil)
		Expect(err).To(MatchError(ContainSubstring("unable to get node metrics")))
	})

	It("fails when usage fields are missing", func() {
		u := &unstructured.Unstructured{}
		u.SetName("worker-a")
		u.SetAPIVersion("metrics.k8s.io/v1beta1")
		u.SetKind("NodeMetrics")
		_, err := parseNodeMetricsUsage([]unstructured.Unstructured{*u})
		Expect(err).To(MatchError(ContainSubstring("unable to get node metrics")))
		Expect(err.Error()).To(ContainSubstring("worker-a"))
	})
})

var _ = Describe("default node usage ceiling", func() {
	It("defaults to 0.80 for usage-based placement", func() {
		Expect(defaultNodeUsageCeiling).To(Equal(0.80))
	})
})

func nodeMetricsObj(name, cpu, memory string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "metrics.k8s.io/v1beta1",
			"kind":       "NodeMetrics",
			"metadata": map[string]interface{}{
				"name": name,
			},
			"usage": map[string]interface{}{
				"cpu":    cpu,
				"memory": memory,
			},
		},
	}
	return u
}
