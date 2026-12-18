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
	"context"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"net/url"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	gatewayv1alpha1 "github.com/PrimeFold/portpulse-operator/api/v1alpha1"
)

// nolint:unused
// log is for logging in this package.
var portpulsegatewaylog = logf.Log.WithName("portpulsegateway-resource")

// SetupPortPulseGatewayWebhookWithManager registers the webhook for PortPulseGateway in the manager.
func SetupPortPulseGatewayWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &gatewayv1alpha1.PortPulseGateway{}).
		WithValidator(&PortPulseGatewayValidator{}).
		WithDefaulter(&PortPulseGatewayDefaulter{}).
		Complete()
}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// +kubebuilder:webhook:path=/mutate-gateway-primefold-dev-v1alpha1-portpulsegateway,mutating=true,failurePolicy=fail,sideEffects=None,groups=gateway.primefold.dev,resources=portpulsegateways,verbs=create;update,versions=v1alpha1,name=mportpulsegateway-v1alpha1.kb.io,admissionReviewVersions=v1

// PortPulseGatewayDefaulter struct is responsible for setting default values on the custom resource of the
// Kind PortPulseGateway when those are created or updated.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as it is used only for temporary operations and does not need to be deeply copied.
type PortPulseGatewayDefaulter struct {
	// TODO(user): Add more fields as needed for defaulting
}

// Default implements admission.Defaulter so a webhook will be registered for the Kind PortPulseGateway.
func (d *PortPulseGatewayDefaulter) Default(_ context.Context, obj *gatewayv1alpha1.PortPulseGateway) error {
	portpulsegatewaylog.Info("Defaulting for PortPulseGateway", "name", obj.GetName())

	// TODO(user): fill in your defaulting logic.
	portpulsegatewaylog.Info("Defaulting for PortPulseGateway", "name", obj.GetName())
	if obj.Spec.Image == "" {
		obj.Spec.Image = "portpulse:v1"
	}
	if obj.Spec.Port == 0 {
		obj.Spec.Port = 8080
	}
	if obj.Spec.Replicas == 0 {
		obj.Spec.Replicas = 1
	}
	if obj.Spec.UpstreamURL == "" {
		obj.Spec.UpstreamURL = "http://web.default.svc.cluster.local:80"
	}

	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
// NOTE: If you want to customise the 'path', use the flags '--defaulting-path' or '--validation-path'.
// +kubebuilder:webhook:path=/validate-gateway-primefold-dev-v1alpha1-portpulsegateway,mutating=false,failurePolicy=fail,sideEffects=None,groups=gateway.primefold.dev,resources=portpulsegateways,verbs=create;update,versions=v1alpha1,name=vportpulsegateway-v1alpha1.kb.io,admissionReviewVersions=v1

// PortPulseGatewayValidator struct is responsible for validating the PortPulseGateway resource
// when it is created, updated, or deleted.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as this struct is used only for temporary operations and does not need to be deeply copied.
type PortPulseGatewayValidator struct {
	// TODO(user): Add more fields as needed for validation

}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type PortPulseGateway.
func (v *PortPulseGatewayValidator) ValidateCreate(_ context.Context, obj *gatewayv1alpha1.PortPulseGateway) (admission.Warnings, error) {
	portpulsegatewaylog.Info("Validation for PortPulseGateway upon creation", "name", obj.GetName())

	// TODO(user): fill in your validation logic upon object creation.

	return nil, wrapInvalid(obj, validateSpec(obj))

}

func wrapInvalid(obj *gatewayv1alpha1.PortPulseGateway, errs field.ErrorList) error {
	if len(errs) == 0 {
		return nil
	}
	return apierrors.NewInvalid(
		gatewayv1alpha1.GroupVersion.WithKind("PortPulseGateway").GroupKind(),
		obj.Name,
		errs,
	)
}

func validateSpec(obj *gatewayv1alpha1.PortPulseGateway) field.ErrorList {
	var allErrs field.ErrorList
	if obj.Spec.Port < 1024 {
		allErrs = append(allErrs, field.Invalid(
			field.NewPath("spec", "port"),
			obj.Spec.Port,
			"privileged ports (< 1024) are not allowed",
		))
	}
	if obj.Spec.RateLimitRPS < obj.Spec.Replicas*10 {
		allErrs = append(allErrs, field.Invalid(
			field.NewPath("spec", "rateLimitRPS"),
			obj.Spec.RateLimitRPS,
			"rateLimitRPS must be at least 10 * replicas",
		))
	}

	u, err := url.Parse(obj.Spec.UpstreamURL)

	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		allErrs = append(allErrs, field.Invalid(field.NewPath("spec", "upstreamURL"), obj.Spec.UpstreamURL, "must be a valid"))
	}

	return allErrs
}

func (v *PortPulseGatewayValidator) ValidateUpdate(_ context.Context, oldObj, newObj *gatewayv1alpha1.PortPulseGateway) (admission.Warnings, error) {
	portpulsegatewaylog.Info("Validation for PortPulseGateway upon update", "name", newObj.GetName())
	errs := validateSpec(newObj)
	if oldObj.Spec.Port != newObj.Spec.Port {
		errs = append(errs, field.Invalid(
			field.NewPath("spec", "port"),
			newObj.Spec.Port,
			"port is immutable once created",
		))
	}
	return nil, wrapInvalid(newObj, errs)
}

func (v *PortPulseGatewayValidator) ValidateDelete(_ context.Context, obj *gatewayv1alpha1.PortPulseGateway) (admission.Warnings, error) {
	portpulsegatewaylog.Info("Validation for PortPulseGateway upon deletion", "name", obj.GetName())
	return nil, nil
}
