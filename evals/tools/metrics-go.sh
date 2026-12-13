#!/bin/sh
# usage: metrics-go.sh <grade-dir> <module-dir-in-tree> <letter>...   e.g. metrics-go.sh grade1 cli K N H
G=$(cd "$1" && pwd); mod=$2; shift 2
# the blind copies have no .git, so VCS stamping in test builds fails
export GOFLAGS=-buildvcs=false
for t in "$@"; do
  w=/tmp/eval-metrics-$t; rm -rf "${w:?}"; cp -R "$G/$t" "$w"
  ( cd "$w/$mod"
    echo "## $t"
    go test -race -count=1 -coverprofile="$w.cov" ./... 2>&1 | tail -30
    go tool cover -func="$w.cov" | tail -1
    golangci-lint run --no-config --default=none -E errcheck,govet,staticcheck,ineffassign,unused,gocyclo,gocognit,funlen,dupl,nestif,gosec,errorlint,unparam,gocritic,revive,goconst,misspell \
      --max-issues-per-linter=0 --max-same-issues=0 --output.text.path="$G/metrics/$t-lint.txt" ./... >/dev/null 2>&1
    echo "lint, production files, by linter:"; grep -v '_test.go' "$G/metrics/$t-lint.txt" | grep -oE '\(([a-z]+)\)$' | sort | uniq -c | sort -rn
    echo "production lines:"; find . -name '*.go' ! -name '*_test.go' | xargs wc -l | tail -1
    echo "test lines:"; find . -name '*_test.go' | xargs wc -l | tail -1
    echo "project check (sh tests/run.sh):"; (cd "$w" && sh tests/run.sh > "$w.run" 2>&1; echo "exit $?"; tail -3 "$w.run")
  ) > "$G/metrics/$t.txt" 2>&1
done
