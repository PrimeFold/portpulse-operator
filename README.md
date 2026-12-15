# Portpulse-operator

Kubernetes Operator built with Kubebuilder (`controller-runtime`) to manage [`PortPulse`](https://github.com/PrimeFold/portpulse) edge API gateway deployments declaratively via a `PortPulseGateway` CRD (`gateway.primefold.dev/v1alpha1`).

## Features

- **Custom Resource & OpenAPI Validation (`api/v1alpha1`):** Validates `replicas` (`1–10`, default `1`), `port` (`1–65535`, default `8080`), `rateLimitRPS` (`>= 1`), and `image` (default `nginx:alpine`) at the Kubernetes API server before reconciliation.
- **Reconciliation & Ownership (`internal/controller`):** Uses `ctrl.CreateOrUpdate` and `ctrl.SetControllerReference` to manage child `apps/v1 Deployment` and `core/v1 Service` resources, watches them via `.Owns(...)`, and syncs `Status.ReadyReplicas` through the status subresource.
- **Predicates:** Filters primary `PortPulseGateway` watch events with `predicate.GenerationChangedPredicate{}` to avoid redundant reconciles on status-only updates.
- **Finalizers & Events:** Attaches `gateway.primefold.dev/finalizer` for pre-deletion cleanup and emits Kubernetes Events (`Synced`, `Cleanup`) via `record.EventRecorder`.
- **Prometheus Metrics:** Exports `portpulse_operator_ready_replicas` and `portpulse_operator_reconciles_total` via `controller-runtime/pkg/metrics`.

## Verification

Tested against `envtest` (Kubernetes `1.37.0`):

```text
make test
ok  	github.com/PrimeFold/portpulse-operator/internal/controller	5.977s	coverage: 75.5% of statements
```

## Quick Start (minikube)

```bash
make generate manifests install
make run
kubectl apply -f - <<EOF
apiVersion: gateway.primefold.dev/v1alpha1
kind: PortPulseGateway
metadata:
  name: test-gw
spec:
  replicas: 2
  port: 8080
  rateLimitRPS: 100
EOF
kubectl describe portpulsegateway test-gw
```
