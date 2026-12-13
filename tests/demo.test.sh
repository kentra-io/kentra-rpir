#!/bin/sh
# Tests for tests/demo/run-demo.sh --print-only. POSIX sh; run from the repo root.
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
fails=0
check() { # check <description> <command...>
  desc=$1; shift
  if "$@"; then echo "ok   - $desc"; else echo "FAIL - $desc"; fails=$((fails + 1)); fi
}

tmp=$(mktemp -d "${TMPDIR:-/tmp}/rpir-demo-test.XXXXXX")
bin=$(mktemp -d "${TMPDIR:-/tmp}/rpir-demo-bin.XXXXXX")
trap 'rm -rf "$tmp" "$bin"' EXIT
tmp=$(cd "$tmp" && pwd)
project="$tmp/project"
plan="$project/rpir/changes/2026-10-16-demo-diamond/plan.yaml"

go=${GO:-go}
if command -v "$go" >/dev/null 2>&1; then
  (cd "$here/cli" && "$go" build -o "$bin/rpir" ./cmd/rpir) || { echo "demo.test.sh: go build failed"; exit 1; }
  PATH="$bin:$PATH"
fi

out=$(sh "$here/tests/demo/run-demo.sh" "$tmp" --print-only 2>&1)
check "run-demo.sh exits 0" test $? -eq 0
# shellcheck disable=SC2016 # $1 and $2 expand in the inner sh, not here
check "prints the project path" sh -c 'printf "%s\n" "$1" | grep -qF "Demo project: $2"' _ "$out" "$project"
# shellcheck disable=SC2016 # $1 and $2 expand in the inner sh, not here
check "prints the claude command" sh -c 'printf "%s\n" "$1" | grep -qF "claude --plugin-dir \"$2\" \"/kentra-rpir:implement rpir/changes/2026-10-16-demo-diamond\""' _ "$out" "$here"

mpd=${MILESTONED_PLAN_DAG:-milestoned-plan-dag}
if command -v "$mpd" >/dev/null 2>&1; then
  check "the plan validates" "$mpd" validate "$plan"
else
  echo "skip - plan validation: $mpd not found"
fi
check "clean working tree" test -z "$(git -C "$project" status --porcelain)"
check "one commit" test "$(git -C "$project" rev-list --count HEAD)" = 1
check "origin is the bare repo" test "$(git -C "$project" remote get-url origin)" = "$tmp/origin.git"
check "sh check.sh prints ok" test "$(cd "$project" && sh check.sh)" = ok

# Spec requirement 15: the fixture's contents.
spec="$project/rpir/changes/2026-10-16-demo-diamond/spec.md"
cfg="$project/rpir/config.yaml"
check "spec is status: planned" grep -qx 'status: planned' "$spec"
check "Haiku lead" grep -qF 'lead:        { agent: "kentra-rpir:lead",        model: haiku }' "$cfg"
check "Haiku implementer" grep -qF 'implementer: { agent: "kentra-rpir:implementer", model: haiku }' "$cfg"
check "Haiku verifier" grep -qF 'model: haiku }' "$cfg"
check "no pull request" grep -qF 'openPullRequest: false' "$cfg"
check "four milestones" test "$(grep -c '^  - number:' "$plan")" = 4
check "two depend on alpha" test "$(grep -c 'depends-on: \[alpha\]' "$plan")" = 2
check "delta joins beta and gamma" grep -qF 'depends-on: [beta, gamma]' "$plan"

if command -v "$go" >/dev/null 2>&1; then
  change=rpir/changes/2026-10-16-demo-diamond
  shown=$(cd "$project" && rpir show "$change"); rc=$?
  check "demo change has a log: show exits 0" test "$rc" -eq 0
  # shellcheck disable=SC2016 # $1 expands in the inner sh, not here
  check "demo change has a log: show says planned" sh -c 'printf "%s\n" "$1" | grep -q "status: planned"' _ "$shown"
  check "demo change has a log: spec still planned" grep -qx 'status: planned' "$spec"
  check "demo change has a log: events.jsonl exists" test -f "$project/$change/.local/events.jsonl"
  # shellcheck disable=SC2016 # $1 expands in the inner sh, not here
  check "demo change has a log: list works with the epic" sh -c 'cd "$1" && rpir list' _ "$project"
else
  echo "skip - demo change has a log: go not found"
fi

# With no directory, a new temporary one is made.
dout=$(sh "$here/tests/demo/run-demo.sh" --print-only 2>&1)
dproj=$(printf '%s\n' "$dout" | sed -n 's/^Demo project: //p')
check "default dir holds a project" test -d "$dproj/.git"
[ -n "$dproj" ] && rm -rf "$(dirname "$dproj")"

[ "$fails" -eq 0 ] || { echo "demo.test.sh: $fails check(s) failed"; exit 1; }
echo "demo.test.sh: ok"
