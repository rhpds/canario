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
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// LabelAppName is applied to canario-owned objects (CioVMs, cloud-init secrets).
	LabelAppName = "app.kubernetes.io/name"
	// AppNameCanario is the LabelAppName value for canario-managed objects.
	AppNameCanario = "canario"
)

// CanarioAppLabelSelector matches objects labeled as canario-managed.
// Used for manager cache narrowing; namespaces stay unrestricted so Runs can live anywhere.
func CanarioAppLabelSelector() labels.Selector {
	return labels.SelectorFromSet(labels.Set{LabelAppName: AppNameCanario})
}

// ManagerCacheOptions restricts heavy informers to canario-labeled objects.
// VirtualMachine Owns() / virt-launcher Pod lists would otherwise cache the
// whole cluster. Namespaces stay unrestricted so Runs may live anywhere.
func ManagerCacheOptions() cache.Options {
	sel := CanarioAppLabelSelector()
	return cache.Options{
		ByObject: map[client.Object]cache.ByObject{
			newVirtualMachineForWatch(): {Label: sel},
			&corev1.Pod{}:               {Label: sel},
			&corev1.Secret{}:            {Label: sel},
		},
	}
}
