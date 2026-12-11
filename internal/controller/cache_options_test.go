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
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var _ = Describe("ManagerCacheOptions", func() {
	It("restricts VM/Pod/Secret informers to canario labels across all namespaces", func() {
		opts := ManagerCacheOptions()
		Expect(opts.ByObject).To(HaveLen(3))
		Expect(opts.DefaultNamespaces).To(BeNil(), "must not hard-code a watch namespace")

		want := LabelAppName + "=" + AppNameCanario
		seen := map[string]bool{}
		for obj, cfg := range opts.ByObject {
			Expect(cfg.Label).NotTo(BeNil())
			Expect(cfg.Label.String()).To(Equal(want))
			Expect(cfg.Namespaces).To(BeNil())
			Expect(cfg.Label.Matches(labels.Set{LabelAppName: AppNameCanario})).To(BeTrue())
			Expect(cfg.Label.Matches(labels.Set{})).To(BeFalse())

			switch o := obj.(type) {
			case *unstructured.Unstructured:
				Expect(o.GroupVersionKind()).To(Equal(schema.GroupVersionKind{
					Group: "kubevirt.io", Version: "v1", Kind: "VirtualMachine",
				}))
				seen["VirtualMachine"] = true
			case *corev1.Pod:
				seen["Pod"] = true
			case *corev1.Secret:
				seen["Secret"] = true
			default:
				_ = obj
				Fail("unexpected ByObject type")
			}
		}
		Expect(seen).To(Equal(map[string]bool{
			"VirtualMachine": true,
			"Pod":            true,
			"Secret":         true,
		}))
	})
})
