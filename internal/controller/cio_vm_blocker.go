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
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const cioVMDetailMaxLen = 160

var virtualMachineInstanceGVK = schema.GroupVersionKind{
	Group:   "kubevirt.io",
	Version: "v1",
	Kind:    "VirtualMachineInstance",
}

func joinCioVMDetail(base string, parts ...string) string {
	out := strings.TrimSpace(base)
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if out == "" {
			out = p
			continue
		}
		out = out + "; " + p
	}
	return out
}

func truncateDetail(s string, max int) string {
	s = strings.TrimSpace(s)
	if max < 1 || len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

// unstructuredFalseConditionDetail returns "Type=False:Reason: message" for the
// first matching false condition (preferTypes order, else first false).
func unstructuredFalseConditionDetail(obj *unstructured.Unstructured, preferTypes ...string) string {
	if obj == nil {
		return ""
	}
	conds, found, err := unstructured.NestedSlice(obj.Object, "status", "conditions")
	if err != nil || !found {
		return ""
	}
	byType := map[string]map[string]interface{}{}
	var firstFalse map[string]interface{}
	for _, raw := range conds {
		m, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		status, _, _ := unstructured.NestedString(m, "status")
		if status == "True" {
			continue
		}
		t, _, _ := unstructured.NestedString(m, "type")
		if t != "" {
			byType[t] = m
		}
		if firstFalse == nil {
			firstFalse = m
		}
	}
	var chosen map[string]interface{}
	for _, t := range preferTypes {
		if m, ok := byType[t]; ok {
			chosen = m
			break
		}
	}
	if chosen == nil {
		chosen = firstFalse
	}
	if chosen == nil {
		return ""
	}
	t, _, _ := unstructured.NestedString(chosen, "type")
	reason, _, _ := unstructured.NestedString(chosen, "reason")
	msg, _, _ := unstructured.NestedString(chosen, "message")
	status, _, _ := unstructured.NestedString(chosen, "status")
	if status == "" {
		status = "False"
	}
	head := t + "=" + status
	if reason != "" {
		head = head + ":" + reason
	}
	msg = truncateDetail(msg, cioVMDetailMaxLen)
	if msg == "" {
		return head
	}
	return head + ": " + msg
}

func vmiPhaseDetail(vmi *unstructured.Unstructured) string {
	if vmi == nil {
		return ""
	}
	phase, _, _ := unstructured.NestedString(vmi.Object, "status", "phase")
	if phase == "" {
		return ""
	}
	return "VMI phase=" + phase
}

func virtLauncherPodDetail(pod *corev1.Pod) string {
	if pod == nil {
		return ""
	}
	parts := []string{"virt-launcher " + string(pod.Status.Phase)}
	for _, cs := range pod.Status.ContainerStatuses {
		if cs.State.Waiting == nil {
			continue
		}
		w := cs.State.Waiting
		bit := w.Reason
		if bit == "" {
			bit = "Waiting"
		}
		if w.Message != "" {
			bit = bit + ": " + truncateDetail(w.Message, cioVMDetailMaxLen)
		}
		parts = append(parts, bit)
		break
	}
	for _, c := range pod.Status.Conditions {
		if c.Status == corev1.ConditionTrue {
			continue
		}
		if c.Type == corev1.PodScheduled && c.Reason != "" {
			parts = append(parts, string(c.Type)+"="+string(c.Status)+":"+c.Reason)
			if c.Message != "" {
				parts[len(parts)-1] = parts[len(parts)-1] + ": " + truncateDetail(c.Message, cioVMDetailMaxLen)
			}
			break
		}
	}
	if len(parts) == 1 && pod.Status.Phase == "" {
		return ""
	}
	return strings.Join(parts, " ")
}

func warningEventDetail(events []corev1.Event) string {
	var best *corev1.Event
	for i := range events {
		ev := &events[i]
		if ev.Type != corev1.EventTypeWarning {
			continue
		}
		if best == nil {
			best = ev
			continue
		}
		// Prefer FailedMapVolume / FailedMount / FailedAttachVolume over generic warnings.
		if isVolumeFailReason(ev.Reason) && !isVolumeFailReason(best.Reason) {
			best = ev
			continue
		}
		if ev.LastTimestamp.After(best.LastTimestamp.Time) {
			best = ev
		}
	}
	if best == nil {
		return ""
	}
	msg := truncateDetail(best.Message, cioVMDetailMaxLen)
	if msg == "" {
		return best.Reason
	}
	return best.Reason + ": " + msg
}

func isVolumeFailReason(reason string) bool {
	switch reason {
	case "FailedMapVolume", "FailedMount", "FailedAttachVolume", "FailedBinding":
		return true
	default:
		return false
	}
}

// enrichCioVMPendingMessage appends VMI / virt-launcher / event blockers to a Pending observe message.
func (r *CanarioRunReconciler) enrichCioVMPendingMessage(ctx context.Context, namespace string, vm *unstructured.Unstructured, msg string) string {
	if vm == nil {
		return msg
	}
	detail := r.cioVMBlockerDetail(ctx, namespace, vm)
	return joinCioVMDetail(msg, detail)
}

func (r *CanarioRunReconciler) cioVMBlockerDetail(ctx context.Context, namespace string, vm *unstructured.Unstructured) string {
	parts := []string{
		unstructuredFalseConditionDetail(vm, "Ready", "Failure", "Paused"),
	}

	vmi := &unstructured.Unstructured{}
	vmi.SetGroupVersionKind(virtualMachineInstanceGVK)
	if err := r.Get(ctx, client.ObjectKey{Namespace: namespace, Name: vm.GetName()}, vmi); err == nil {
		parts = append(parts, vmiPhaseDetail(vmi))
		parts = append(parts, unstructuredFalseConditionDetail(vmi, "Ready", "LiveMigratable", "Synchronized"))
	} else if !apierrors.IsNotFound(err) {
		parts = append(parts, fmt.Sprintf("VMI get error: %v", err))
	}

	pods := &corev1.PodList{}
	if err := r.List(ctx, pods,
		client.InNamespace(namespace),
		client.MatchingLabels{"vm.kubevirt.io/name": vm.GetName()},
	); err == nil {
		var launcher *corev1.Pod
		for i := range pods.Items {
			p := &pods.Items[i]
			if p.DeletionTimestamp != nil {
				continue
			}
			launcher = p
			break
		}
		if launcher != nil {
			parts = append(parts, virtLauncherPodDetail(launcher))
			parts = append(parts, warningEventDetail(r.listPodWarningEvents(ctx, namespace, launcher.Name)))
		}
	}

	return joinCioVMDetail("", parts...)
}

func (r *CanarioRunReconciler) listPodWarningEvents(ctx context.Context, namespace, podName string) []corev1.Event {
	reader := r.eventReader()
	evs := &corev1.EventList{}
	err := reader.List(ctx, evs, &client.ListOptions{
		Namespace:     namespace,
		FieldSelector: fields.OneTermEqualSelector("involvedObject.name", podName),
	})
	if err != nil {
		return nil
	}
	return evs.Items
}

func (r *CanarioRunReconciler) eventReader() client.Reader {
	if r.APIReader != nil {
		return r.APIReader
	}
	return r.Client
}
