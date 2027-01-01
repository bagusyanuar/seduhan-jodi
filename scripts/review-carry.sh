#!/usr/bin/env bash
# Decide whether a passing review still covers a PR after new commits (pr-review skill, section 8).
#
# Usage:
#   scripts/review-carry.sh <pr-number> [--post]         # --post: comment the carried verdict on the PR
#   scripts/review-carry.sh --compare <reviewed> <head> [<base>]   # local commits only (default base origin/main)
#   Options: --repo owner/name (default: current repo)
#
# Output: "current" (the head itself was reviewed), "carry" or "review", then the reason.
# Exit: 0 current or carry, 3 review needed, 1 error, 2 usage.
#
# Carry needs a last full review with verdict=pass, 0 blockers, 0 majors, and a PR content change since
# then of at most MAX_LINES lines outside the high-risk areas (lib/review-risk.sh) and CI workflows.
# The PR's reviewed changes are replayed on the base the head uses now, so commits that only arrived from
# the base branch do not count. The change is always measured from the last full review, never from a
# carried verdict, so small changes cannot add up unseen. Checks are not read here: the merge gate does.
# Requires: bash 3.2+, git 2.40+; gh for PR mode.

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/review-risk.sh
. "$ROOT/scripts/lib/review-risk.sh"

MAX_LINES=30
MODE="pr"; PR=""; REPO=""; POST=0; OLD=""; HEAD_SHA=""; BASE="origin/main"

usage() { sed -n '2,17p' "$0"; }
die() { echo "ERROR: $*" >&2; exit 1; }
need_review() { echo "review: $*"; exit 3; }

while [ $# -gt 0 ]; do
  case "$1" in
    --compare)
      [ $# -ge 3 ] || { usage >&2; exit 2; }
      MODE="compare"; OLD="$2"; HEAD_SHA="$3"; shift 2
      if [ $# -gt 1 ]; then BASE="$2"; shift; fi ;;
    --post) POST=1 ;;
    --repo) shift; REPO="${1:-}" ;;
    -h|--help) usage; exit 0 ;;
    -*) echo "Unknown option: $1" >&2; exit 2 ;;
    *) PR="$1" ;;
  esac
  shift
done

cd "$ROOT"

# High-risk areas of the files on stdin. A function, because bash 3.2 misreads `case` inside $(...).
risks() {
  local f
  while IFS= read -r f; do
    case "$f" in
      .github/workflows/*) echo "CI workflows" ;;
      *) risk_of "$f" ;;
    esac
  done
}

field() { printf '%s\n' "$1" | sed -n "s/.* $2=\([^ ]*\).*/\1/p"; }

if [ "$MODE" = "pr" ]; then
  [ -n "$PR" ] || { usage >&2; exit 2; }
  command -v gh >/dev/null || die "gh is required for PR mode"
  HEAD_SHA="$(gh pr view "$PR" ${REPO:+--repo "$REPO"} --json headRefOid --jq .headRefOid)"
  BASE_REF="$(gh pr view "$PR" ${REPO:+--repo "$REPO"} --json baseRefName --jq .baseRefName)"
  MARKERS="$(gh pr view "$PR" ${REPO:+--repo "$REPO"} --json comments \
    --jq '.comments[].body | split("\n")[] | select(startswith("<!-- pr-review:"))')"
  [ -n "$MARKERS" ] || need_review "no review yet"

  NEWEST="$(printf '%s\n' "$MARKERS" | tail -n 1)"
  if [ "$(field "$NEWEST" sha)" = "$HEAD_SHA" ]; then
    [ "$(field "$NEWEST" verdict)" = "pass" ] || need_review "the newest verdict for this head is not a pass"
    echo "current: the newest verdict is for this head ($(field "$NEWEST" verdict), majors=$(field "$NEWEST" majors))"
    exit 0
  fi

  FULL="$(printf '%s\n' "$MARKERS" | grep -v ' carried_from=' | tail -n 1 || true)"
  [ -n "$FULL" ] || need_review "no full review yet"
  OLD="$(field "$FULL" sha)"
  if [ "$(field "$FULL" verdict)" != "pass" ] || [ "$(field "$FULL" blockers)" != "0" ] ||
    [ "$(field "$FULL" majors)" != "0" ]; then
    need_review "the last full review is not a clean pass"
  fi

  git fetch -q origin "$BASE_REF" "refs/pull/$PR/head" || die "cannot fetch PR $PR"
  git cat-file -e "$OLD^{commit}" 2>/dev/null || git fetch -q origin "$OLD" 2>/dev/null ||
    need_review "the reviewed commit $OLD is no longer available"
  BASE="origin/$BASE_REF"
fi

OLD="$(git rev-parse --verify "$OLD^{commit}")" || die "unknown commit"
HEAD_SHA="$(git rev-parse --verify "$HEAD_SHA^{commit}")" || die "unknown commit"
OLD_BASE="$(git merge-base "$BASE" "$OLD")" || die "no common commit with $BASE"
NEW_BASE="$(git merge-base "$BASE" "$HEAD_SHA")" || die "no common commit with $BASE"

# Tree of the reviewed changes on top of the base the head uses now.
if ! REPLAYED="$(git merge-tree --write-tree --merge-base="$OLD_BASE" "$NEW_BASE" "$OLD" 2>/dev/null)"; then
  need_review "the reviewed changes conflict with the newer base"
fi
REPLAYED="$(printf '%s\n' "$REPLAYED" | head -n 1)"

STAT="$(git -c core.quotePath=false diff --no-renames --numstat "$REPLAYED" "$HEAD_SHA")"
if [ -z "$STAT" ]; then
  REASON="only the base branch moved; the PR content is unchanged"
else
  if printf '%s\n' "$STAT" | grep -q '^-'; then need_review "a binary file changed"; fi
  LINES="$(printf '%s\n' "$STAT" | awk '{n += $1 + $2} END {print n + 0}')"
  if printf '%s\n' "$STAT" | cut -f3- | grep -q '^"'; then need_review "a file name needs quoting"; fi
  RISKS="$(printf '%s\n' "$STAT" | cut -f3- | risks | sort -u | tr '\n' ';' | sed 's/;$//; s/;/; /g')"
  [ -z "$RISKS" ] || need_review "the change touches a high-risk area: $RISKS"
  [ "$LINES" -le "$MAX_LINES" ] || need_review "$LINES lines changed since the last full review (limit $MAX_LINES)"
  REASON="$LINES lines changed since the last full review, none in a high-risk area"
fi
echo "carry: $REASON"

if [ "$POST" -eq 1 ] && [ "$MODE" = "pr" ]; then
  if [ -z "$STAT" ]; then
    TEXT="Isi PR tidak berubah sejak review itu; hanya branch dasar yang bergerak."
  else
    TEXT="Perubahan sejak review itu $LINES baris, tidak menyentuh area risiko tinggi:
$(printf '%s\n' "$STAT" | awk -F '\t' '{printf "- `%s` (+%s, -%s)\n", $3, $1, $2}')"
  fi
  gh pr comment "$PR" ${REPO:+--repo "$REPO"} --body "Verdict \`pass\` dari review \`$(printf '%.7s' "$OLD")\` berlaku untuk \`$(printf '%.7s' "$HEAD_SHA")\` tanpa review ulang (skill \`pr-review\` bagian 8).

$TEXT

<!-- pr-review: verdict=pass sha=$HEAD_SHA blockers=0 majors=0 reviewer=review-carry carried_from=$OLD -->"
fi
