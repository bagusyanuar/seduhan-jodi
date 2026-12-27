#!/usr/bin/env bash
# Manage git worktrees for parallel work: one task, one branch, one folder.
#
# Usage:
#   scripts/worktree.sh add <branch> [--issue N]   # new folder for <branch>, from origin/main (or the existing branch)
#   scripts/worktree.sh list                       # all worktrees of this repo
#   scripts/worktree.sh remove <branch>            # remove a clean worktree; delete the branch if merged
#   Options: --issue N (with add: move issue N to "In progress" on the board), --dry-run
#
# Worktrees live in "<repo>-worktrees/<branch with / replaced by ->" next to the main folder
# (override with WORKTREE_ROOT). Gitignored local files (CLAUDE.local.md, .claude/settings.local.json,
# .env files) are copied from the main folder, because git does not carry them.
# Branch names follow AGENTS.md: <type>/<app-or-module>/<topic>.
# Works from the main folder or from any worktree. Requires: bash 3.2+, git; gh for --issue.

set -euo pipefail

usage() { sed -n '2,15p' "$0"; }

CMD="${1:-}"
[ -n "$CMD" ] || { usage; exit 2; }
shift

BRANCH=""
ISSUE=""
DRY=0
while [ $# -gt 0 ]; do
  case "$1" in
    --issue) shift; ISSUE="${1:-}" ;;
    --dry-run) DRY=1 ;;
    -h|--help) usage; exit 0 ;;
    -*) echo "Unknown option: $1" >&2; exit 2 ;;
    *) BRANCH="$1" ;;
  esac
  shift
done

# The main folder owns the shared .git; resolve it even when called from a worktree.
COMMON_DIR="$(cd "$(git rev-parse --git-common-dir)" && pwd)"
MAIN="$(dirname "$COMMON_DIR")"
WT_ROOT="${WORKTREE_ROOT:-$(dirname "$MAIN")/$(basename "$MAIN")-worktrees}"

run() {
  if [ "$DRY" -eq 1 ]; then echo "+ $*"; else "$@"; fi
}

check_branch() {
  [ -n "$BRANCH" ] || { echo "Missing <branch>." >&2; exit 2; }
  if ! printf '%s' "$BRANCH" | grep -qE '^(feat|fix|refactor|perf|test|docs|style|build|ci|chore)/[a-z0-9][a-z0-9-]*/[a-z0-9][a-z0-9-]*$'; then
    echo "Branch '$BRANCH' does not match <type>/<app-or-module>/<topic> (AGENTS.md)." >&2
    exit 2
  fi
}

dir_of() { printf '%s/%s' "$WT_ROOT" "$(printf '%s' "$1" | tr '/' '-')"; }

copy_local_files() {
  local dest="$1" rel
  # Root-level personal files, then .env files up to apps/<app>/ and packages/<pkg>/ depth.
  for rel in CLAUDE.local.md .claude/settings.local.json; do
    if [ -f "$MAIN/$rel" ]; then
      run mkdir -p "$(dirname "$dest/$rel")"
      run cp "$MAIN/$rel" "$dest/$rel"
      echo "Copied $rel"
    fi
  done
  (cd "$MAIN" && find . -maxdepth 3 -name node_modules -prune -o -type f -name '.env*' ! -name '*.example*' -print) |
    while IFS= read -r rel; do
      rel="${rel#./}"
      run mkdir -p "$(dirname "$dest/$rel")"
      run cp "$MAIN/$rel" "$dest/$rel"
      echo "Copied $rel"
    done
}

cmd_add() {
  check_branch
  local dir
  dir="$(dir_of "$BRANCH")"
  if [ -e "$dir" ]; then
    echo "Already exists: $dir" >&2
    exit 1
  fi
  if git worktree list --porcelain | grep -qx "branch refs/heads/$BRANCH"; then
    echo "Branch $BRANCH is already checked out in another worktree:" >&2
    git worktree list | grep "\[$BRANCH\]" >&2 || true
    exit 1
  fi

  run git fetch -q origin
  run mkdir -p "$WT_ROOT"
  if git show-ref --verify -q "refs/heads/$BRANCH"; then
    run git worktree add "$dir" "$BRANCH"
  elif git show-ref --verify -q "refs/remotes/origin/$BRANCH"; then
    run git worktree add --track -b "$BRANCH" "$dir" "origin/$BRANCH"
  else
    run git worktree add --no-track -b "$BRANCH" "$dir" origin/main
  fi

  copy_local_files "$dir"

  if [ -n "$ISSUE" ]; then
    run "$MAIN/scripts/project-status.sh" "$ISSUE" "In progress" ||
      echo "Could not move #$ISSUE on the board (gh needs the project scope); move it manually or via the Board workflow." >&2
  fi

  echo
  echo "Worktree ready: $dir"
  echo "Next: cd \"$dir\" and start the session there. Install JS deps per worktree (pnpm install) once package.json exists."
}

cmd_list() {
  git worktree list
}

cmd_remove() {
  check_branch
  local dir
  dir="$(git worktree list --porcelain | awk -v b="branch refs/heads/$BRANCH" '/^worktree /{d=substr($0,10)} $0==b{print d}')"
  [ -n "$dir" ] || { echo "No worktree has $BRANCH checked out." >&2; exit 1; }
  [ "$dir" != "$MAIN" ] || { echo "Refusing to remove the main folder." >&2; exit 1; }
  if [ -n "$(git -C "$dir" status --porcelain)" ]; then
    echo "Worktree $dir has uncommitted changes; commit or discard them first." >&2
    exit 1
  fi
  if [ "$(git -C "$dir" rev-parse --abbrev-ref HEAD)" != "$BRANCH" ]; then
    echo "Worktree $dir is no longer on $BRANCH." >&2
    exit 1
  fi

  run git fetch -q origin
  # Gitignored copies (CLAUDE.local.md, .env) block a plain remove; they are copies, so --force is safe
  # once the tracked tree is clean (checked above).
  run git worktree remove --force "$dir"
  run git worktree prune

  if git merge-base --is-ancestor "$BRANCH" origin/main; then
    run git branch -D "$BRANCH"
    echo "Removed $dir and deleted merged branch $BRANCH."
  else
    echo "Removed $dir. Branch $BRANCH is not merged into origin/main, so it was kept."
  fi
}

case "$CMD" in
  add) cmd_add ;;
  list) cmd_list ;;
  remove) cmd_remove ;;
  -h|--help|help) usage ;;
  *) echo "Unknown command: $CMD" >&2; usage; exit 2 ;;
esac
