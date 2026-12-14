#!/bin/sh
# Checks that hooks/hooks.json declares the rpir lifecycle hooks, guarded by
# command -v rpir.
# Also checks that the listed config keys exist in templates/config.yaml and
# templates/user-config.yaml, that templates/config.yaml sets no removed key, that the
# selfReview section holds the audit default,
# and that the self-review reviewer prompt holds its slots.
# Also checks that plugin.json's version is at least 0.7.0 (semver compare).
# Usage: sh tests/check-templates.sh [--hooks <hooks.json> | --config <yaml file> | --user-config <yaml file> | --prompt <file> | --tracker <yaml file> | --version <plugin.json>]
#   no argument: checks hooks/hooks.json, the config keys and the reviewer
#   prompt's slots, fails while docs/retro-backlog.md exists, and self-tests
#   that a missing or unguarded hook, a missing key or a missing slot fails.
#   With --hooks: checks only the hooks in that file. With --config or
#   --user-config: checks only the project or user keys against that file.
#   With --prompt: checks only the slots in that file. With --version: checks
#   only the version in that file.
#   POSIX sh; run from anywhere.
set -u
cd "$(dirname "$0")/.." || exit 1

config_file=templates/config.yaml
user_config_file=templates/user-config.yaml
prompt_file=skills/self-review/reviewer-prompt.md

# One dotted key per line; append a line to add a key.
config_keys='research.standalone
research.maxParallel
research.maxLookups
research.staleMinutes
roles.implementer
roles.review-orchestrator
implement.mode
implement.maxParallel
selfReview.reviewers
selfReview.rounds
audit.skill
audit.args'

removed_keys='roles.lead
roles.verifier
implement.cacheWindowMinutes
implement.maxAttempts
implement.maxVerifyRounds'

user_config_keys='audit.skill
audit.args'

prompt_slots='{{worktree}}
{{base}}
{{head}}
{{repo}}
{{title}}
{{source}}
{{args}}
{{decided}}'

hook_pairs='SubagentStart subagent-start
SubagentStop subagent-stop
PostToolUse post-tool-use'

check_hooks() { # check_hooks <hooks.json>
  rc=0
  while read -r event kind; do
    if grep -qF -- "\"$event\"" "$1" && grep -qF -- "command -v rpir >/dev/null 2>&1 && rpir hook $kind || true" "$1"; then
      echo "ok   - hooks.json declares $event"
    else
      echo "FAIL - hooks.json does not declare $event guarded by command -v rpir"
      rc=1
    fi
  done <<EOT
$hook_pairs
EOT
  return $rc
}

has_key() { # has_key <yaml file> <section.name>
  awk -v section="${2%%.*}" -v name="${2#*.}" '
    /^[^ \t#]/ { in_section = ($0 ~ "^" section ":") ; next }
    in_section && $0 ~ "^[ \t]+" name ":" { found = 1 }
    END { exit !found }
  ' "$1"
}

check_config() { # check_config <yaml file> <keys, one per line>
  rc=0
  while IFS= read -r key; do
    if has_key "$1" "$key"; then
      echo "ok   - config key $key"
    else
      echo "FAIL - config key $key missing from $1"
      rc=1
    fi
  done <<EOT
$2
EOT
  return $rc
}

check_removed_keys() { # check_removed_keys <yaml file>
  removed_rc=0
  while IFS= read -r key; do
    if has_key "$1" "$key"; then
      echo "FAIL - removed config key $key still set in $1"
      removed_rc=1
    fi
  done <<EOT
$removed_keys
EOT
  [ $removed_rc -eq 0 ] && echo "ok   - no removed config keys"
  return $removed_rc
}

check_audit_default() { # check_audit_default <yaml file>
  if awk '/^[^ \t#]/ { in_section = ($0 ~ /^selfReview:/) } in_section && index($0, "skill: \"{{audit.skill}}\"") { found = 1 } END { exit !found }' "$1"; then
    echo "ok   - selfReview.reviewers defaults to the audit"
    return 0
  fi
  echo "FAIL - selfReview.reviewers has no audit default in $1"
  return 1
}

check_prompt() { # check_prompt <file>
  rc=0
  while IFS= read -r slot; do
    if grep -qF -- "$slot" "$1"; then
      echo "ok   - prompt slot $slot"
    else
      echo "FAIL - prompt slot $slot missing from $1"
      rc=1
    fi
  done <<EOT
$prompt_slots
EOT
  return $rc
}

check_tracker() { # check_tracker <yaml file>
  if grep -E '^tracker:.*#.*backlog' "$1" >/dev/null; then
    echo "ok   - the tracker comment lists backlog"
    return 0
  fi
  echo "FAIL - the tracker comment in $1 does not list backlog"
  return 1
}

min_version=0.7.0

check_version() { # check_version <plugin.json>
  v=$(sed -n 's/.*"version"[ \t]*:[ \t]*"\([0-9]*\.[0-9]*\.[0-9]*\)".*/\1/p' "$1" | head -n 1)
  if [ -n "$v" ] && awk -v v="$v" -v m="$min_version" 'BEGIN {
    split(v, a, "."); split(m, b, ".")
    for (i = 1; i <= 3; i++) { if (a[i] + 0 > b[i] + 0) exit 0; if (a[i] + 0 < b[i] + 0) exit 1 }
  }'; then
    echo "ok   - version $v in $1 is at least $min_version"
    return 0
  fi
  echo "FAIL - version ${v:-unreadable} in $1 is below $min_version"
  return 1
}

if [ "${1:-}" = "--version" ]; then
  check_version "${2:?usage: check-templates.sh --version <plugin.json>}"
  exit $?
fi

if [ "${1:-}" = "--tracker" ]; then
  check_tracker "${2:?usage: check-templates.sh --tracker <yaml file>}"
  exit $?
fi

if [ "${1:-}" = "--config" ]; then
  check_config "${2:?usage: check-templates.sh --config <yaml file>}" "$config_keys"
  rc=$?
  check_audit_default "$2" || rc=1
  check_removed_keys "$2" || rc=1
  exit $rc
fi

if [ "${1:-}" = "--user-config" ]; then
  check_config "${2:?usage: check-templates.sh --user-config <yaml file>}" "$user_config_keys"
  exit $?
fi

if [ "${1:-}" = "--prompt" ]; then
  check_prompt "${2:?usage: check-templates.sh --prompt <file>}"
  exit $?
fi

if [ "${1:-}" = "--hooks" ]; then
  check_hooks "${2:?usage: check-templates.sh --hooks <hooks.json>}"
  exit $?
fi

fails=0
if [ -e docs/retro-backlog.md ]; then
  echo "FAIL - docs/retro-backlog.md still exists; import it with improvements.mjs import and delete it"
  fails=1
else
  echo "ok   - docs/retro-backlog.md is gone"
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/rpir-templates.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

check_hooks hooks/hooks.json || fails=1
if sh tests/check-templates.sh --hooks hooks/hooks.json >/dev/null 2>&1; then
  echo "ok   - a full hooks.json copy passes"
else
  echo "FAIL - self-test: full hooks.json copy failed"
  fails=1
fi
while read -r event kind; do
  grep -vF -- "rpir hook $kind" hooks/hooks.json > "$tmp/missing.json"
  sed "s/command -v rpir >\/dev\/null 2>&1 && rpir hook $kind/rpir hook $kind/" hooks/hooks.json > "$tmp/unguarded.json"
  for variant in missing unguarded; do
    out=$(sh tests/check-templates.sh --hooks "$tmp/$variant.json" 2>&1)
    rc=$?
    if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "FAIL - hooks.json does not declare $event guarded"; then
      echo "ok   - a hooks.json copy with $event $variant fails and names it"
    else
      echo "FAIL - self-test: hooks.json copy with $event $variant gave exit $rc: $out"
      fails=1
    fi
  done
done <<EOT
$hook_pairs
EOT

# Self-test: a full copy passes; a copy without one key's line fails, naming it.
self_test_config() { # self_test_config <mode flag> <yaml file> <keys> <label>
  check_config "$2" "$3" || fails=1
  cp "$2" "$tmp/full.yaml"
  if sh tests/check-templates.sh "$1" "$tmp/full.yaml" >/dev/null 2>&1; then
    echo "ok   - a full $4 copy passes"
  else
    echo "FAIL - self-test: full $4 copy failed"
    fails=1
  fi
  while IFS= read -r key; do
    awk -v section="${key%%.*}" -v name="${key#*.}" '
      /^[^ \t#]/ { in_section = ($0 ~ "^" section ":") }
      in_section && $0 ~ "^[ \t]+" name ":" { next }
      { print }
    ' "$2" > "$tmp/missing.yaml"
    out=$(sh tests/check-templates.sh "$1" "$tmp/missing.yaml" 2>&1)
    rc=$?
    if [ "$rc" -eq 1 ] && echo "$out" | grep -q "FAIL - config key $key missing"; then
      echo "ok   - a $4 copy without $key fails and names it"
    else
      echo "FAIL - self-test: $4 copy without $key gave exit $rc: $out"
      fails=1
    fi
  done <<EOT
$3
EOT
}
self_test_config --config "$config_file" "$config_keys" config
check_audit_default "$config_file" || fails=1
grep -vF -- 'skill: "{{audit.skill}}"' "$config_file" > "$tmp/no-default.yaml"
out=$(sh tests/check-templates.sh --config "$tmp/no-default.yaml" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "FAIL - selfReview.reviewers has no audit default"; then
  echo "ok   - a config copy without the audit default fails and names it"
else
  echo "FAIL - self-test: config copy without the audit default gave exit $rc: $out"
  fails=1
fi
check_removed_keys "$config_file" || fails=1
sed 's/^implement:$/implement:\
  maxVerifyRounds: 3/' "$config_file" > "$tmp/removed.yaml"
out=$(sh tests/check-templates.sh --config "$tmp/removed.yaml" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "FAIL - removed config key implement.maxVerifyRounds"; then
  echo "ok   - a config copy setting maxVerifyRounds fails and names it"
else
  echo "FAIL - self-test: config copy setting maxVerifyRounds gave exit $rc: $out"
  fails=1
fi
check_tracker "$config_file" || fails=1
sed 's/ | backlog//' "$config_file" > "$tmp/no-backlog.yaml"
out=$(sh tests/check-templates.sh --tracker "$tmp/no-backlog.yaml" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "FAIL - the tracker comment"; then
  echo "ok   - a config copy whose tracker comment lacks backlog fails and says so"
else
  echo "FAIL - self-test: config copy without backlog in the tracker comment gave exit $rc: $out"
  fails=1
fi
self_test_config --user-config "$user_config_file" "$user_config_keys" user-config

check_prompt "$prompt_file" || fails=1
if sh tests/check-templates.sh --prompt "$prompt_file" >/dev/null 2>&1; then
  echo "ok   - a full prompt copy passes"
else
  echo "FAIL - self-test: full prompt copy failed"
  fails=1
fi
while IFS= read -r slot; do
  grep -vF -- "$slot" "$prompt_file" > "$tmp/missing.md"
  out=$(sh tests/check-templates.sh --prompt "$tmp/missing.md" 2>&1)
  rc=$?
  if [ "$rc" -eq 1 ] && echo "$out" | grep -qF "FAIL - prompt slot $slot missing"; then
    echo "ok   - a prompt copy without $slot fails and names it"
  else
    echo "FAIL - self-test: prompt copy without $slot gave exit $rc: $out"
    fails=1
  fi
done <<EOT
$prompt_slots
EOT

check_version .claude-plugin/plugin.json || fails=1
for want in "0.6.9 1" "0.7.0 0" "0.7.1 0" "0.10.0 0"; do
  # shellcheck disable=SC2086 # split "version expected" into $1 and $2
  set -- $want
  sed "s/\"version\": \"[0-9.]*\"/\"version\": \"$1\"/" .claude-plugin/plugin.json > "$tmp/plugin.json"
  out=$(sh tests/check-templates.sh --version "$tmp/plugin.json" 2>&1)
  rc=$?
  if [ "$rc" -eq "$2" ] && { [ "$2" -eq 0 ] || echo "$out" | grep -q "FAIL - version $1"; }; then
    echo "ok   - version $1 gives exit $2"
  else
    echo "FAIL - self-test: version $1 gave exit $rc: $out"
    fails=1
  fi
done

exit $fails
