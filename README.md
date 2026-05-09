# KubeHealthCheck

A Go controller that runs in your cluster and surfaces unhealthy resources — pods stuck in `CrashLoopBackOff`, nodes under `MemoryPressure`, deployments missing replicas — and exports the findings as Prometheus metrics.

Designed to be the lightweight cluster health checker that lives one rung above kube-state-metrics: it doesn't dump every metric, it tells you **what's actually broken right now**.

## What it checks

| Check | Severity | Trigger |
|-------|---------|---------|
| **Pods** | critical | `CrashLoopBackOff`, phase = `Failed` |
| **Pods** | warning  | restart count ≥ 5, pending > 5 minutes |
| **Nodes** | critical | `Ready != True` |
| **Nodes** | warning  | `MemoryPressure`, `DiskPressure`, `PIDPressure` |
| **Deployments** | critical | rollout stuck (`Progressing=False`), 0 replicas ready |
| **Deployments** | warning  | partial replicas (some ready, some not) |

## Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| `GET`  | `/healthz`     | Liveness check |
| `GET`  | `/api/report`  | Latest report (JSON) |
| `POST` | `/api/run`     | Force a check run |
| `GET`  | `/metrics`     | Prometheus metrics |

## Prometheus Metrics

```
kube_healthcheck_issues_total{check="pods",severity="critical"} 2
kube_healthcheck_issues_total{check="nodes",severity="warning"} 1
kube_healthcheck_run_duration_seconds_bucket{...}
kube_healthcheck_last_success_timestamp_seconds 1.7235e+09
```

Wire those into a Grafana alert: `kube_healthcheck_issues_total{severity="critical"} > 0`.

## Quick Start

### Local (against your `~/.kube/config`)

```bash
make run
```

Then:
```bash
curl http://localhost:8082/api/report | jq .
curl http://localhost:8082/metrics | grep kube_healthcheck
```

### In a cluster (via Helm)

```bash
helm install kube-healthcheck deployments/helm/kube-healthcheck \
  --namespace monitoring --create-namespace \
  --set serviceMonitor.enabled=true   # if you run prometheus-operator
```

The chart includes a `ClusterRole` with read-only access to pods, nodes, and deployments — nothing more.

## Project Structure

```
cmd/kube-healthcheck/      → main entrypoint
internal/checks/           → PodCheck, NodeCheck, DeploymentCheck
internal/k8s/              → in-cluster + kubeconfig client builder
internal/metrics/          → Prometheus metric definitions
internal/server/           → HTTP server, run loop, metric updates
deployments/helm/          → Helm chart with RBAC + ServiceMonitor
deployments/Dockerfile     → distroless production image
```

## Testing

```bash
make test    # uses k8s.io/client-go/kubernetes/fake — no cluster needed
```

The `fake.NewSimpleClientset()` client lets us assert that a `CrashLoopBackOff` pod produces the expected issue without ever talking to a real API server.

## Configuration

| Env var | Default | Purpose |
|---------|---------|---------|
| `WATCH_NAMESPACE` | `""` (all) | Namespace to scope pod/deployment checks |
| `CHECK_INTERVAL`  | `30s`      | How often the run loop fires |
| `PORT`            | `8082`     | HTTP listen port |
| `KUBECONFIG`      | `~/.kube/config` | Used when not running in-cluster |

## Roadmap

- [ ] Watch-based reconciliation (replace polling)
- [ ] PVC, Job, CronJob, StatefulSet checks
- [ ] Slack / PagerDuty webhook on critical findings
- [ ] OpenTelemetry tracing
- [ ] Dashboard UI (htmx + server-side render)
- [ ] Per-namespace severity overrides via ConfigMap

## License

MIT
