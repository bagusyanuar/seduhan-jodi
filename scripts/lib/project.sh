#!/usr/bin/env bash
# Shared helpers for the GitHub Project board. Sourced by scripts/publish-issues.sh and
# scripts/project-status.sh. Requires bash 3.2+, jq, and gh with the `project` scope.
#
# Board location comes from .github/project.json ({"owner": "...", "number": N}); callers may override
# PROJECT_OWNER and PROJECT_NUMBER before calling project_load.

PROJECT_OWNER="${PROJECT_OWNER:-}"
PROJECT_NUMBER="${PROJECT_NUMBER:-}"
PROJECT_ID=""
PROJECT_FIELDS=""   # JSON: [{name, id, options: [{name, id}]}], iterations included as options

project_load() { # $1 = repo root
  local cfg="$1/.github/project.json"
  if [ -z "$PROJECT_OWNER" ] || [ -z "$PROJECT_NUMBER" ]; then
    [ -f "$cfg" ] || { echo "ERROR: $cfg not found" >&2; return 1; }
    PROJECT_OWNER="${PROJECT_OWNER:-$(jq -r .owner "$cfg")}"
    PROJECT_NUMBER="${PROJECT_NUMBER:-$(jq -r .number "$cfg")}"
  fi
  local data
  data="$(gh api graphql -f query='
    query($login: String!, $number: Int!) {
      user(login: $login) { projectV2(number: $number) {
        id closed
        fields(first: 50) { nodes {
          ... on ProjectV2FieldCommon { id name }
          ... on ProjectV2SingleSelectField { options { id name } }
          ... on ProjectV2IterationField { configuration { iterations { id title } } }
        } }
      } } }' -f login="$PROJECT_OWNER" -F number="$PROJECT_NUMBER")" || return 1
  PROJECT_ID="$(echo "$data" | jq -r '.data.user.projectV2.id // empty')"
  [ -n "$PROJECT_ID" ] || { echo "ERROR: project $PROJECT_OWNER/$PROJECT_NUMBER not found" >&2; return 1; }
  if [ "$(echo "$data" | jq -r '.data.user.projectV2.closed')" = "true" ]; then
    echo "WARNING: project is closed; reopen with: gh project close $PROJECT_NUMBER --owner $PROJECT_OWNER --undo" >&2
  fi
  PROJECT_FIELDS="$(echo "$data" | jq -c '[.data.user.projectV2.fields.nodes[]
    | select(.id != null)
    | {name, id, options: ((.options // []) + (.configuration.iterations // [] | map({id, name: .title})))}]')"
}

project_field_id() { # $1 = field name
  echo "$PROJECT_FIELDS" | jq -r --arg f "$1" '.[] | select(.name == $f) | .id'
}

project_option_id() { # $1 = field name, $2 = option name (case-insensitive)
  echo "$PROJECT_FIELDS" | jq -r --arg f "$1" --arg o "$2" '
    .[] | select(.name == $f) | .options[] | select((.name | ascii_downcase) == ($o | ascii_downcase)) | .id'
}

project_add_issue() { # $1 = issue URL -> prints project item id (idempotent on GitHub's side)
  gh project item-add "$PROJECT_NUMBER" --owner "$PROJECT_OWNER" --url "$1" --format json --jq .id
}

project_item_for_issue() { # $1 = repo (owner/name), $2 = issue number -> item id or empty
  gh project item-list "$PROJECT_NUMBER" --owner "$PROJECT_OWNER" --format json --limit 1000 \
    --jq ".items[] | select(.content.number == $2 and .content.repository == \"$1\") | .id" | head -1
}

project_set() { # $1 = item id, $2 = field name, $3 = option name; empty option = skip
  [ -n "$3" ] || return 0
  local fid oid kind
  fid="$(project_field_id "$2")"
  oid="$(project_option_id "$2" "$3")"
  if [ -z "$fid" ] || [ -z "$oid" ]; then
    echo "WARNING: project has no field \"$2\" option \"$3\"; skipped" >&2
    return 0
  fi
  if [ "$2" = "Iteration" ]; then kind="--iteration-id"; else kind="--single-select-option-id"; fi
  gh project item-edit --id "$1" --project-id "$PROJECT_ID" --field-id "$fid" "$kind" "$oid" >/dev/null
}
