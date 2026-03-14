#!/usr/bin/env bash
# =============================================================================
# Phase 0 — Tool Installation Script
# Platform Engineering Golden Path
#
# Stack: OpenTofu · Flux · GitHub Actions · Kind · Go · Backstage
# Target: Apple Silicon MacBook (M1/M2/M3/M4)
#
# Safe to re-run — Homebrew skips already-installed packages.
#
# Usage:
#   chmod +x 00-install-tools.sh
#   ./00-install-tools.sh
# =============================================================================

set -euo pipefail

echo ""
echo "=================================================="
echo "  Phase 0: Installing Platform Engineering Tools"
echo "  Stack: OpenTofu + Flux + Kind + GitHub Actions"
echo "=================================================="
echo ""

# ------------------------------------------------------------------
# 1. KIND — Kubernetes IN Docker
#    Creates a local Kubernetes cluster inside Docker containers.
#    No VM required — nodes are Docker containers on your Mac.
# ------------------------------------------------------------------
echo "▶ Installing kind..."
brew install kind
echo "  ✓ kind $(kind version)"

# ------------------------------------------------------------------
# 2. KUBECTL — Kubernetes CLI
#    The standard tool for interacting with any Kubernetes cluster.
#    You'll use this to inspect pods, services, logs, secrets, etc.
# ------------------------------------------------------------------
echo ""
echo "▶ Installing kubectl..."
brew install kubectl
echo "  ✓ $(kubectl version --client --short 2>/dev/null || kubectl version --client)"

# ------------------------------------------------------------------
# 3. HELM — Kubernetes Package Manager
#    Helm charts package Kubernetes manifests with templating.
#    Our Go app ships as a Helm chart. Flux can deploy Helm charts
#    natively via HelmRelease resources.
# ------------------------------------------------------------------
echo ""
echo "▶ Installing helm..."
brew install helm
echo "  ✓ helm $(helm version --short)"

# ------------------------------------------------------------------
# 4. OPENTOFU — Infrastructure as Code (IaC)
#    OpenTofu is the open-source fork of Terraform (FOSS, MPL-2.0).
#    Identical HCL syntax. We use it to provision Kubernetes-level
#    resources: namespaces, RBAC, secrets, and persistent volumes.
#
#    We install via tofuenv — a version manager for OpenTofu,
#    equivalent to tfenv but for OpenTofu.
# ------------------------------------------------------------------
echo ""
echo "▶ Installing tofuenv (OpenTofu version manager)..."
brew install tofuenv
tofuenv install 1.8.4
tofuenv use 1.8.4
echo "  ✓ $(tofu version | head -1)"

# ------------------------------------------------------------------
# 5. FLUX CLI — GitOps CD Engine
#    Flux is a set of Kubernetes controllers that continuously sync
#    your cluster state to match what's in a Git repository.
#    It is the CD layer in our pipeline.
#
#    Unlike Argo CD, Flux has no web UI — Git IS the interface.
#    The CLI is used to bootstrap, inspect, and troubleshoot.
# ------------------------------------------------------------------
echo ""
echo "▶ Installing flux CLI..."
brew install fluxcd/tap/flux
echo "  ✓ flux $(flux version --client 2>/dev/null | head -1)"

# ------------------------------------------------------------------
# 6. GITHUB CLI (gh) — GitHub from the terminal
#    We use this to create repos, manage GitHub Actions secrets,
#    and interact with GitHub without leaving the terminal.
#    Flux bootstrap also uses the GitHub token that gh manages.
# ------------------------------------------------------------------
echo ""
echo "▶ Installing GitHub CLI..."
brew install gh
echo "  ✓ $(gh version | head -1)"

# ------------------------------------------------------------------
# 7. GO — Language for the sample golden-path app
#    We need the Go toolchain to build and test locally before
#    the container build step in GitHub Actions.
# ------------------------------------------------------------------
echo ""
echo "▶ Installing Go..."
brew install go
echo "  ✓ $(go version)"

# ------------------------------------------------------------------
# 8. NODE.JS via NVM — Required to run Backstage
#    Backstage is a Node.js application. We need Node 20.x.
#    nvm lets you manage multiple Node versions cleanly.
# ------------------------------------------------------------------
echo ""
echo "▶ Installing nvm and Node.js 20..."
if ! brew list nvm &>/dev/null; then
  brew install nvm
fi

# Set up nvm in current shell session
export NVM_DIR="$HOME/.nvm"
[ -s "$(brew --prefix)/opt/nvm/nvm.sh" ] && \. "$(brew --prefix)/opt/nvm/nvm.sh"

# Add nvm init to ~/.zshrc if not already there
if ! grep -q 'NVM_DIR' ~/.zshrc 2>/dev/null; then
  echo '' >> ~/.zshrc
  echo '# nvm' >> ~/.zshrc
  echo 'export NVM_DIR="$HOME/.nvm"' >> ~/.zshrc
  echo '[ -s "$(brew --prefix)/opt/nvm/nvm.sh" ] && \. "$(brew --prefix)/opt/nvm/nvm.sh"' >> ~/.zshrc
  echo "  ℹ Added nvm init to ~/.zshrc"
fi

nvm install 20
nvm use 20
nvm alias default 20
echo "  ✓ node $(node --version)"
echo "  ✓ npm $(npm --version)"

# ------------------------------------------------------------------
# Done
# ------------------------------------------------------------------
echo ""
echo "=================================================="
echo "  All tools installed successfully."
echo ""
echo "  ACTION REQUIRED: Open a fresh terminal tab before"
echo "  running the next script. This ensures your PATH"
echo "  picks up all newly installed tools."
echo ""
echo "  Then run: ./01-verify-tools.sh"
echo "=================================================="
echo ""
