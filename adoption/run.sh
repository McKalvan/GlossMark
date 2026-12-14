#!/usr/bin/env bash
# The mechanical adoption run (docs/FACTORY.md section 5): take each repository
# in adoption/corpus.tsv at its pinned commit, follow the documented first-hour
# path with no hand edit, and record what the tool did.
#
#   adoption/run.sh                 # every case; writes adoption/results.json and docs/SCORECARD.md
#   adoption/run.sh cosmicpython    # the named cases only; prints their rows, writes nothing
#
# GLOSS names the binary (default: built from this checkout). ADOPTION_WORK is
# where the clones go (default: a temporary directory, removed afterwards).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(dirname "$here")
work=${ADOPTION_WORK:-$(mktemp -d)}
[ -n "${ADOPTION_WORK:-}" ] || trap 'rm -rf "$work"' EXIT
mkdir -p "$work"

if [ -z "${GLOSS:-}" ]; then
  GLOSS="$work/gloss"
  (cd "$root" && go build -o "$GLOSS" ./cmd/gloss)
fi
export GLOSS_ACTOR=agent:adoption-run

# step <name> <command...>: run it in the case directory, keep its output in
# $work/<id>.<name>.out, and add {name, exit, seconds} to $steps.
step() {
  local name=$1 start end code=0
  shift
  start=$(date +%s.%N)
  "$@" >"$work/$id.$name.out" 2>&1 || code=$?
  end=$(date +%s.%N)
  steps=$(jq -c --arg n "$name" --argjson c "$code" --arg s "$start" --arg e "$end" \
    '. + [{name: $n, exit: $c, seconds: ((($e|tonumber) - ($s|tonumber)) * 100 | round / 100)}]' <<<"$steps")
}

run_case() {
  local id=$1 repo=$2 commit=$3 languages=$4 layout=$5 dir="$work/$1"
  steps='[]'
  if [ ! -d "$dir/.git" ]; then
    git init -q "$dir"
    git -C "$dir" remote add origin "https://github.com/$repo"
  fi
  git -C "$dir" fetch -q --depth 1 origin "$commit"
  git -C "$dir" checkout -q -f FETCH_HEAD
  git -C "$dir" clean -q -fdx
  cd "$dir"
  local files
  files=$(git ls-files | wc -l)

  step init-dry-run "$GLOSS" init --dry-run
  step onboard "$GLOSS" onboard
  step check "$GLOSS" check
  step drift "$GLOSS" drift
  local drift_json coverage_json core impl manifests
  drift_json=$("$GLOSS" drift --format json 2>/dev/null || true)
  coverage_json=$("$GLOSS" coverage --format json 2>/dev/null || true)
  core='[]' impl=0
  if [ -f .glossmark/graph.jsonl ]; then
    core=$(jq -c -s '[.[] | select(.type == "node" and .node == "concept" and .tier == "core") | .curie] | sort' .glossmark/graph.jsonl)
    impl=$(jq -s '[.[] | select(.type == "node" and .node == "concept" and .tier == "implementation")] | length' .glossmark/graph.jsonl)
  fi
  manifests=$(git ls-files -o --exclude-standard | grep -c '\(^\|/\)\.gloss\.yaml$' || true)
  local check_summary
  check_summary=$(grep '^gloss check:' "$work/$id.check.out" | tail -1 || true)

  step strip "$GLOSS" strip --export -
  local residue
  residue=$(git status --porcelain | jq -R -s -c 'split("\n") | map(select(length > 0) | .[3:])')

  jq -n -c --arg id "$id" --arg repo "$repo" --arg commit "$commit" --arg languages "$languages" --arg layout "$layout" \
    --argjson files "$files" --argjson steps "$steps" --argjson core "$core" --argjson impl "$impl" \
    --argjson manifests "$manifests" --arg check "$check_summary" --argjson residue "$residue" \
    --argjson drift "${drift_json:-null}" --argjson coverage "${coverage_json:-null}" '
    {id: $id, repository: $repo, commit: $commit, languages: $languages, layout: $layout, files: $files,
     steps: $steps,
     drafted: {core_concepts: $core, implementation_concepts: $impl, manifests: $manifests,
               proposed_links: ($coverage.proposed // 0), files_in_scope: ($coverage.in_scope_files // 0)},
     check: {errors: (($check | capture("(?<n>[0-9]+) errors").n // "0") | tonumber),
             warnings: (($check | capture("(?<n>[0-9]+) warnings").n // "0") | tonumber)},
     drift: (($drift.findings // []) | map(.kind) | group_by(.) | map({(.[0]): length}) | add // {}),
     strip_residue: $residue}'
}

cases=$(grep -v '^#' "$here/corpus.tsv")
results='[]'
while IFS=$'\t' read -r id repo commit languages layout _; do
  [ -n "$id" ] || continue
  if [ $# -gt 0 ] && ! printf '%s\n' "$@" | grep -qx "$id"; then continue; fi
  echo "adoption: $id ($repo@${commit:0:7})" >&2
  row=$(run_case "$id" "$repo" "$commit" "$languages" "$layout")
  results=$(jq -c --argjson r "$row" '. + [$r]' <<<"$results")
done <<<"$cases"

if [ $# -gt 0 ]; then
  jq . <<<"$results"
  exit 0
fi

version=$("$GLOSS" version 2>/dev/null | head -1)
# Timings and the tool's build version vary from run to run, so they stay out of
# the committed files: the same tree must always write the same bytes.
jq '{cases: map(.steps |= map(del(.seconds)))}' <<<"$results" >"$here/results.json"
jq -r -f "$here/scorecard.jq" "$here/results.json" >"$root/docs/SCORECARD.md"
echo "adoption: $version; seconds per case: $(jq -c 'map({(.id): (.steps | map(.seconds) | add * 100 | round / 100)}) | add' <<<"$results")" >&2
echo "adoption: wrote adoption/results.json and docs/SCORECARD.md" >&2
