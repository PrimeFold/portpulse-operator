/*
Copyright 2026.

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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	gatewayv1alpha1 "github.com/PrimeFold/portpulse-operator/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

var _ = Describe("PortPulseGateway Controller", func() {
	Context("When reconciling a resource", func() {
		const (
			resourceName      = "test-resource"
			resourceNamespace = "default"
		)

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: resourceNamespace,
		}

		portpulsegateway := &gatewayv1alpha1.PortPulseGateway{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind PortPulseGateway")
			err := k8sClient.Get(ctx, typeNamespacedName, portpulsegateway)
			if err != nil && errors.IsNotFound(err) {
				resource := &gatewayv1alpha1.PortPulseGateway{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: resourceNamespace,
					},
					Spec: gatewayv1alpha1.PortPulseGatewaySpec{
						Replicas:     2,
						Port:         8080,
						RateLimitRPS: 100,
						Image:        "nginx:alpine",
						UpstreamURL:  "http://backend.default.svc.cluster.local:9000",
					},
					// TODO(user): Specify other spec details if needed.
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &gatewayv1alpha1.PortPulseGateway{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance PortPulseGateway")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())

			controllerReconciler := &PortPulseGatewayReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}
			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &PortPulseGatewayReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})

			Expect(err).NotTo(HaveOccurred())
			// TODO(user): Add more specific assertions depending on your controller's reconciliation logic.
			// Example: If you expect a certain status condition after reconciliation, verify it here.
			var deploy appsv1.Deployment
			Expect(k8sClient.Get(ctx, typeNamespacedName, &deploy)).To(Succeed())
			Expect(*deploy.Spec.Replicas).To(Equal(int32(2)))

			Expect(deploy.Spec.Template.Spec.Containers[0].Env).To(ContainElement(corev1.EnvVar{
				Name:  "PORTPULSE_UPSTREAM_URL",
				Value: "http://backend.default.svc.cluster.local:9000",
			}))

			var svc corev1.Service
			Expect(k8sClient.Get(ctx, typeNamespacedName, &svc)).To(Succeed())
			Expect(svc.Spec.Ports[0].Port).To(Equal(int32(8080)))

			var gw gatewayv1alpha1.PortPulseGateway
			Expect(k8sClient.Get(ctx, typeNamespacedName, &gw)).To(Succeed())
			Expect(controllerutil.ContainsFinalizer(&gw, "gateway.primefold.dev/finalizer")).To(BeTrue())
		})
	})
})
