/*
Copyright 2026 The Crossplane Authors.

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

// The controller watches namespaces labelled for onboarding and creates a
// ServiceStorage XR in each of them.
package main

import (
	"context"
	"os"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"github.com/crossplane-contrib/xrd-gen/examples/namespace-onboarding/api/v1alpha1"
)

const (
	onboardLabel     = "platform.example.org/onboard"
	regionAnnotation = "platform.example.org/region"
)

type NamespaceReconciler struct {
	client.Client
}

func (r *NamespaceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx)

	var ns corev1.Namespace
	if err := r.Get(ctx, req.NamespacedName, &ns); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	storage := &v1alpha1.ServiceStorage{}
	storage.Name = "storage"
	storage.Namespace = ns.Name

	result, err := controllerutil.CreateOrUpdate(ctx, r.Client, storage, func() error {
		storage.Spec.ServiceName = ns.Name
		if region, ok := ns.Annotations[regionAnnotation]; ok {
			storage.Spec.Region = region
		}
		return nil
	})
	if err != nil {
		return ctrl.Result{}, err
	}

	log.Info("reconciled ServiceStorage", "result", result)
	return ctrl.Result{}, nil
}

func main() {
	ctrl.SetLogger(zap.New())

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		panic(err)
	}
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		panic(err)
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{Scheme: scheme})
	if err != nil {
		panic(err)
	}

	onboarded := predicate.NewPredicateFuncs(func(obj client.Object) bool {
		return obj.GetLabels()[onboardLabel] == "true"
	})

	err = ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Namespace{}, builder.WithPredicates(onboarded)).
		Complete(&NamespaceReconciler{Client: mgr.GetClient()})
	if err != nil {
		panic(err)
	}

	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		os.Exit(1)
	}
}
