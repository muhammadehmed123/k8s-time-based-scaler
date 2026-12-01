# k8s-time-based-scaler

A lightweight Kubernetes operator that sets the replica count of selected Deployments during a daily UTC time window.

Create a `Scaler` resource, choose the hours it should be active, set a target replica count, and name the Deployments to manage. The controller checks the schedule and updates those Deployments while the window is active.

> **This is a time-based Deployment scaler, not a Pod scheduler.** Kubernetes' built-in scheduler still decides which nodes run the Pods.

## Contents

- [How it works](#how-it-works)
- [Architecture overview](#architecture-overview)
- [Scaler configuration](#scaler-configuration)
- [Schedule visualization](#schedule-visualization)
- [Quick start](#quick-start)
- [Build and test](#build-and-test)
- [Deploy the operator in a cluster](#deploy-the-operator-in-a-cluster)
- [Repository layout](#repository-layout)
- [Current behavior and limitations](#current-behavior-and-limitations)

## How it works

1. Install the `Scaler` CustomResourceDefinition (CRD) in a Kubernetes cluster.
2. Create a `Scaler` custom resource with a time window, target replica count, and Deployment references.
3. The Go controller reads the resource and checks the current **UTC hour**.
4. If the hour is within the configured window, it updates the referenced Deployments to the requested replica count.
5. It checks again after 30 seconds.

The API types are defined in [`api/v1alpha1/scaler_types.go`](api/v1alpha1/scaler_types.go), and the reconciliation logic is in [`controllers/scaler_controller.go`](controllers/scaler_controller.go).

## Architecture overview

The diagram below shows the main interaction: Kubernetes stores the `Scaler` resource, the operator reads its desired schedule, and the controller updates the referenced Deployment when the schedule is active. Kubernetes' built-in scheduler continues to place the resulting Pods on nodes.

<p align="center">
  <img src="docs/images/architecture-diagram-v2.svg" alt="Architecture diagram showing the Scaler resource, operator reconciliation loop, Kubernetes API, and target Deployment" width="960">
</p>

<p align="center"><em>Conceptual architecture. The status fields illustrated are examples; the current Scaler API exposes a single status string.</em></p>

## Scaler configuration

Here is the included example:

```yaml
apiVersion: api.soumyadip.k8s/v1alpha1
kind: Scaler
metadata:
  name: scaler-sample
  namespace: default
spec:
  start: 3
  end: 20
  replicas: 10
  deployments:
    - name: nginx
      namespace: default
```

| Field | Description |
|---|---|
| `start` | First active UTC hour, from `0` to `23` |
| `end` | Last active UTC hour, from `0` to `23` |
| `replicas` | Target number of Deployment replicas |
| `deployments` | Deployments to update; each entry requires a `name` and `namespace` |

The start and end hours are inclusive. In the example, the controller targets 10 replicas from 03:00 through 20:59 UTC. The schedule has hour-level precision; it does not accept minutes or a timezone setting.

## Schedule visualization

This timeline illustrates the sample schedule across a UTC day:

<p align="center">
  <img src="docs/images/time-window-diagram-v2.svg" alt="UTC timeline showing the Scaler active from 03:00 through 20:59 with a target of 10 replicas" width="960">
</p>

<p align="center"><em>During the active window, the controller targets 10 replicas. Outside it, the controller takes no scaling action; the chart's zero baseline is illustrative and does not mean the Deployment is scaled to zero.</em></p>

## Quick start

### Prerequisites

- A Kubernetes cluster and a working `kubectl` context
- Go 1.19 or later
- GNU Make and Bash for the supplied Makefile targets
- Permission for the identity running the controller to read and update the target Deployments

Docker is additionally required to build and publish a controller image for an in-cluster deployment.

### Run the controller locally

From a terminal in the project directory:

```sh
make install
make run
```

`make install` installs the CRD. `make run` starts the controller using the Kubernetes credentials in your current environment, usually your active `kubectl` context. Keep it running.

In a second terminal, create a Deployment and apply the sample `Scaler`:

```sh
kubectl create deployment nginx --image=nginx
kubectl apply -f config/samples/api_v1alpha1_scaler.yaml
```

The sample is active from 03:00 to 20:00 UTC. If the current UTC hour is outside that window, it will not change the Deployment. To try it at another time, edit `start` and `end` in the sample before applying it.

Inspect the resources:

```sh
kubectl get scaler scaler-sample -n default -o yaml
kubectl get deployment nginx -n default
kubectl get pods -n default -l app=nginx
```

To remove the example:

```sh
kubectl delete -f config/samples/api_v1alpha1_scaler.yaml
kubectl delete deployment nginx -n default
```

To remove the CRD as well, run `make uninstall`. **Deleting a CRD also deletes all custom resources of that kind in the cluster**, so only do this when you no longer need any `Scaler` resources.

## Build and test

The repository includes Make targets for generating manifests, formatting, vetting, testing, and building:

```sh
make build
make test
```

`make test` sets up Kubernetes test assets with `envtest`; the first run may download the required tools and assets. The Makefile defaults to Kubernetes test assets version `1.26.0`.

## Deploy the operator in a cluster

The Makefile can build and push the controller image, then deploy the manager and CRD:

```sh
make docker-build IMG=ghcr.io/YOUR_ORG/k8s-time-based-scaler:latest
make docker-push IMG=ghcr.io/YOUR_ORG/k8s-time-based-scaler:latest
make deploy IMG=ghcr.io/YOUR_ORG/k8s-time-based-scaler:latest
```

Replace `YOUR_ORG` with an image registry namespace you can publish to. The machine running these commands must be able to build and push the image, and `kubectl` must point to the cluster where you want to install the operator.

> **Review RBAC scope:** the manager's ClusterRole grants `get` and `update` access to Deployments across the cluster so it can manage targets in different namespaces. For production, consider restricting these permissions to only the namespaces and Deployments the operator needs to manage.

The controller image is built from the [`Dockerfile`](Dockerfile). The manager Deployment, CRD, and RBAC resources are assembled from the [`config/`](config) manifests using Kustomize.

## Repository layout

| Path | Purpose |
|---|---|
| [`api/v1alpha1/`](api/v1alpha1/) | `Scaler` API types and generated deep-copy code |
| [`controllers/`](controllers/) | Reconciliation logic and controller test setup |
| [`config/crd/`](config/crd/) | CRD definition and related Kustomize configuration |
| [`config/samples/`](config/samples/) | Example `Scaler` resource |
| [`config/rbac/`](config/rbac/) | Manager service account and RBAC manifests |
| [`config/manager/`](config/manager/) | Controller manager Deployment |
| [`main.go`](main.go) | Controller manager startup, health checks, and controller registration |
| [`Makefile`](Makefile) | Development, build, test, and deployment targets |
| [`Dockerfile`](Dockerfile) | Container image build for the manager |

## Current behavior and limitations

- **UTC only:** the controller uses UTC, and the schedule supports whole hours only.
- **Same-day windows only:** `start` must be less than or equal to `end` for the current comparison to match. Overnight windows such as 20:00–03:00 are not supported.
- **No automatic scale-down outside the window:** outside the active hours, the controller leaves the Deployment at its current replica count. It does not restore a previous value or set replicas to zero.
- **Cluster-wide Deployment access:** the supplied ClusterRole allows the manager to read and update Deployments throughout the cluster. Review this permission scope before production use.
- **Basic status reporting:** the `Scaler` has a simple status field. Error paths return reconciliation errors, but do not reliably persist a `Failed` status.

These are limitations of the current implementation, not Kubernetes scheduling guarantees.

## Contributing

Issues and pull requests are welcome. Please include a clear description of the change and how it was tested.

Project repository: [github.com/muhammadehmed123/k8s-time-based-scaler](https://github.com/muhammadehmed123/k8s-time-based-scaler)
