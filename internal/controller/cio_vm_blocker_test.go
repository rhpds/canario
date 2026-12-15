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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var _ = Describe("CioVM blocker detail helpers", func() {
	It("joins base message with detail parts", func() {
		Expect(joinCioVMDetail("CioVM Starting", "VMI phase=Scheduling", "FailedMapVolume: rados -108")).
			To(Equal("CioVM Starting; VMI phase=Scheduling; FailedMapVolume: rados -108"))
		Expect(joinCioVMDetail("CioVM Starting")).To(Equal("CioVM Starting"))
		Expect(joinCioVMDetail("CioVM Starting", "", "  ")).To(Equal("CioVM Starting"))
	})

	It("reads false condition reason/message from unstructured", func() {
		vm := &unstructured.Unstructured{Object: map[string]interface{}{
			"status": map[string]interface{}{
				"conditions": []interface{}{
					map[string]interface{}{
						"type":    "Ready",
						"status":  "False",
						"reason":  "GuestNotRunning",
						"message": "Guest VM is not reported as running",
					},
				},
			},
		}}
		Expect(unstructuredFalseConditionDetail(vm, "Ready")).
			To(ContainSubstring("Ready=False:GuestNotRunning"))
		Expect(unstructuredFalseConditionDetail(vm, "Ready")).
			To(ContainSubstring("Guest VM is not reported as running"))
	})

	It("summarizes VMI phase", func() {
		vmi := &unstructured.Unstructured{Object: map[string]interface{}{
			"status": map[string]interface{}{"phase": "Scheduling"},
		}}
		Expect(vmiPhaseDetail(vmi)).To(Equal("VMI phase=Scheduling"))
		Expect(vmiPhaseDetail(nil)).To(Equal(""))
	})

	It("summarizes virt-launcher waiting state", func() {
		pod := &corev1.Pod{
			Status: corev1.PodStatus{
				Phase: corev1.PodPending,
				ContainerStatuses: []corev1.ContainerStatus{{
					Name: "compute",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "ContainerCreating",
							Message: "waiting for volumes",
						},
					},
				}},
			},
		}
		got := virtLauncherPodDetail(pod)
		Expect(got).To(ContainSubstring("virt-launcher Pending"))
		Expect(got).To(ContainSubstring("ContainerCreating"))
		Expect(got).To(ContainSubstring("waiting for volumes"))
	})

	It("prefers warning events like FailedMapVolume", func() {
		evs := []corev1.Event{
			{Reason: "SuccessfulAttachVolume", Message: "ok", Type: corev1.EventTypeNormal},
			{
				Reason: "FailedMapVolume",
				Type:   corev1.EventTypeWarning,
				Message: `MapVolume.SetUpDevice failed: rados: ret=-108, Cannot send after transport endpoint shutdown`,
				LastTimestamp: metav1.Now(),
			},
		}
		got := warningEventDetail(evs)
		Expect(got).To(ContainSubstring("FailedMapVolume"))
		Expect(got).To(ContainSubstring("ret=-108"))
		Expect(len(got)).To(BeNumerically("<=", cioVMDetailMaxLen+len("FailedMapVolume: ")))
	})
})
