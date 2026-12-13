#!/bin/sh
# Tests for tests/run.sh: its Go step runs, fails the run when a Go test fails, and skips without Go.
# POSIX sh; run from the repo root.
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
fails=0
check() { # check <description> <command...>
  desc=$1; shift
  if "$@"; then echo "ok   - $desc"; else echo "FAIL - $desc"; fails=$((fails + 1)); fi
}
checkeq() { # checkeq <description> <actual> <expected>
  if [ "$2" = "$3" ]; then echo "ok   - $1"; else echo "FAIL - $1 (got [$2], want [$3])"; fails=$((fails + 1)); fi
}

root=$(mktemp -d "${TMPDIR:-/tmp}/rpir-run.XXXXXX")
trap 'rm -rf "$root"' EXIT
export RPIR_RUN_NESTED=1

if command -v go >/dev/null 2>&1; then
  (cd "$here" && sh tests/run.sh) > "$root/real.log" 2>&1
  checkeq "run.sh passes on the real tree" "$?" 0
  check "run.sh output shows the Go step" grep -q '^ok  .*github.com/kentra-io/kentra-rpir/cli' "$root/real.log"

  copy="$root/copy"
  mkdir "$copy"
  (cd "$here" && git ls-files -co --exclude-standard -z | tar -c --null -T -) | tar -x -C "$copy"
  printf 'package events\n\nimport "testing"\n\nfunc TestMadeToFail(t *testing.T) { t.Fatal("made to fail") }\n' \
    > "$copy/cli/internal/events/fail_test.go"
  (cd "$copy" && sh tests/run.sh) > "$root/fail.log" 2>&1
  code=$?
  if [ "$code" -ne 0 ]; then echo "ok   - run.sh fails when a Go test fails"; else echo "FAIL - run.sh fails when a Go test fails"; fails=$((fails + 1)); fi
else
  echo "skipping run.sh Go-step checks: go not found"
fi

out=$(cd "$here" && GO=rpir-no-such-go sh tests/run.sh 2>&1)
checkeq "run.sh with GO missing exits 0" "$?" 0
case $out in
  *"skipping rpir CLI tests: rpir-no-such-go not found"*) echo "ok   - run.sh with GO missing says it skipped" ;;
  *) echo "FAIL - run.sh with GO missing says it skipped"; fails=$((fails + 1)) ;;
esac

[ "$fails" -eq 0 ]
