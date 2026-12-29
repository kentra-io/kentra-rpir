#!/bin/sh
# Runs every test in this repository. POSIX sh; run from the repo root.
set -e
cd "$(dirname "$0")/.." || exit 1
sh tests/sessions.test.sh
sh tests/redact.test.sh
sh tests/planning-log.test.sh
sh tests/commit-change.test.sh
sh tests/stage-start.test.sh
sh tests/demo.test.sh
sh tests/research-queue.test.sh
node tests/improvements.test.mjs
sh tests/nudge.test.sh
sh tests/migrate-layout.test.sh
node tests/check-workflows.mjs
sh tests/check-templates.sh
sh tests/check-forbidden.sh

# The plan fixtures need milestoned-plan-dag 0.5.0 or later.
mpd=${MILESTONED_PLAN_DAG:-milestoned-plan-dag}
if command -v "$mpd" >/dev/null 2>&1; then
  "$mpd" validate tests/fixtures/coarse-plan.yaml
  "$mpd" validate tests/fixtures/multi-repo-plan.yaml
else
  echo "skipping plan fixtures: $mpd not found"
fi

# The rpir CLI. CI installs Go; locally the step skips without it.
go=${GO:-go}
if command -v "$go" >/dev/null 2>&1; then
  (cd cli && "$go" test -count=1 ./...)
else
  echo "skipping rpir CLI tests: $go not found"
fi

# run.test.sh runs this script itself, so a nested run skips it.
if [ -z "${RPIR_RUN_NESTED:-}" ]; then
  sh tests/run.test.sh
fi

# The mod: validate the plugin, then run its tests on a staged copy.
# `claude plugin test <dir>` runs every *.test.ts(x) under <dir>,
# gitignored spike plugins included, so the copy holds only the mod.
if command -v claude >/dev/null 2>&1; then
  claude plugin validate .
  mod=$(mktemp -d "${TMPDIR:-/tmp}/rpir-mod.XXXXXX")
  trap 'rm -rf "$mod"' EXIT
  mkdir -p "$mod/.claude-plugin"
  cp .claude-plugin/plugin.json "$mod/.claude-plugin/plugin.json"
  cp -R hooks types "$mod/"
  claude plugin test "$mod"
else
  echo "skipping mod checks: claude not on PATH"
fi
