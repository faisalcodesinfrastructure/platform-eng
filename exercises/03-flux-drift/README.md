# Exercise 3 — Flux GitOps Drift Detector

> **Concept:** dynamic client · custom resources · status conditions · drift detection

---

## What this does

Queries your cluster for all Flux-managed resources and reports their
sync status. Identifies resources that are out of sync, failing, or
have not reconciled recently.

---

## Run the guided solution

```bash
# Show all Flux resources and their sync status
go run 03-flux-drift/main.go

# Flag resources not reconciled in more than 10 minutes
go run 03-flux-drift/main.go --stale-after 10m

# Filter to a specific namespace
go run 03-flux-drift/main.go --namespace flux-system
```

---

## New Go concepts

**Dynamic client** — used for Custom Resources like Flux Kustomization
and HelmRelease. Returns unstructured objects instead of typed structs.

**GroupVersionResource (GVR)** — the three-part identifier for a CRD:
  Group:    kustomize.toolkit.fluxcd.io
  Version:  v1
  Resource: kustomizations

**Status conditions** — Flux resources carry a status.conditions array.
type=Ready, status=True means successfully reconciled.

**time.Since** — calculates elapsed time since a given moment.
Used to detect stale resources that have not reconciled recently.

---

## Your challenge

1. **Add HelmRelease support** — extend to also query HelmRelease resources:
   Group: helm.toolkit.fluxcd.io  Version: v2  Resource: helmreleases

2. **Add --watch flag** — re-run every 30 seconds, clearing the screen
   between runs like the unix watch command.

3. **Force reconciliation** — add --reconcile flag that annotates a named
   resource with reconcile.fluxcd.io/requestedAt to trigger immediate sync.
