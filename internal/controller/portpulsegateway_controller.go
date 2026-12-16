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
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"strconv"

	gatewayv1alpha1 "github.com/PrimeFold/portpulse-operator/api/v1alpha1"
	"github.com/prometheus/client_golang/prometheus"
	ctrlmetrics "sigs.k8s.io/controller-runtime/pkg/metrics"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

var (
	readyReplicasGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "portpulse_operator_ready_replicas",
			Help: "Number of ready replicas for PortPulseGateway",
		},
		[]string{"namespace", "name"},
	)

	reconcilesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "porpulse_operator_reconciles_total",
			Help: "Total reconciliations by result",
		},
		[]string{"result"},
	)
)

func init() {
	ctrlmetrics.Registry.MustRegister(readyReplicasGauge, reconcilesTotal)
}

// PortPulseGatewayReconciler reconciles a PortPulseGateway object
type PortPulseGatewayReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=gateway.primefold.dev,resources=portpulsegateways,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=gateway.primefold.dev,resources=portpulsegateways/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=gateway.primefold.dev,resources=portpulsegateways/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the PortPulseGateway object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/reconcile

// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
func (r *PortPulseGatewayReconciler) Reconcile(ctx context.Context, req ctrl.Request) (res ctrl.Result, err error) {
	log := logf.FromContext(ctx)

	// TODO(user): your logic here

	defer func() {
		if err != nil {
			reconcilesTotal.WithLabelValues("error").Inc()
		} else {
			reconcilesTotal.WithLabelValues("success").Inc()
		}
	}()

	var gw gatewayv1alpha1.PortPulseGateway

	if err = r.Get(ctx, req.NamespacedName, &gw); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	const finalizerName = "gateway.primefold.dev/finalizer"

	if !gw.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(&gw, finalizerName) {
			log.Info("running finalizer cleanup", "name", gw.Name)
			if r.Recorder != nil {
				r.Recorder.Event(&gw, corev1.EventTypeNormal, "Cleanup", "Finalizer cleanup completed")
			}
			controllerutil.RemoveFinalizer(&gw, finalizerName)
			if err := r.Update(ctx, &gw); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	if !controllerutil.ContainsFinalizer(&gw, finalizerName) {
		controllerutil.AddFinalizer(&gw, finalizerName)
		if err := r.Update(ctx, &gw); err != nil {
			return ctrl.Result{}, err
		}
	}

	labels := map[string]string{"app": gw.Name}

	deployment := appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      gw.Name,
			Namespace: gw.Namespace,
		},
	}

	_, err = ctrl.CreateOrUpdate(ctx, r.Client, &deployment, func() error {
		deployment.Spec.Replicas = &gw.Spec.Replicas
		deployment.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		deployment.Spec.Template.Labels = labels
		deployment.Spec.Template.Spec.Containers = []corev1.Container{{
			Name:            "portpulse",
			Image:           gw.Spec.Image,
			ImagePullPolicy: corev1.PullIfNotPresent,
			Ports:           []corev1.ContainerPort{{ContainerPort: gw.Spec.Port}},
			Env: []corev1.EnvVar{
				{Name: "PORTPULSE_RATE_LIMIT_RPS", Value: strconv.Itoa(int(gw.Spec.RateLimitRPS))},
				{Name: "PORTPULSE_PORT", Value: strconv.Itoa(int(gw.Spec.Port))},
				{Name: "PORTPULSE_UPSTREAM_URL", Value: "http://web.default.svc.cluster.local:80"},
			},
		}}
		return ctrl.SetControllerReference(&gw, &deployment, r.Scheme)

	})
	if err != nil {
		return ctrl.Result{}, err
	}

	log.Info("reconciling PortPulseGateway", "replicas", gw.Spec.Replicas, "ready", deployment.Status.ReadyReplicas)

	svc := corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      gw.Name,
			Namespace: gw.Namespace,
		},
	}

	_, err = ctrl.CreateOrUpdate(ctx, r.Client, &svc, func() error {
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{{
			Port:       gw.Spec.Port,
			TargetPort: intstr.FromInt32(gw.Spec.Port),
		}}
		return ctrl.SetControllerReference(&gw, &svc, r.Scheme)
	})

	if err != nil {
		return ctrl.Result{}, err
	}

	if gw.Status.ReadyReplicas != deployment.Status.ReadyReplicas {
		gw.Status.ReadyReplicas = deployment.Status.ReadyReplicas
		if err := r.Status().Update(ctx, &gw); err != nil {
			return ctrl.Result{}, err
		}
	}

	if r.Recorder != nil {
		r.Recorder.Eventf(&gw, corev1.EventTypeNormal, "Synced", "Reconciled Deployment and Service (%d replicas)", gw.Spec.Replicas)
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *PortPulseGatewayReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&gatewayv1alpha1.PortPulseGateway{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("portpulsegateway").
		Complete(r)
}
