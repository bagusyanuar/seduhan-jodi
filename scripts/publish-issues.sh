#!/usr/bin/env bash
# Publish an approved feature plan as a GitHub epic with task sub-issues and native dependencies.
#
# Usage:
#   scripts/publish-issues.sh <plan.json>                    # validate + dry run (default, changes nothing)
#   scripts/publish-issues.sh <plan.json> --apply            # create issues, sub-issues, dependencies
#   scripts/publish-issues.sh <plan.json> --create-labels    # create missing labels and milestone, then exit
#   scripts/publish-issues.sh <plan.json> --update-plans     # write each task's "implementation" into its existing
#                                                            # issue as the "### Implementation plan" section
#   Options: --repo owner/name (default: current repo)
#
# The plan format is described in .agents/skills/publish-issues/SKILL.md. Issue numbers are written back
# into the plan file, so re-running --apply never creates duplicates. Issues are added to the GitHub
# Project board in .github/project.json (fields Status, Size, Priority, System, Area, Layer, Iteration)
# unless the plan sets "project": false. A task without an implementation plan starts in Backlog even when it has
# no blockers (design tasks excepted): executing agents only take Ready tasks, and Ready means planned.
# Requires: bash 3.2+, jq, gh (authenticated). Compatible with macOS bash 3.2 (no associative arrays).

set -euo pipefail

PLAN=""
MODE="dry-run"
REPO=""

while [ $# -gt 0 ]; do
  case "$1" in
    --apply) MODE="apply" ;;
    --create-labels) MODE="create-labels" ;;
    --update-plans) MODE="update-plans" ;;
    --repo) shift; REPO="${1:-}" ;;
    -h|--help) sed -n '2,16p' "$0"; exit 0 ;;
    -*) echo "Unknown option: $1" >&2; exit 2 ;;
    *) PLAN="$1" ;;
  esac
  shift
done

die() { echo "ERROR: $*" >&2; exit 1; }

[ -n "$PLAN" ] || die "missing plan file (see --help)"
[ -f "$PLAN" ] || die "plan file not found: $PLAN"
command -v jq >/dev/null || die "jq is required"
command -v gh >/dev/null || die "gh is required"
jq empty "$PLAN" 2>/dev/null || die "plan is not valid JSON: $PLAN"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/project.sh
. "$ROOT/scripts/lib/project.sh"
LABELS_FILE="$ROOT/.github/labels.yml"
[ -f "$LABELS_FILE" ] || die "label set not found: $LABELS_FILE"

if [ -z "$REPO" ]; then
  REPO="$(gh repo view --json nameWithOwner --jq .nameWithOwner)" || die "cannot detect repo; pass --repo"
fi

# Labels defined in .github/labels.yml, as a JSON array of names.
KNOWN_LABELS="$(grep -E '^- name: ' "$LABELS_FILE" | sed -E 's/^- name: //' | jq -R . | jq -s .)"

# Layer -> title prefix and labels derived automatically.
LAYER_MAP='{
  "backend":     {"prefix": "[BE]",     "labels": ["type:task", "layer:backend"]},
  "web":         {"prefix": "[FE]",     "labels": ["type:task", "layer:web"]},
  "flutter":     {"prefix": "[FE]",     "labels": ["type:task", "layer:flutter"]},
  "integration": {"prefix": "[INT]",    "labels": ["type:task", "layer:integration"]},
  "fullstack":   {"prefix": "[FS]",     "labels": ["type:task", "layer:backend", "layer:web"]},
  "design":      {"prefix": "[DESIGN]", "labels": ["type:design"]},
  "chore":       {"prefix": "",         "labels": ["type:chore"]},
  "docs":        {"prefix": "",         "labels": ["type:docs"]}
}'

# ---------- validation ----------
VALIDATION="$(jq -r --argjson known "$KNOWN_LABELS" --argjson layers "$LAYER_MAP" '
  def err(msg): "  - " + msg;
  . as $p
  | ($p.tasks // []) as $t
  | ($t | map(.key)) as $keys
  | [
      (if ($p.epic.title // "") == "" then err("epic.title is required") else empty end),
      (if ($p.epic.title // "" | startswith("[Epic] ") | not) then err("epic.title must start with \"[Epic] \"") else empty end),
      (if ($p.milestone // "") == "" then err("milestone is required") else empty end),
      (if ($t | length) == 0 then err("tasks is empty") else empty end),
      ($keys | group_by(.) | map(select(length > 1) | err("duplicate task key: " + .[0])) | .[]),
      ($t[] | select((.key // "") == "") | err("a task has no key")),
      ($t[] | select(($layers[.layer // ""]) == null)
            | err("task " + (.key // "?") + ": unknown layer \"" + (.layer // "") + "\" (use " + ($layers | keys | join(", ")) + ")")),
      ($t[] | select($layers[.layer // ""] != null)
            | . as $task | $layers[$task.layer].prefix as $pre
            | select($pre != "" and (($task.title // "") | startswith($pre + " ") | not))
            | err("task " + $task.key + ": title must start with \"" + $pre + " \"")),
      ($t[] | . as $task | ($task.blocked_by // [])[]
            | select(. as $b | $keys | index($b) | not)
            | err("task " + $task.key + ": blocked_by \"" + . + "\" is not a task key")),
      ($t[] | select(((.acceptance // "") == "") and ((.layer // "") | IN("chore","docs") | not))
            | err("task " + .key + ": acceptance is required")),
      ($t[] | select((.implementation // "") | test("(^|\n)#{1,3} "))
            | err("task " + .key + ": implementation must not contain level 1-3 headings (use bold labels)")),
      ((($p.labels // []) + ($p.epic.labels // []) + ([$t[].labels // []] | add // []))
            | unique | map(select(. as $l | $known | index($l) | not))
            | map(err("label not in .github/labels.yml: " + .)) | .[])
    ]
  | .[]' "$PLAN")"

if [ -n "$VALIDATION" ]; then
  echo "Plan is invalid:" >&2
  echo "$VALIDATION" >&2
  exit 1
fi

# Waves: wave = 1 + max(wave of blockers). Iterating n+1 times; a wave above n-1 means a cycle.
WAVES="$(jq -c '
  .tasks as $t | ($t | length) as $n
  | reduce range(0; $n + 1) as $i (
      ($t | map({key: .key, value: 0}) | from_entries);
      . as $w | reduce $t[] as $task ($w;
        .[$task.key] = ((([($task.blocked_by // [])[] | $w[.]] | max) // -1) + 1)))
  | {waves: ., n: $n}' "$PLAN")"

if [ "$(echo "$WAVES" | jq '(.waves | [.[]] | max) > (.n - 1)')" = "true" ]; then
  die "dependency cycle among tasks (check blocked_by)"
fi

# Task keys in publish order (by wave, then plan order).
ORDER="$(jq -r --argjson w "$(echo "$WAVES" | jq '.waves')" '
  .tasks | to_entries | sort_by($w[.value.key], .key) | .[].value.key' "$PLAN")"

all_labels_for() { # $1 = task key -> comma-separated labels
  jq -r --arg k "$1" --argjson layers "$LAYER_MAP" '
    (.tasks[] | select(.key == $k)) as $t
    | ($layers[$t.layer].labels + (.labels // []) + ($t.labels // [])) | unique | join(",")' "$PLAN"
}
epic_labels() {
  jq -r '(["type:epic"] + (.labels // []) + (.epic.labels // [])) | unique | join(",")' "$PLAN"
}

# Board field values for a task key ("" = epic), as JSON {Status, Size, Priority, System, Area, Layer, Iteration}.
board_values() {
  jq -c --arg k "$1" '
    def cap: (.[0:1] | ascii_upcase) + .[1:];
    def area_name: if . == "pos" then "POS" elif . == "hris" then "HRIS" else cap end;
    . as $p
    | (if $k == "" then $p.epic else ($p.tasks[] | select(.key == $k)) end) as $t
    | (($p.labels // []) + ($t.labels // []) + (if $k == "" then [] else ($p.epic.labels // []) end)) as $labels
    | ([$labels[] | select(startswith("system:")) | ltrimstr("system:") | cap] | first) as $system
    | ([$labels[] | select(startswith("area:")) | ltrimstr("area:") | area_name] | first) as $area
    | ([$labels[] | select(startswith("priority:")) | ltrimstr("priority:") | cap] | first) as $prio
    | {
        Status: (if $k == "" then "Backlog"
                 elif (($t.blocked_by // []) | length) == 0
                      and ((($t.implementation // "") != "") or $t.layer == "design") then "Ready"
                 else "Backlog" end),
        Size: ($t.size // ""),
        Priority: ($t.priority // $prio // ""),
        System: ($system // ""),
        Area: ($area // ""),
        Layer: (if $k == "" then "" else {"backend":"Backend","web":"Web","flutter":"Flutter","integration":"Integration",
                 "fullstack":"Fullstack","design":"Design","chore":"Docs/Chore","docs":"Docs/Chore"}[$t.layer] end),
        Iteration: ($t.iteration // $p.iteration // "")
      }' "$PLAN"
}

USE_BOARD="$(jq -r 'if .project == false then "no" else "yes" end' "$PLAN")"
if [ "$USE_BOARD" = "yes" ]; then
  project_load "$ROOT" || die "cannot read the project board (set \"project\": false in the plan to skip it)"
  BOARD_ERRORS=""
  for key in "" $(jq -r '.tasks[].key' "$PLAN"); do
    vals="$(board_values "$key")"
    for field in Status Size Priority System Area Layer Iteration; do
      v="$(echo "$vals" | jq -r --arg f "$field" '.[$f]')"
      if [ -n "$v" ] && [ -z "$(project_option_id "$field" "$v")" ]; then
        BOARD_ERRORS="${BOARD_ERRORS}  - ${key:-epic}: board field $field has no option \"$v\"\n"
      fi
    done
  done
  [ -z "$BOARD_ERRORS" ] || { printf "Plan does not match the board:\n%b" "$BOARD_ERRORS" >&2; exit 1; }
fi

board_summary() { # $1 = key
  board_values "$1" | jq -r 'to_entries | map(select(.value != "") | "\(.key)=\(.value)") | join(" ")'
}

board_add() { # $1 = issue number, $2 = key ("" = epic); sets fields only when the item is new
  [ "$USE_BOARD" = "yes" ] || return 0
  local item vals field v
  item="$(project_item_for_issue "$REPO" "$1")"
  if [ -n "$item" ]; then return 0; fi
  item="$(project_add_issue "https://github.com/$REPO/issues/$1")"
  vals="$(board_values "$2")"
  for field in Status Size Priority System Area Layer Iteration; do
    v="$(echo "$vals" | jq -r --arg f "$field" '.[$f]')"
    project_set "$item" "$field" "$v"
  done
  echo "  added #$1 to the board ($(board_summary "$2"))"
}

# Replace or insert the "### Implementation plan" section of an issue body.
# $1 = current body file, $2 = plan text file, $3 = output file. Inserted before "### Dependencies" (or at the end).
set_plan_section() {
  awk -v planf="$2" '
    BEGIN { while ((getline l < planf) > 0) plan = plan l "\n" }
    { sub(/\r$/, "") }
    /^### Implementation plan[[:space:]]*$/ { skip = 1; next }
    skip && /^### / { skip = 0 }
    skip { next }
    /^### Dependencies[[:space:]]*$/ && !done { printf "### Implementation plan\n\n%s\n", plan; done = 1 }
    { print }
    END { if (!done) printf "\n### Implementation plan\n\n%s", plan }' "$1" >"$3"
}

# ---------- update plans of existing issues ----------
if [ "$MODE" = "update-plans" ]; then
  CUR="$(mktemp)"; NEW="$(mktemp)"; TXT="$(mktemp)"
  trap 'rm -f "$CUR" "$NEW" "$TXT"' EXIT
  for key in $(jq -r '.tasks[].key' "$PLAN"); do
    num="$(jq -r --arg k "$key" '.tasks[] | select(.key == $k) | .number // empty' "$PLAN")"
    jq -r --arg k "$key" '.tasks[] | select(.key == $k) | .implementation // empty' "$PLAN" >"$TXT"
    if [ ! -s "$TXT" ]; then echo "  - $key: no implementation in the plan, skipped"; continue; fi
    if [ -z "$num" ]; then echo "  - $key: not published yet (run --apply), skipped"; continue; fi
    gh issue view "$num" --repo "$REPO" --json body --jq .body >"$CUR"
    set_plan_section "$CUR" "$TXT" "$NEW"
    if cmp -s <(tr -d '\r' <"$CUR") "$NEW"; then
      echo "  - #$num ($key): unchanged"
    else
      gh issue edit "$num" --repo "$REPO" --body-file "$NEW" >/dev/null
      echo "  - #$num ($key): implementation plan written"
    fi
  done
  echo "Done. Run scripts/project-status.sh --promote-ready to move unblocked, planned tasks to Ready."
  exit 0
fi

# ---------- remote checks (read-only) ----------
REMOTE_LABELS="$(gh label list --repo "$REPO" --limit 500 --json name --jq '[.[].name]')"
NEEDED_LABELS="$(jq -c --argjson layers "$LAYER_MAP" '
  (["type:epic"] + (.labels // []) + (.epic.labels // [])
   + ([.tasks[] | $layers[.layer].labels + (.labels // [])] | add)) | unique' "$PLAN")"
MISSING_LABELS="$(jq -nr --argjson need "$NEEDED_LABELS" --argjson have "$REMOTE_LABELS" '
  $need - $have | .[]')"
MILESTONE="$(jq -r '.milestone' "$PLAN")"
MILESTONE_EXISTS="$(gh api "repos/$REPO/milestones?state=all&per_page=100" --jq \
  "[.[] | select(.title == \"$MILESTONE\")] | length")"

# ---------- create labels / milestone ----------
if [ "$MODE" = "create-labels" ]; then
  if [ -n "$MISSING_LABELS" ]; then
    echo "$MISSING_LABELS" | while read -r name; do
      color="$(awk -v n="$name" '$0=="- name: "n{f=1;next} f&&/color:/{gsub(/[" ]|color:/,"");print;exit}' "$LABELS_FILE")"
      desc="$(awk -v n="$name" '$0=="- name: "n{f=1;next} f&&/description:/{sub(/^ *description: */,"");print;exit}' "$LABELS_FILE")"
      gh label create "$name" --repo "$REPO" --color "${color:-ededed}" --description "$desc"
    done
  else
    echo "All needed labels exist."
  fi
  if [ "$MILESTONE_EXISTS" = "0" ]; then
    gh api "repos/$REPO/milestones" -X POST -f title="$MILESTONE" >/dev/null
    echo "Created milestone: $MILESTONE"
  else
    echo "Milestone exists: $MILESTONE"
  fi
  exit 0
fi

# ---------- dry run ----------
echo "Repo:      $REPO"
[ "$USE_BOARD" = "yes" ] && echo "Board:     $PROJECT_OWNER/$PROJECT_NUMBER"

echo "Milestone: $MILESTONE $( [ "$MILESTONE_EXISTS" = "0" ] && echo '(MISSING: run --create-labels)' )"
if [ -n "$MISSING_LABELS" ]; then
  echo "Missing labels on GitHub (run --create-labels): $(echo "$MISSING_LABELS" | paste -sd, -)"
fi
echo
EPIC_NUM="$(jq -r '.epic.number // empty' "$PLAN")"
echo "Epic: $(jq -r '.epic.title' "$PLAN")  [$(epic_labels)]  ${EPIC_NUM:+(exists #$EPIC_NUM)}"
[ "$USE_BOARD" = "yes" ] && echo "      board: $(board_summary "")"
CUR_WAVE=""
for key in $ORDER; do
  wave="$(echo "$WAVES" | jq -r --arg k "$key" '.waves[$k]')"
  if [ "$wave" != "$CUR_WAVE" ]; then
    echo; echo "Wave $((wave + 1)):"; CUR_WAVE="$wave"
  fi
  jq -r --arg k "$key" '
    .tasks[] | select(.key == $k)
    | "  - " + .title + (if .number then "  (exists #" + (.number|tostring) + ")" else "" end)
      + (if ((.blocked_by // []) | length) > 0 then "\n      blocked by: " + (.blocked_by | join(", ")) else "" end)
      + "\n      implementation plan: " + (if (.implementation // "") != "" then "yes"
                                          elif .layer == "design" then "not needed (design)"
                                          else "MISSING (stays in Backlog; add before handing off)" end)' "$PLAN"
  echo "      labels: $(all_labels_for "$key")"
  if [ "$USE_BOARD" = "yes" ]; then echo "      board: $(board_summary "$key")"; fi
done
echo

if [ "$MODE" != "apply" ]; then
  echo "Dry run only. Nothing was created. Re-run with --apply after approval."
  exit 0
fi

# ---------- apply ----------
[ -z "$MISSING_LABELS" ] || die "missing labels on GitHub; run --create-labels first (after approval)"
[ "$MILESTONE_EXISTS" != "0" ] || die "milestone \"$MILESTONE\" missing; run --create-labels first (after approval)"

write_number() { # $1 = key ("" for epic), $2 = number
  tmp="$(mktemp)"
  if [ -z "$1" ]; then
    jq --argjson n "$2" '.epic.number = $n' "$PLAN" >"$tmp"
  else
    jq --arg k "$1" --argjson n "$2" '(.tasks[] | select(.key == $k) | .number) = $n' "$PLAN" >"$tmp"
  fi
  mv "$tmp" "$PLAN"
}
number_of() { jq -r --arg k "$1" '.tasks[] | select(.key == $k) | .number // empty' "$PLAN"; }
issue_id() { gh api "repos/$REPO/issues/$1" --jq .id; }
create_issue() { # $1 = title, $2 = labels, $3 = body file -> prints number
  url="$(gh issue create --repo "$REPO" --title "$1" --label "$2" --milestone "$MILESTONE" --body-file "$3")"
  echo "${url##*/}"
}

BODY="$(mktemp)"
trap 'rm -f "$BODY"' EXIT

if [ -z "$EPIC_NUM" ]; then
  jq -r '
    .epic as $e
    | "### Feature\n\n" + ($e.feature // "") +
      "\n\n### Goal\n\n" + ($e.goal // "") +
      "\n\n### References\n\n" + ($e.references // "") +
      "\n\n### Technical design\n\n" + ($e.design // "_Filled by the design task._") +
      "\n\n### Plan\n\n" + ($e.plan // "Tasks are attached as sub-issues, published in dependency waves.") +
      "\n\n### Open questions and blocked parts\n\n" + ($e.open_questions // "None") +
      "\n\n### Epic done when\n\n- [ ] All sub-issues are closed\n- [ ] The PRD acceptance criteria hold in a running system\n- [ ] PRD, user stories, and the event catalog match what was built\n"' "$PLAN" >"$BODY"
  EPIC_NUM="$(create_issue "$(jq -r '.epic.title' "$PLAN")" "$(epic_labels)" "$BODY")"
  write_number "" "$EPIC_NUM"
  echo "Created epic #$EPIC_NUM"
fi
board_add "$EPIC_NUM" ""

for key in $ORDER; do
  num="$(number_of "$key")"
  if [ -z "$num" ]; then
    # Blockers are created in earlier waves, so their numbers are known here.
    deps=""
    for b in $(jq -r --arg k "$key" '.tasks[] | select(.key == $k) | (.blocked_by // [])[]' "$PLAN"); do
      bn="$(number_of "$b")"
      bt="$(jq -r --arg k "$b" '.tasks[] | select(.key == $k) | .title' "$PLAN")"
      deps="${deps}Blocked by #${bn} (${bt})\n"
    done
    jq -r --arg k "$key" --arg epic "#$EPIC_NUM" --arg deps "$deps" --argjson layers "$LAYER_MAP" '
      (.tasks[] | select(.key == $k)) as $t
      | {"backend":"Backend [BE]","web":"Frontend web [FE]","flutter":"Frontend Flutter [FE]",
         "integration":"Integration [INT]","fullstack":"Fullstack, small task [FS]",
         "design":"Design [DESIGN]","chore":"Docs or chore","docs":"Docs or chore"}[$t.layer] as $layer
      | "### Epic\n\n" + $epic +
        "\n\n### Layer\n\n" + $layer +
        "\n\n### Context\n\n" + ($t.context // "") +
        "\n\n### Scope\n\n" + ($t.scope // "") +
        "\n\n### Out of scope\n\n" + ($t.out_of_scope // "_None_") +
        "\n\n### Acceptance criteria\n\n" + ($t.acceptance // "") +
        "\n\n### Technical notes\n\n" + ($t.technical // "_None_") +
        (if ($t.implementation // "") != "" then "\n\n### Implementation plan\n\n" + $t.implementation else "" end) +
        "\n\n### Dependencies\n\n" + (if $deps == "" then "None" else ($deps | gsub("\\\\n"; "\n") | rtrimstr("\n")) end)
        + (if ($t.dependency_notes // "") != "" then "\n" + $t.dependency_notes else "" end) +
        "\n\n### Definition of Done\n\n" +
        "- [ ] API spec updated first; DTOs match the spec (Web: pnpm turbo run contract, Go: checked in review); no generated code committed\n" +
        "- [ ] Migrations have up and down, scope columns and indexes per rules\n" +
        "- [ ] Permissions seeded and checked; data scoped by company/outlet/location\n" +
        "- [ ] Events go through the outbox and are listed in docs/architecture/modules-and-events.md\n" +
        "- [ ] Audit recorded for sensitive actions\n" +
        "- [ ] Tests added (usecase, handler, and UI states as relevant) and passing\n" +
        "- [ ] PRD, user stories, or module spec updated if behavior changed\n" +
        "- [ ] PR links this issue with \"Closes #N\"\n"' "$PLAN" >"$BODY"
    title="$(jq -r --arg k "$key" '.tasks[] | select(.key == $k) | .title' "$PLAN")"
    num="$(create_issue "$title" "$(all_labels_for "$key")" "$BODY")"
    write_number "$key" "$num"
    echo "Created #$num $title"
  fi

  board_add "$num" "$key"

  # Sub-issue link (idempotent).
  if ! gh api --paginate "repos/$REPO/issues/$EPIC_NUM/sub_issues" --jq '.[].number' | grep -qx "$num"; then
    gh api "repos/$REPO/issues/$EPIC_NUM/sub_issues" -X POST -F sub_issue_id="$(issue_id "$num")" >/dev/null
    echo "  linked #$num as sub-issue of #$EPIC_NUM"
  fi

  # Native dependencies (idempotent).
  existing="$(gh api --paginate "repos/$REPO/issues/$num/dependencies/blocked_by" --jq '.[].number' || true)"
  for b in $(jq -r --arg k "$key" '.tasks[] | select(.key == $k) | (.blocked_by // [])[]' "$PLAN"); do
    bn="$(number_of "$b")"
    if ! echo "$existing" | grep -qx "$bn"; then
      gh api "repos/$REPO/issues/$num/dependencies/blocked_by" -X POST -F issue_id="$(issue_id "$bn")" >/dev/null
      echo "  #$num blocked by #$bn"
    fi
  done
done

echo
echo "Done. Epic: https://github.com/$REPO/issues/$EPIC_NUM"
