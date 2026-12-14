#!/bin/sh
# Fails when the plugin's shipped files (skills, agents, templates, workflows,
# scripts) contain a forbidden term, and when hand-edited state comes back:
# the old state file name in skills/ and README.md, or a "sets `status: X`"
# instruction in skills/, docs/process.md and README.md (rpir writes the status),
# or a removed agent (kentra-rpir:lead, verifier, advisor) in the shipped files,
# evals/ outside evals/history/, and README.md.
# Usage: sh tests/check-forbidden.sh [root]
#   no argument: checks the repo, then self-tests on scratch copies. With a
#   root: checks only that root. POSIX sh; run from anywhere.
set -u
cd "$(dirname "$0")/.." || exit 1
self="$PWD/tests/check-forbidden.sh"

# One extended regular expression per line, matched case-insensitively; append a line to add a term.
terms='(^|[^a-z])red[-/ ]green
(^|[^a-z])red runs?([^a-z]|$)
(^|[^a-z])test[- ]first
kentra-rpir:spec([^-a-z]|$)
plan-milestones
self-review\.js
research\.js([^a-z]|$)
assemble-plan
plan-writer
research\.workflow
research\.checker'

check_root() { # check_root <root>
  dirs=
  for d in skills agents templates workflows scripts; do
    [ -d "$1/$d" ] && dirs="$dirs $1/$d"
  done
  rc=0
  while IFS= read -r term; do
    hits=
    # shellcheck disable=SC2086 # $dirs is deliberately unquoted: it holds several paths
    [ -n "$dirs" ] && hits=$(grep -rniE -e "$term" $dirs 2>/dev/null)
    if [ -n "$hits" ]; then
      printf '%s\n' "$hits" | while IFS= read -r hit; do
        echo "FAIL - forbidden term '$term': $hit"
      done
      rc=1
    else
      echo "ok   - no '$term'"
    fi
  done <<EOT
$terms
EOT
  check_scoped "$1" 'implement-state\.json' skills README.md || rc=1
  skip='/evals/history/' check_scoped "$1" 'kentra-rpir:(lead|verifier|advisor)([^-a-z]|$)' skills agents templates workflows evals README.md || rc=1
# shellcheck disable=SC2016 # the backticks are literal text in the string
  check_scoped "$1" '(^|[^a-z])(sets?|edits?|marks?)( the spec.s)? `status: [a-z-]+`' skills docs/process.md README.md || rc=1
  skip='/(cli/internal/tracker/[^:]*|docs/tracker\.md):' check_scoped "$1" "backlog(\.md)?('s)? milestone" skills docs cli hooks || rc=1
  check_scoped "$1" '(^|[^a-z])cards?([^a-z]|$)' skills docs cli hooks || rc=1
  return $rc
}

# check_scoped <root> <pattern> <path>...: paths are relative to the root; a missing one is skipped.
# A hit whose line matches the regex in $skip is ignored.
check_scoped() {
  root=$1; pattern=$2; shift 2
  paths=
  for q in "$@"; do
    [ -e "$root/$q" ] && paths="$paths $root/$q"
  done
  [ -n "$paths" ] || return 0
  # shellcheck disable=SC2086 # $paths is deliberately unquoted: it holds several paths
  hits=$(grep -rHniE -e "$pattern" $paths 2>/dev/null | grep -vE -e "${skip:-^\$}")
  if [ -n "$hits" ]; then
    printf '%s\n' "$hits" | while IFS= read -r hit; do
      echo "FAIL - forbidden pattern '$pattern': $hit"
    done
    return 1
  fi
  echo "ok   - no '$pattern' in $*"
}

if [ $# -gt 0 ]; then
  check_root "$1"
  exit $?
fi

fails=0
check_root . || fails=1

tmp=$(mktemp -d "${TMPDIR:-/tmp}/rpir-forbidden.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

mkdir "$tmp/planted"
cp -R skills "$tmp/planted/skills"
target=$(find "$tmp/planted/skills" -type f | head -n 1)
echo 'Do a red run before the fix.' >> "$target"
out=$(sh "$self" "$tmp/planted" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "$target"; then
  echo "ok   - a planted forbidden term fails and its file is named"
else
  echo "FAIL - self-test: planted term gave exit $rc: $out"
  fails=1
fi

mkdir "$tmp/clean"
cp -R skills "$tmp/clean/skills"
out=$(sh "$self" "$tmp/clean" 2>&1)
rc=$?
if [ "$rc" -eq 0 ]; then
  echo "ok   - a copy without the planted term passes"
else
  echo "FAIL - self-test: clean copy gave exit $rc: $out"
  fails=1
fi

mkdir -p "$tmp/words/skills"
printf 'An ignored run.\nShow the latest first.\nRun /kentra-rpir:spec-retro after review.\nSee research/index.jsonl.\n' > "$tmp/words/skills/words.md"
out=$(sh "$self" "$tmp/words" 2>&1)
rc=$?
if [ "$rc" -eq 0 ]; then
  echo "ok   - 'ignored run', 'latest first', 'spec-retro' and 'research/index.jsonl' pass"
else
  echo "FAIL - self-test: near-miss words gave exit $rc: $out"
  fails=1
fi

mkdir "$tmp/removed"
cp -R skills "$tmp/removed/skills"
target=$(find "$tmp/removed/skills" -type f | head -n 1)
echo 'Run /kentra-rpir:spec to start.' >> "$target"
out=$(sh "$self" "$tmp/removed" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "$target"; then
  echo "ok   - a planted /kentra-rpir:spec fails and its file is named"
else
  echo "FAIL - self-test: planted /kentra-rpir:spec gave exit $rc: $out"
  fails=1
fi

mkdir "$tmp/status"
cp -R skills "$tmp/status/skills"
target=$(find "$tmp/status/skills" -type f | head -n 1)
  # shellcheck disable=SC2016 # the backticks are literal text in the pattern
echo 'Set the spec'"'"'s `status: implementing`.' >> "$target"
out=$(sh "$self" "$tmp/status" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "$target"; then
  echo "ok   - a planted hand-set status fails and its file is named"
else
  echo "FAIL - self-test: planted status line gave exit $rc: $out"
  fails=1
fi

mkdir "$tmp/oldfile"
cp README.md "$tmp/oldfile/README.md"
echo 'see implement-state.json' >> "$tmp/oldfile/README.md"
out=$(sh "$self" "$tmp/oldfile" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "$tmp/oldfile/README.md"; then
  echo "ok   - a planted implement-state.json fails and its file is named"
else
  echo "FAIL - self-test: planted old state file gave exit $rc: $out"
  fails=1
fi

mkdir "$tmp/agent"
cp -R skills "$tmp/agent/skills"
target=$(find "$tmp/agent/skills" -type f | head -n 1)
echo 'Dispatch a kentra-rpir:lead per milestone.' >> "$target"
out=$(sh "$self" "$tmp/agent" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && echo "$out" | grep -F "$target" | grep -qF 'kentra-rpir:(lead'; then
  echo "ok   - a planted kentra-rpir:lead fails and names the term"
else
  echo "FAIL - self-test: planted kentra-rpir:lead gave exit $rc: $out"
  fails=1
fi

# plant <name> <file> <line>: a copy of skills/ and docs/ with <line> appended to <file> must fail naming that file and line.
plant() {
  mkdir "$tmp/$1"
  cp -R skills docs "$tmp/$1/"
  target="$tmp/$1/$2"
  echo "$3" >> "$target"
  out=$(sh "$self" "$tmp/$1" 2>&1)
  rc=$?
  if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "$target:$(wc -l < "$target" | tr -d ' '):$3"; then
    echo "ok   - Backlog.md milestone and card stay out: a planted $1 fails and names its file and line"
  else
    echo "FAIL - self-test: planted $1 gave exit $rc: $out"
    fails=1
  fi
}
plant milestone skills/plan/SKILL.md "Create the Backlog.md milestone first."
plant card docs/process.md "Move the card to Done."

exit $fails
