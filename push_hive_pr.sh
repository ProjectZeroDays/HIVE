#!/usr/bin/env bash
set -euo pipefail

REPO="ProjectZeroDays/HIVE"
BASE="${1:-master}"
BRANCH="${2:-fix/critical-web-dependencies}"

echo "== repo + auth =="
git remote -v
gh auth status
gh repo view "$REPO" --json nameWithOwner,defaultBranchRef

DEFAULT_BRANCH="$(gh repo view "$REPO" --json defaultBranchRef --jq '.defaultBranchRef.name')"
echo "Default branch: $DEFAULT_BRANCH"

# Use requested base first, then session base, then repo default.
if git rev-parse --verify "$BASE" >/dev/null 2>&1; then
  echo "Using base branch: $BASE"
elif git rev-parse --verify "$DEFAULT_BRANCH" >/dev/null 2>&1; then
  echo "Requested base missing; falling back to default: $DEFAULT_BRANCH"
  BASE="$DEFAULT_BRANCH"
else
  echo "No usable base branch found. Stop and verify manually."
  exit 1
fi

echo "== branch safety =="
CURRENT_BRANCH="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo DETACHED)"
echo "Current branch: $CURRENT_BRANCH"

if [ "$CURRENT_BRANCH" = "HEAD" ] || [ "$CURRENT_BRANCH" = "DETACHED" ] || [ "$CURRENT_BRANCH" = "$BASE" ] || [ "$CURRENT_BRANCH" = "$DEFAULT_BRANCH" ]; then
  git switch -c "$BRANCH" 2>/dev/null || git switch "$BRANCH"
else
  git switch "$CURRENT_BRANCH" >/dev/null 2>&1 || true
fi

echo "== commit =="
git add .
if git diff --cached --quiet && git diff --quiet; then
  echo "No changes to commit."
else
  git commit -m "Fix critical web dependencies and setup cleanup"
fi

echo "== push =="
git push origin "HEAD:$BRANCH"

echo "== reuse or create draft PR =="
PR_JSON="$(gh pr list --repo "$REPO" --state open --head "$BRANCH" --base "$BASE" --json number,url,title,state 2>/dev/null || true)"
if [ -n "$PR_JSON" ] && [ "$PR_JSON" != "[]" ]; then
  echo "$PR_JSON" | jq .
else
  cat > /tmp/hive-pr.md <<EOF
## Summary
- repair the critical web dependency/static-export issue
- fix Go validation regressions
- clean setup and documentation paths
EOF

  gh pr create --draft \
    --repo "$REPO" \
    --base "$BASE" \
    --head "$BRANCH" \
    --title "Fix critical web dependencies and setup cleanup" \
    --body-file /tmp/hive-pr.md
fi