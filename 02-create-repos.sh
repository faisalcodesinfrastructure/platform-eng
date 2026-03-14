#!/usr/bin/env bash
# =============================================================================
# 02-create-repos.sh
#
# Creates the three sub-repos on GitHub and clones them into this
# workspace folder (alongside this script).
#
# Run from: platform-eng/
# Usage:
#   chmod +x 02-create-repos.sh
#   ./02-create-repos.sh
# =============================================================================

set -euo pipefail

# Workspace is wherever this script lives
WORKSPACE_DIR="$(cd "$(dirname "$0")" && pwd)"

echo ""
echo "=================================================="
echo "  Creating sub-repos inside:"
echo "  $WORKSPACE_DIR"
echo "=================================================="
echo ""

# ------------------------------------------------------------------
# Step 1 — confirm GitHub CLI auth
# ------------------------------------------------------------------
echo "▶ Checking GitHub CLI authentication..."
if ! gh auth status &>/dev/null; then
  echo ""
  echo "  Not logged in. Run this first:"
  echo ""
  echo "    gh auth login"
  echo ""
  echo "  Choose: GitHub.com → HTTPS → Login with a web browser"
  exit 1
fi
GH_USER=$(gh api user --jq '.login')
echo "  ✓ Authenticated as: $GH_USER"
echo ""

# ------------------------------------------------------------------
# Helper — create repo on GitHub and clone it locally
# ------------------------------------------------------------------
create_repo() {
  local name="$1"
  local description="$2"
  local target="$WORKSPACE_DIR/$name"

  echo "▶ Setting up: $name"

  # Create on GitHub if it does not already exist
  if gh repo view "$GH_USER/$name" &>/dev/null; then
    echo "  ℹ Already exists on GitHub — skipping creation"
  else
    gh repo create "$name" \
      --description "$description" \
      --public \
      --add-readme
    echo "  ✓ Created: github.com/$GH_USER/$name"
  fi

  # Clone locally if not already present
  # We cd to WORKSPACE_DIR first and pass just the repo name as destination
  # so git clones into WORKSPACE_DIR/name — not a nested path
  if [ -d "$target/.git" ]; then
    echo "  ℹ Already cloned — pulling latest"
    git -C "$target" pull --quiet
  else
    cd "$WORKSPACE_DIR"
    git clone "https://github.com/$GH_USER/$name.git" "$name"
    echo "  ✓ Cloned to $target"
  fi

  # Ensure we are on main branch
  git -C "$target" checkout main 2>/dev/null \
    || git -C "$target" checkout -b main

  echo ""
}

# ------------------------------------------------------------------
# Step 2 — create the three sub-repos
# ------------------------------------------------------------------
create_repo "platform-infra" \
  "Kind cluster config, OpenTofu IaC modules, Flux GitOps manifests"

create_repo "golden-app" \
  "Golden path sample app: Go airline API + PostgreSQL, Helm chart, GitHub Actions CI"

create_repo "platform-backstage" \
  "Backstage IDP: app config, Scaffolder templates, TechDocs, software catalog"

# ------------------------------------------------------------------
# Step 3 — check GitHub token scope for Flux bootstrap
# ------------------------------------------------------------------
echo "▶ Checking GitHub token scope for Flux bootstrap..."
if gh auth status 2>&1 | grep -q "repo"; then
  echo "  ✓ Token has 'repo' scope — Flux bootstrap will work"
else
  echo "  ⚠  Token may be missing 'repo' scope."
  echo "     Re-authenticate with:"
  echo ""
  echo "     gh auth login --scopes repo,read:org"
fi

# ------------------------------------------------------------------
# Summary
# ------------------------------------------------------------------
echo ""
echo "=================================================="
echo "  All repos ready."
echo ""
echo "  github.com/$GH_USER/platform-eng          ← this repo"
echo "  github.com/$GH_USER/platform-infra"
echo "  github.com/$GH_USER/golden-app"
echo "  github.com/$GH_USER/platform-backstage"
echo ""
echo "  Local workspace:"
echo "  $WORKSPACE_DIR/"
echo "    ├── platform-infra/"
echo "    ├── golden-app/"
echo "    └── platform-backstage/"
echo ""
echo "  Open VSCode across the full workspace:"
echo "    code $WORKSPACE_DIR"
echo ""
echo "  Next step: copy Phase 0 files into platform-infra,"
echo "  then run platform-infra/cluster/03-bootstrap-cluster.sh"
echo "=================================================="
echo ""
