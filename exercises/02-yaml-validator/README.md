# Exercise 2 — YAML Manifest Validator

> **Concept:** YAML parsing · misconfiguration detection · filepath traversal

---

## What this does

Walks a directory of Kubernetes YAML manifests and detects common
misconfigurations before they reach the cluster. Run it against
your `platform-infra/` folder to see what it finds.

---

## Run the guided solution

```bash
go run 02-yaml-validator/main.go \
  --path /Users/faisal.afzal/lab/pe-workshop/platform-eng/platform-infra
```

---

## Checks performed

| Check | Severity |
|-------|----------|
| Missing resources.requests | WARNING |
| Missing resources.limits | WARNING |
| Missing livenessProbe | WARNING |
| Missing readinessProbe | WARNING |
| Container running as root | ERROR |
| Deprecated API version | ERROR |
| Missing namespace | INFO |

---

## Your challenge

Extend the validator to add three more checks:

1. **Image tag is `latest`** — flag any container whose image ends
   with `:latest` or has no tag at all.

2. **Replica count is 1** — a Deployment with `replicas: 1` has no
   redundancy. Flag as WARNING.

3. **Output format flag** — add `--format text` (default) or
   `--format json` to output findings as a JSON array.

Hint for JSON output:
```go
import "encoding/json"
data, err := json.MarshalIndent(findings, "", "  ")
fmt.Println(string(data))
```
