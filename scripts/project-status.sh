#!/usr/bin/env bash
# Move issues on the GitHub Project board.
#
# Usage:
#   scripts/project-status.sh <issue-number> <status>   # Backlog | Ready | "In progress" | "In review" | Done
#   scripts/project-status.sh --promote-ready           # Backlog items whose blockers are all closed -> Ready
#   Options: --repo owner/name (default: current repo), --dry-run (with --promote-ready: list only)
#
# The board is configured in .github/project.json. Adds the issue to the board if it is not on it yet.
# Requires: bash 3.2+, jq, gh with the `project` scope.

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/project.sh
. "$ROOT/scripts/lib/project.sh"

REPO=""
ISSUE=""
STATUS=""
PROMOTE=0
DRY=0

while [ $# -gt 0 ]; do
  case "$1" in
    --repo) shift; REPO="${1:-}" ;;
    --promote-ready) PROMOTE=1 ;;
    --dry-run) DRY=1 ;;
    -h|--help) sed -n '2,11p' "$0"; exit 0 ;;
    -*) echo "Unknown option: $1" >&2; exit 2 ;;
    *) if [ -z "$ISSUE" ]; then ISSUE="$1"; else STATUS="$1"; fi ;;
  esac
  shift
done

die() { echo "ERROR: $*" >&2; exit 1; }
command -v jq >/dev/null || die "jq is required"
command -v gh >/dev/null || die "gh is required"
[ -n "$REPO" ] || REPO="$(gh repo view --json nameWithOwner --jq .nameWithOwner)"
project_load "$ROOT" || exit 1

if [ "$PROMOTE" = "1" ]; then
  backlog="$(gh project item-list "$PROJECT_NUMBER" --owner "$PROJECT_OWNER" --format json --limit 1000 --jq "
    .items[] | select(.status == \"Backlog\" and .content.type == \"Issue\" and .content.repository == \"$REPO\")
    | \"\(.id) \(.content.number)\"")"
  [ -n "$backlog" ] || { echo "No Backlog issues."; exit 0; }
  echo "$backlog" | while read -r item num; do
    open_blockers="$(gh api --paginate "repos/$REPO/issues/$num/dependencies/blocked_by" --jq '[.[] | select(.state == "open") | .number] | length' | awk '{s+=$1} END {print s+0}')"
    body_open=0
    for b in $(gh issue view "$num" --repo "$REPO" --json body --jq .body | grep -oE 'Blocked by #[0-9]+' | grep -oE '[0-9]+' || true); do
      if [ "$(gh issue view "$b" --repo "$REPO" --json state --jq .state)" = "OPEN" ]; then body_open=$((body_open + 1)); fi
    done
    if [ "$open_blockers" = "0" ] && [ "$body_open" = "0" ]; then
      if [ "$DRY" = "1" ]; then
        echo "#$num would move to Ready"
      else
        project_set "$item" "Status" "Ready"
        echo "#$num -> Ready"
      fi
    fi
  done
  exit 0
fi

[ -n "$ISSUE" ] && [ -n "$STATUS" ] || die "usage: $0 <issue-number> <status> | --promote-ready (see --help)"
[ -n "$(project_option_id "Status" "$STATUS")" ] || die "unknown status \"$STATUS\" (Backlog, Ready, In progress, In review, Done)"

item="$(project_item_for_issue "$REPO" "$ISSUE")"
if [ -z "$item" ]; then
  item="$(project_add_issue "https://github.com/$REPO/issues/$ISSUE")"
  echo "Added #$ISSUE to the board"
fi
project_set "$item" "Status" "$STATUS"
echo "#$ISSUE -> $STATUS"
