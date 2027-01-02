#!/usr/bin/env bash
# Print which review lenses, rules, and skills apply to a change (pr-review skill, step 2).
#
# Usage:
#   scripts/review-scope.sh <pr-number>          # files changed in a GitHub PR
#   scripts/review-scope.sh --base <ref>         # files committed on this branch since <ref> (default origin/main)
#   scripts/review-scope.sh --files <f1> <f2>..  # explicit file list
#   Options: --repo owner/name (default: current repo, PR mode only)
#
# Rules are matched through the `paths:` list in each .agents/rules/*.md frontmatter; rules with
# `trigger: always_on` always apply. Lenses and their skills are mapped below. Lenses with a checklist (.agents/skills/pr-review/
# checklists/<lens>.md) print it instead of the skill list; the skills the changed files touch are
# listed for on-demand reading (skills_for_file). Rules that a checklist already distills are marked
# "covered by checklist". It also suggests the model tier for the reviewer
# (sonnet or opus, see risk_of in lib/review-risk.sh).
# Requires: bash 3.2+, git; gh for PR mode.

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RULES_DIR="$ROOT/.agents/rules"
# shellcheck source=lib/review-risk.sh
. "$ROOT/scripts/lib/review-risk.sh"

MODE="base"; PR=""; BASE="origin/main"; REPO=""; FILES=""
while [ $# -gt 0 ]; do
  case "$1" in
    --base) shift; MODE="base"; BASE="${1:-origin/main}" ;;
    --files) shift; MODE="files"; while [ $# -gt 0 ]; do FILES="${FILES}${1}"$'\n'; shift; done; break ;;
    --repo) shift; REPO="${1:-}" ;;
    -h|--help) sed -n '2,16p' "$0"; exit 0 ;;
    -*) echo "Unknown option: $1" >&2; exit 2 ;;
    *) MODE="pr"; PR="$1" ;;
  esac
  shift
done

die() { echo "ERROR: $*" >&2; exit 1; }

CHANGED_LINES=""
case "$MODE" in
  pr)
    command -v gh >/dev/null || die "gh is required for PR mode"
    FILES="$(gh pr diff "$PR" ${REPO:+--repo "$REPO"} --name-only)"
    CHANGED_LINES="$(gh pr view "$PR" ${REPO:+--repo "$REPO"} --json additions,deletions --jq '.additions + .deletions')" ;;
  base)
    FILES="$(cd "$ROOT" && git diff --name-only "$BASE"...HEAD)"
    CHANGED_LINES="$(cd "$ROOT" && git diff --numstat "$BASE"...HEAD | awk '{a += $1 + $2} END {print a + 0}')" ;;
esac
FILES="$(printf '%s\n' "$FILES" | sed '/^$/d' | sort -u)"
[ -n "$FILES" ] || { echo "No changed files."; exit 0; }

# Glob from a rule's paths: list -> bash [[ ]] pattern (where * also matches /).
to_pattern() {
  local p="$1"
  p="${p//\*\*\//*}"
  p="${p//\*\*/*}"
  printf '%s' "$p"
}

# Lens of a file (one per file; "other" when nothing specific applies).
lens_of() {
  case "$1" in
    */migrations/*|migrations/*) echo "migrations" ;;
    *.go|go.work|go.work.sum|*/go.mod|*/go.sum) echo "go" ;;
    api-spec/*) echo "api" ;;
    apps/cafe/*|apps/warehouse/*|packages/ui/*|packages/web-core/*|packages/web-kit/*|packages/domain/*|packages/design-tokens/*) echo "svelte" ;;
    apps/pos/*|apps/kds/*|apps/ess/*|packages/dart/*|*.dart) echo "flutter" ;;
    docs/*) echo "docs" ;;
    .github/*|scripts/*|*.sh) echo "ci" ;;
    .agents/*|.claude/*|AGENTS.md|CLAUDE.md) echo "agents" ;;
    *) echo "other" ;;
  esac
}

skills_of() {
  case "$1" in
    go) echo "go-best-practices, go-security-audit (handlers, auth, SQL, secrets), go-test-generator, rbac-lookup (permissions), observability-health (health/metrics)" ;;
    migrations) echo "db-migration" ;;
    api) echo "add-endpoint; read the spec through scripts/spec-summary.sh first" ;;
    svelte) echo "svelte-runes, feature-architecture, api-integration, tanstack-svelte (tables), superforms (forms), interaction-states, cva-tailwind, ux-audit (visible UI)" ;;
    flutter) echo "flutter-feature-testing, offline-schema-and-sync (synced tables), flutter-api-integration, flutter-build-check" ;;
    docs) echo "new-prd, new-adr, new-user-story (structure and IDs)" ;;
    ci) echo "none: check bash 3.2 compatibility, that every action tag exists, pinned tool versions" ;;
    agents) echo "none: keep AGENTS.md, .agents/ and the dual rule frontmatter in sync, symlinks untouched" ;;
    *) echo "none" ;;
  esac
}

CHECKLIST_DIR=".agents/skills/pr-review/checklists"

# Skills a single changed file touches, one per line (lenses go and svelte; others use skills_of).
skills_for_file() {
  case "$1" in
    *.md) return ;;
  esac
  case "$(lens_of "$1")" in
    go)
      echo "go-best-practices"
      case "$1" in *_test.go) echo "go-test-generator" ;; esac
      case "$1" in *handler*|*delivery*|*auth*|*middleware*|*jwt*|*session*|*password*|*repository*|*infrastructure*) echo "go-security-audit" ;; esac
      case "$1" in *permission*|*rbac*|*lookup*|*role*) echo "rbac-lookup" ;; esac
      case "$1" in *health*|*metric*|*ready*) echo "observability-health" ;; esac
      ;;
    svelte)
      case "$1" in *.svelte|*.svelte.ts) echo "svelte-runes" ;; esac
      case "$1" in apps/*/src/features/*|packages/domain/*) echo "feature-architecture" ;; esac
      case "$1" in *.dto.ts|*.repository.impl.ts|*.repository.mock.ts|*mock-config*|packages/web-core/*|packages/web-kit/*) echo "api-integration" ;; esac
      case "$1" in *table*|*Table*) echo "tanstack-svelte" ;; esac
      case "$1" in *form*|*Form*) echo "superforms" ;; esac
      case "$1" in packages/ui/*.variants.ts|packages/ui/*.svelte) echo "cva-tailwind" ;; esac
      case "$1" in *.svelte) echo "interaction-states" ;; esac
      case "$1" in apps/*/src/*.svelte) echo "ux-audit" ;; esac
      ;;
  esac
}

# Backend module a file belongs to, for the cross-module check (wiring in apps/*-api does not count).
unit_of() {
  case "$1" in
    *.md) ;;
    packages/go-core/modules/*) echo "$1" | cut -d/ -f1-4 ;;
  esac
}

echo "Changed files: $(printf '%s\n' "$FILES" | wc -l | tr -d ' ')"

LENSES="$(printf '%s\n' "$FILES" | while read -r f; do lens_of "$f"; done | sort -u)"
echo
echo "Lenses:"
for l in $LENSES; do
  n="$(printf '%s\n' "$FILES" | while read -r f; do if [ "$(lens_of "$f")" = "$l" ]; then echo x; fi; done | wc -l | tr -d ' ')"
  if [ -f "$ROOT/$CHECKLIST_DIR/$l.md" ]; then
    echo "  - $l ($n files); checklist: $CHECKLIST_DIR/$l.md (replaces reading the skills)"
  else
    echo "  - $l ($n files); skills: $(skills_of "$l")"
  fi
done

TOUCHED="$(printf '%s\n' "$FILES" | while read -r f; do skills_for_file "$f"; done | sed '/^$/d' | sort -u | tr '\n' ' ')"
if [ -n "$TOUCHED" ]; then
  echo
  echo "Skills the changed files touch (open only to confirm a finding): $TOUCHED"
fi

ALWAYS=""; MATCHED=""
for rule in "$RULES_DIR"/*.md; do
  name="$(basename "$rule" .md)"
  front="$(awk 'NR==1 && /^---$/ {f=1; next} f && /^---$/ {exit} f {print}' "$rule")"
  if printf '%s\n' "$front" | grep -qE '^trigger: *always_on'; then
    ALWAYS="$ALWAYS $name"; continue
  fi
  paths="$(printf '%s\n' "$front" | awk '/^paths:/ {f=1; next} f && /^  - / {sub(/^  - /, ""); gsub(/"/, ""); print; next} f {exit}')"
  [ -n "$paths" ] || continue
  hits=""; count=0
  while read -r f; do
    while read -r p; do
      pat="$(to_pattern "$p")"
      # shellcheck disable=SC2053
      if [[ "$f" == $pat ]]; then
        count=$((count + 1)); if [ -z "$hits" ]; then hits="$f"; fi; break
      fi
    done <<EOF
$paths
EOF
  done <<EOF
$FILES
EOF
  if [ "$count" -gt 0 ]; then
    more=""; if [ "$count" -gt 1 ]; then more=" (+$((count - 1)) more)"; fi
    case "$name" in
      svelte-*)
        if [ -f "$ROOT/$CHECKLIST_DIR/svelte.md" ] && printf '%s\n' "$LENSES" | grep -qx svelte; then
          more="$more; covered by checklist"
        fi ;;
    esac
    MATCHED="${MATCHED}  - ${name} <- ${hits}${more}"$'\n'
  fi
done

echo
echo "Rules, always:${ALWAYS:- none}"
echo "Rules, matched by path:"
if [ -n "$MATCHED" ]; then printf '%s' "$MATCHED"; else echo "  none"; fi

RISKS="$(printf '%s\n' "$FILES" | while read -r f; do risk_of "$f"; done | sed '/^$/d' | sort -u)"
UNITS="$(printf '%s\n' "$FILES" | while read -r f; do unit_of "$f"; done | sed '/^$/d' | sort -u | wc -l | tr -d ' ')"
REASONS=""
if [ -n "$RISKS" ]; then REASONS="$(printf '%s\n' "$RISKS" | sed 's/^/    - /')"$'\n'; fi
if [ "$UNITS" -gt 1 ]; then REASONS="${REASONS}    - touches $UNITS backend modules"$'\n'; fi
if [ -n "$CHANGED_LINES" ] && [ "$CHANGED_LINES" -gt 400 ]; then
  REASONS="${REASONS}    - large diff ($CHANGED_LINES changed lines)"$'\n'
fi

echo
if [ -n "$REASONS" ]; then
  echo "Reviewer model: opus"
  printf '%s' "$REASONS"
else
  echo "Reviewer model: sonnet${CHANGED_LINES:+ ($CHANGED_LINES changed lines, no high-risk area)}"
fi

# Whether the merge gate needs a review at all (pr-review skill, section 8).
EXEMPT='^(\.agents/|\.claude/|scripts/|docs/|\.github/ISSUE_TEMPLATE/)|^(AGENTS\.md|CLAUDE\.md|apps/[^/]+/AGENTS\.md|\.github/labels\.yml|\.github/project\.json|\.github/pull_request_template\.md)$'
CODE="$(printf '%s\n' "$FILES" | grep -vE "$EXEMPT" | sed '/^$/d' || true)"
MUST="$(printf '%s\n' "$CODE" | grep -E '^(api-spec/|\.github/workflows/)|/delivery/.*\.go$' || true)"
if [ -z "$CODE" ]; then
  echo "Review required: no (tooling and docs only)"
elif [ -n "$REASONS" ]; then
  echo "Review required: yes (reasons above)"
elif [ -n "$MUST" ]; then
  echo "Review required: yes (API spec, delivery, or CI workflow)"
else
  echo "Review required: no (low risk, CI is the gate)"
fi
