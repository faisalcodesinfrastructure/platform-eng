# Exercise 1 — Pod Health Reporter

> **Concept:** client-go basics · pod status classification · namespace iteration

---

## Why this matters in platform engineering

One of the most common platform team responsibilities is answering:
"Is everything healthy right now?" A pod health reporter is the
foundation of any internal health dashboard, alerting system, or
runbook automation. Understanding how to query pod state programmatically
is the entry point to all cluster observability tooling.

---

## What client-go is doing here

Every interaction with Kubernetes goes through the API server.
`client-go` is the Go library that handles the HTTPS connection,
authentication, and serialisation of requests and responses.

The flow is always the same:

```
kubeconfig file (~/.kube/config)
        │
        ▼
rest.Config  — connection details (host, TLS certs, auth token)
        │
        ▼
kubernetes.Clientset  — typed clients for every K8s resource
        │
        ▼
clientset.CoreV1().Pods("").List(...)  — API call returns typed structs
        │
        ▼
[]corev1.Pod  — iterate, inspect, report
```

---

## Concepts you will see in the code

**`homedir.Get()`** — finds your home directory cross-platform so we
can locate `~/.kube/config` without hardcoding a path.

**`clientcmd.BuildConfigFromFlags`** — reads your kubeconfig and
builds a `rest.Config` struct with the cluster connection details.

**`kubernetes.NewForConfig`** — creates the clientset from the config.
This is the object you use for all API calls.

**`metav1.ListOptions`** — options you pass to List calls. You can
filter by label selector, field selector, or limit results.

**`pod.Status.Phase`** — the high-level pod phase. One of:
`Pending`, `Running`, `Succeeded`, `Failed`, or `Unknown`.

**`pod.Status.ContainerStatuses`** — per-container detail. A pod can
be `Running` but have a container in `CrashLoopBackOff`. You need
to check both levels for a complete picture.

---

## Run the guided solution

```bash
go run 01-pod-health/main.go
```

Expected output against your Kind cluster:
```
=== Pod Health Report ===
Timestamp: 2026-03-14 12:00:00

NAMESPACE       NAME                                    STATUS    RESTARTS  MESSAGE
-----------     ----                                    ------    --------  -------
flux-system     source-controller-xxx                   Running   0
flux-system     kustomize-controller-xxx                Running   0
flux-system     helm-controller-xxx                     Running   0
flux-system     notification-controller-xxx             Running   0
kube-system     coredns-xxx                             Running   0
kube-system     etcd-xxx                                Running   0
traefik         traefik-xxx                             Running   0

Summary
-------
Total pods:     7
Running:        7
Pending:        0
Failed:         0
Unknown:        0
```

---

## Your challenge

Extend `main.go` to add the following:

1. **Filter by namespace** — add a `--namespace` flag so the user can
   run `go run main.go --namespace flux-system` to see only that namespace

2. **Flag unhealthy pods** — if any pod is not `Running` or `Succeeded`,
   print a clear `⚠ UNHEALTHY` marker next to it and exit with code 1
   so this can be used in a CI pipeline

3. **Add container-level detail** — for each pod, also print the status
   of each container inside it, including restart count per container

Hint for flag parsing:
```go
import "flag"
namespace := flag.String("namespace", "", "filter by namespace")
flag.Parse()
```
