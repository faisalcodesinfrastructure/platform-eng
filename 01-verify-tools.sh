#!/usr/bin/env bash
# =============================================================================
# Phase 0 — Tool Verification Script
#
# Confirms every tool is installed and reachable on your PATH.
# Run this in a FRESH terminal tab after 00-install-tools.sh completes.
#
# All green = proceed to 02-create-repos.sh
# Any red   = re-run 00-install-tools.sh, open fresh terminal, retry
#
# Usage:
#   chmod +x 01-verify-tools.sh
#   ./01-verify-tools.sh
# =============================================================================

set -uo pipefail

PASS="  ✅ PASS"
FAIL="  ❌ FAIL"
ALL_OK=true

check() {
  local name="$1"
  local cmd="$2"
  printf "  %-22s" "$name"
  if result=$(eval "$cmd" 2>&1 | head -1); then
    echo "$PASS — $result"
  else
    echo "$FAIL"
    ALL_OK=false
  fi
}

echo ""
echo "=================================================="
echo "  Phase 0: Tool Verification"
echo "  Stack: OpenTofu + Flux + Kind + GitHub Actions"
echo "=================================================="
echo ""

echo "── Runtime & cluster tools ─────────────────────────"
check "docker"         "docker version --format '{{.Server.Version}}'"
check "kind"           "kind version"
check "kubectl"        "kubectl version --client -o json | python3 -c 'import sys,json; print(json.load(sys.stdin)[\"clientVersion\"][\"gitVersion\"])'"
check "helm"           "helm version --short"

echo ""
echo "── IaC (OpenTofu — NOT Terraform) ─────────────────"
check "tofu"           "tofu version | head -1"
# Confirm it is OpenTofu, not Terraform
printf "  %-22s" "confirms OpenTofu"
if tofu version 2>/dev/null | grep -q "OpenTofu"; then
  echo "  ✅ PASS — confirmed OpenTofu (not Terraform)"
else
  echo "  ❌ FAIL — 'tofu' binary does not identify as OpenTofu"
  ALL_OK=false
fi

echo ""
echo "── GitOps CD (Flux — NOT Argo CD) ──────────────────"
check "flux"           "flux version --client 2>/dev/null | head -1"
# Confirm ArgoCD is NOT being used
printf "  %-22s" "argocd absent (good)"
if ! command -v argocd &>/dev/null; then
  echo "  ✅ PASS — argocd not installed (correct)"
else
  echo "  ⚠️  WARN — argocd is installed but will not be used"
fi

echo ""
echo "── Source control & CI ─────────────────────────────"
check "git"            "git --version"
check "gh (GitHub CLI)" "gh version | head -1"

echo ""
echo "── Application runtime ─────────────────────────────"
check "go"             "go version"
check "node"           "node --version"
check "npm"            "npm --version"

echo ""
echo "=================================================="
if [ "$ALL_OK" = true ]; then
  echo "  All tools verified ✅"
  echo ""
  echo "  Stack confirmed:"
  echo "    IaC:   OpenTofu $(tofu version | head -1 | awk '{print $2}')"
  echo "    CD:    Flux $(flux version --client 2>/dev/null | head -1)"
  echo "    CI:    GitHub Actions (no local install needed)"
  echo "    K8s:   Kind $(kind version | awk '{print $2}')"
  echo ""
  echo "  Proceed to: ./02-create-repos.sh"
else
  echo "  One or more checks failed ❌"
  echo ""
  echo "  Fixes:"
  echo "    - Open a FRESH terminal tab (PATH may not be updated)"
  echo "    - Re-run 00-install-tools.sh"
  echo "    - Check: brew doctor"
fi
echo "=================================================="
echo ""
