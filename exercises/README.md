# Phase 0.5 — Platform Engineering Fundamentals

> **Location:** `platform-eng/exercises/`
> **Prerequisite:** Phase 0 complete — Kind cluster running

---

## What this phase is

A set of five Go exercises that build practical platform engineering
skills using your live Kind cluster and local files as targets.

Every exercise follows the same structure:
1. **Concept** — what the problem is and why it matters in platform engineering
2. **Guided solution** — fully commented Go code you run immediately
3. **Your challenge** — an extension to write yourself

---

## Why Go and client-go

These exercises use `client-go` — the same library that kubectl, Flux,
and Argo CD use to talk to the Kubernetes API server. You are not parsing
text output from kubectl. You are talking directly to the API and working
with typed Go structs. This is how real platform tools are built.

---

## Setup — run once before starting

Make sure you are in the `exercises/` folder:

```bash
cd platform-eng/exercises
```

Download all dependencies:

```bash
go mod tidy
```

Verify your cluster is running:

```bash
kubectl get nodes
```

You should see all 4 nodes Ready before running any exercise.

---

## Exercises

| # | Name | Target | Concept |
|---|------|--------|---------|
| 1 | Pod health reporter | Live cluster | client-go basics, pod status classification |
| 2 | YAML manifest validator | Local files | YAML parsing, misconfiguration detection |
| 3 | Node resource analyser | Live cluster | Metrics API, threshold alerting |
| 4 | Helm values diff tool | Local YAML files | Deep map diffing, security-sensitive change detection |
| 5 | Cluster health snapshot | Live cluster + files | Composable tools, JSON report generation |

---

## Running an exercise

```bash
# Exercise 1
go run 01-pod-health/main.go

# Exercise 2
go run 02-yaml-validator/main.go --path ../platform-infra

# Exercise 3
go run 03-node-analyser/main.go

# Exercise 4
go run 04-helm-diff/main.go --base values-base.yaml --new values-new.yaml

# Exercise 5
go run 05-cluster-snapshot/main.go --output snapshot.json
```

---

## Committing

These exercises live in `platform-eng/` and are committed there:

```bash
cd platform-eng
git add exercises/
git commit -m "phase 0.5: platform engineering fundamentals — Go exercises"
git push origin main
```
