#!/usr/bin/env bash
# Print a compact view of OpenAPI files, so a reviewer reads one line per endpoint and per schema
# instead of the raw YAML (pr-review skill, "Keep the review lean").
#
# Usage:
#   scripts/spec-summary.sh                 # spec files committed on this branch since origin/main
#   scripts/spec-summary.sh --base <ref>    # ... since <ref>
#   scripts/spec-summary.sh <file.yaml>...  # the given files under api-spec/
#
# Field notation: name:type, "?" after the name means optional, "|null" nullable, "[]" array,
# "{a b}" inline object, "a|b" enum. Lengths, patterns, and examples are left out: open the YAML
# for those.
# Requires: bash 3.2+, git, jq, pnpm dependencies installed (it runs the spec bundler).

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

die() { echo "ERROR: $*" >&2; exit 1; }

BASE="origin/main"; FILES=""
while [ $# -gt 0 ]; do
  case "$1" in
    --base) shift; [ $# -gt 0 ] || die "--base needs a ref"; BASE="$1" ;;
    -h|--help) sed -n '2,13p' "$0"; exit 0 ;;
    -*) echo "Unknown option: $1" >&2; exit 2 ;;
    *) FILES="${FILES}${1#./}"$'\n' ;;
  esac
  shift
done

command -v jq >/dev/null || die "jq is required"

if [ -z "$FILES" ]; then
  FILES="$(git diff --name-only --diff-filter=d "$BASE"...HEAD -- api-spec | grep '\.yaml$' || true)"
fi
FILES="$(printf '%s\n' "$FILES" | sed '/^$/d')"
[ -n "$FILES" ] || { echo "No changed spec files."; exit 0; }

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
node scripts/bundle-spec.mjs >"$TMP/bundle.log" 2>&1 || { cat "$TMP/bundle.log" >&2; die "spec bundle failed"; }

# shellcheck disable=SC2016
DEFS='
def refname: ."$ref" | split("/") | last;
def type:
  if . == null then "-"
  elif ."$ref" then refname
  else
    (if .allOf then [.allOf[] | type] | join("&")
     elif .oneOf then [.oneOf[] | type] | join(" or ")
     elif .enum then [.enum[] | select(. != null) | tostring] | join("|")
     elif .type == "array" then (.items | type) + "[]"
     elif .properties then
       (.required // []) as $r
       | "{" + ([.properties | to_entries[] | .key as $k
           | $k + (if ($r | index($k)) then "" else "?" end) + ":" + (.value | type)] | join(" ")) + "}"
     else (.type // "any") + (if .format then "(" + .format + ")" else "" end)
     end) + (if .nullable then "|null" else "" end)
  end;
'

# One line per endpoint. Parameters and responses may be refs into components.
ENDPOINTS="$DEFS"'
. as $doc
| def deref: if ."$ref" then (."$ref" | ltrimstr("#/") | split("/")) as $p | $doc | getpath($p) else . end;
  def data:
    (.content["application/json"].schema // null) as $s
    | if $s == null then "-"
      else ([$s.allOf[]?.properties.data, $s.properties.data] | map(select(. != null)) | last) as $d
      | (if $d then $d else $s end) | type
      end;
(.paths // {}) | to_entries[] | .key as $path | (.value.parameters // []) as $shared
| .value | to_entries[] | select(.key | IN("get", "post", "put", "patch", "delete"))
| .value as $op
| ([($shared + ($op.parameters // []))[] | deref | select(.in == "query")
     | .name + (if .required then "" else "?" end) + ":" + (.schema | type)] | join(" ")) as $query
| ($op.requestBody // null | if . then deref | .content | to_entries[0].value.schema | type else "" end) as $body
| ($op.responses | to_entries) as $res
| (.key | ascii_upcase) + " " + $path
  + (if $query != "" then "  query=" + $query else "" end)
  + (if $body != "" then "  body=" + $body else "" end)
  + "  " + ([$res[] | select(.key < "400") | .key + "=" + (.value | deref | data)] | join(" "))
  + "  errors=" + ([$res[] | select(.key >= "400") | .key] | join(","))
  + "  | " + (($op.description // $op.summary // "") | gsub("\\s+"; " ") | sub(" $"; ""))
'

SCHEMAS="$DEFS"'(.components.schemas // {}) | to_entries[]
| .key + ": " + (.value | if .properties then type | ltrimstr("{") | sub("\\}$"; "") else type end)
'

: >"$TMP/schemas"
while read -r f; do
  case "$f" in
    api-spec/common.yaml) name="common" ;;
    api-spec/modules/*.yaml) name="${f#api-spec/modules/}"; name="${name%.yaml}" ;;
    *) die "not a spec file: $f" ;;
  esac
  json="api-spec/.bundled/$name.json"
  [ -f "$json" ] || die "no bundle for $f"
  echo "# $f"
  jq -r "$ENDPOINTS" "$json"
  jq -r "$SCHEMAS" "$json" >>"$TMP/schemas"
done <<EOF
$FILES
EOF

# Shared components are copied into every bundle: print each schema once.
echo
echo "# Schemas"
awk '!seen[$0]++' "$TMP/schemas"
