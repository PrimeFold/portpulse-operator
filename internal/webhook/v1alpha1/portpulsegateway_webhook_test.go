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

package v1alpha1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	gatewayv1alpha1 "github.com/PrimeFold/portpulse-operator/api/v1alpha1"
	// TODO (user): Add any additional imports if needed
)

var _ = Describe("PortPulseGateway Webhook", func() {
	var (
		obj       *gatewayv1alpha1.PortPulseGateway
		oldObj    *gatewayv1alpha1.PortPulseGateway
		validator PortPulseGatewayValidator
		defaulter PortPulseGatewayDefaulter
	)

	BeforeEach(func() {
		obj = &gatewayv1alpha1.PortPulseGateway{}
		oldObj = &gatewayv1alpha1.PortPulseGateway{}
		validator = PortPulseGatewayValidator{}
		Expect(validator).NotTo(BeNil(), "Expected validator to be initialized")
		defaulter = PortPulseGatewayDefaulter{}
		Expect(defaulter).NotTo(BeNil(), "Expected defaulter to be initialized")
		Expect(oldObj).NotTo(BeNil(), "Expected oldObj to be initialized")
		Expect(obj).NotTo(BeNil(), "Expected obj to be initialized")
	})

	AfterEach(func() {
		// TODO (user): Add any teardown logic common to all tests
	})

	Context("When creating PortPulseGateway under Defaulting Webhook", func() {
		// TODO (user): Add logic for defaulting webhooks

		It("Should apply defaults when fields are empty : ", func() {
			Expect(defaulter.Default(ctx, obj)).To(Succeed())
			Expect(obj.Spec.Image).To(Equal("portpulse:v1"))
			Expect(obj.Spec.Port).To(Equal(int32(8080)))
			Expect(obj.Spec.Replicas).To(Equal(int32(1)))
			Expect(obj.Spec.UpstreamURL).To(Equal("http://web.default.svc.cluster.local:80"))

		})
		// })
	})

	Context("When creating or updating PortPulseGateway under Validating Webhook", func() {
		// TODO (user): Add logic for validating webhooks
		// Example:
		It("Should deny privileged port < 1024", func() {
			obj.Spec = gatewayv1alpha1.PortPulseGatewaySpec{Replicas: 1, Port: 80, RateLimitRPS: 20}
			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
		})

		It("Should deny rateLimitRPS < 10 * replicas", func() {
			obj.Spec = gatewayv1alpha1.PortPulseGatewaySpec{Replicas: 2, Port: 8080, RateLimitRPS: 5}
			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).To(HaveOccurred())
		})

		It("Should admit valid spec on creation", func() {
			obj.Spec = gatewayv1alpha1.PortPulseGatewaySpec{Replicas: 2, Port: 8080, RateLimitRPS: 20, UpstreamURL: "http://web.default.svc.cluster.local:80"}
			_, err := validator.ValidateCreate(ctx, obj)
			Expect(err).NotTo(HaveOccurred())
		})

		It("Should deny changing port on update", func() {
			oldObj.Spec = gatewayv1alpha1.PortPulseGatewaySpec{Replicas: 1, Port: 8080, RateLimitRPS: 20}
			obj.Spec = gatewayv1alpha1.PortPulseGatewaySpec{Replicas: 1, Port: 9090, RateLimitRPS: 20, UpstreamURL: "not-a-url"}
			_, err := validator.ValidateUpdate(ctx, oldObj, obj)
			Expect(err).To(HaveOccurred())
		})

	})
})
