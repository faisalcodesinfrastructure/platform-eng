#!/usr/bin/env bash
# =============================================================================
# commit-phase.sh
#
# Commits and pushes all four repos from the workspace root in one command.
# Run this at the end of every phase.
#
# Usage (from platform-eng/ root):
#   ./commit-phase.sh "phase 0: kind cluster config + traefik + flux bootstrap"
#
# Behaviour:
#   - Commits platform-eng itself (this repo) first
#   - Then commits each sub-repo
#   - Repos with no changes are skipped cleanly
#   - All repos get the same commit message
# =============================================================================

set -euo pipefail

MESSAGE="${1:-}"

if [ -z "$MESSAGE" ]; then
  echo ""
  echo "  Usage: ./commit-phase.sh \"phase N: description\""
  echo ""
  echo "  Examples:"
  echo "    ./commit-phase.sh \"phase 0: kind cluster config + traefik + flux bootstrap\""
  echo "    ./commit-phase.sh \"phase 1: opentofu modules — namespace, rbac, pvc\""
  echo "    ./commit-phase.sh \"phase 2: go airline app + postgres helm chart\""
  echo ""
  exit 1
fi

WORKSPACE="$(cd "$(dirname "$0")" && pwd)"

# platform-eng is committed first — it is the repo this script lives in.
# The three sub-repos follow.
ALL_REPOS=(
  "."                    # platform-eng itself
  "platform-infra"
  "golden-app"
  "platform-backstage"
)

DISPLAY_NAMES=(
  "platform-eng (this repo)"
  "platform-infra"
  "golden-app"
  "platform-backstage"
)

COMMITTED=0
SKIPPED=0

echo ""
echo "=================================================="
echo "  Committing all repos"
echo "  Message: \"$MESSAGE\""
echo "=================================================="

for i in "${!ALL_REPOS[@]}"; do
  repo="${ALL_REPOS[$i]}"
  name="${DISPLAY_NAMES[$i]}"
  repo_path="$WORKSPACE/$repo"

  echo ""
  echo "▶ $name"

  # Must be a git repo
  if [ ! -d "$repo_path/.git" ]; then
    echo "  ⚠  Not a git repo — skipping"
    echo "     (run 02-create-repos.sh first for sub-repos)"
    SKIPPED=$((SKIPPED + 1))
    continue
  fi

  cd "$repo_path"

  # Check for any changes — staged, unstaged, or untracked
  if git diff --quiet && \
     git diff --cached --quiet && \
     [ -z "$(git ls-files --others --exclude-standard)" ]; then
    echo "  ℹ  Nothing to commit — skipping"
    SKIPPED=$((SKIPPED + 1))
    continue
  fi

  # Show what is being committed
  echo "  Files changed:"
  git status --short | awk '{printf "    %s\n", $0}'

  # Stage, commit, push
  git add .
  git commit -m "$MESSAGE"
  git push origin main
  echo "  ✓ Committed and pushed"
  COMMITTED=$((COMMITTED + 1))
done

echo ""
echo "=================================================="
echo "  Done — $COMMITTED committed · $SKIPPED skipped"
echo ""

# Print GitHub links for quick verification
GH_USER=$(gh api user --jq '.login' 2>/dev/null || echo "your-username")
echo "  Verify on GitHub:"
echo "    https://github.com/$GH_USER/platform-eng"
echo "    https://github.com/$GH_USER/platform-infra"
echo "    https://github.com/$GH_USER/golden-app"
echo "    https://github.com/$GH_USER/platform-backstage"
echo "=================================================="
echo ""
