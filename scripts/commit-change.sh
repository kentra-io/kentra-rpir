#!/bin/sh
# commit-change.sh — the planning stage's commit goes through this script so
# an embedded repository (e.g. a spike's own .git) never lands in a commit.
# Run with cwd at the project git root. POSIX sh.
#
#   commit-change.sh <change folder> <message> [extra path ...]
#
# 0. If cwd is not inside a git work tree, or rpir/ is gitignored, prints
#    "kentra-rpir: untracked mode (<reason>); nothing committed" and exits 0.
# 1. If `find <change folder> -mindepth 1 -name .git` (outside .local/) prints
#    anything, warns and exits 1 before staging anything.
# 2. If <change folder>/.local/ is non-empty and not gitignored, warns and
#    exits 1 before staging anything.
# 3. With `tracker: backlog` in rpir/config.yaml and `status: planned` in the
#    change's spec, reads the spec's `issue:` (<repo>#<task id>). For `.#<id>`
#    the task file backlog/tasks/<id> - *.md joins the extra paths, so one
#    commit holds the change folder and the task file; with `epic: .#<folder>`
#    in the spec, the epic's spec and its milestone file backlog/milestones/
#    <m-N> - *.md (from the epic's `issue: .#<m-N>`) join too when git shows
#    them modified or untracked. For another repository step 5 commits the
#    task file, and its epic's spec and milestone, there.
# 4. Drops gitignored extra paths, then runs `git add -- <change folder> <extra paths>`, capturing stderr. If
#    stderr contains "embedded git repository", resets the same paths, warns
#    and exits 1. Then runs `git commit -m <message> -- <change folder>
#    <extra paths>`.
# 5. When step 4's commit succeeded and the task is in another repository, runs
#    `rpir tracker commit <change folder> <message>`; a failure only warns.
#    Exits with the commit's status.
set -u

change="${1:-}"
message="${2:-}"
if [ -z "$change" ] || [ -z "$message" ]; then
  echo "kentra-rpir: usage: commit-change.sh <change folder> <message> [extra path ...]" >&2
  exit 1
fi
shift 2

reason=""
if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  reason="not a git work tree"
elif git check-ignore -q --no-index rpir/.kentra-rpir-probe; then
  reason="rpir/ is gitignored"
fi
if [ -n "$reason" ]; then
  echo "kentra-rpir: untracked mode ($reason); nothing committed"
  exit 0
fi

# git add and git commit fail on a gitignored path, so ignored extra paths are left out.
for p do
  shift
  git check-ignore -q --no-index "$p" || set -- "$@" "$p"
done

# Spikes under .local/ may be repositories of their own; they are gitignored.
found=$(find "$change" -mindepth 1 -path "$change/.local" -prune -o -name .git -print 2>/dev/null | head -n 1)
if [ -n "$found" ]; then
  repo=$(dirname "$found")
  echo "kentra-rpir: $repo is a git repository inside the change folder; remove it and keep only the spike files" >&2
  exit 1
fi

# Machine-local state (spikes, sessions, queues) lives in <change>/.local/ and
# is never committed: refuse when .gitignore does not cover it.
if [ -d "$change/.local" ] && [ -n "$(ls -A "$change/.local" 2>/dev/null)" ]; then
  if ! git check-ignore -q --no-index "$change/.local/.kentra-rpir-probe"; then
    echo "kentra-rpir: $change/.local/ is not gitignored; add the line 'rpir/**/.local/' to .gitignore" >&2
    exit 1
  fi
fi

# The plan commit carries the Backlog.md task: in this repository's commit when
# the task is on this board, else committed on the other board after it.
other_board=""
cfg=rpir/config.yaml
if [ -f "$cfg" ] && [ -f "$change/spec.md" ] &&
  [ "$(sed -n 's/^tracker:[[:space:]]*\([a-z]*\).*/\1/p' "$cfg" | head -n 1)" = backlog ] &&
  [ "$(sed -n 's/^status:[[:space:]]*\([a-z-]*\).*/\1/p' "$change/spec.md" | head -n 1)" = planned ]; then
  issue=$(sed -n 's/^issue:[[:space:]]*//p' "$change/spec.md" | head -n 1 | tr -d "\"'")
  case "$issue" in
    .#?*)
      id=$(printf '%s' "${issue#*#}" | tr '[:upper:]' '[:lower:]')
      task=$(find backlog/tasks -maxdepth 1 -type f -iname "$id - *.md" 2>/dev/null | head -n 1)
      [ -n "$task" ] && set -- "$@" "$task"
      epic=$(sed -n 's/^epic:[[:space:]]*//p' "$change/spec.md" | head -n 1 | tr -d "\"'")
      case "$epic" in
        .#?*)
          epic_spec="rpir/changes/${epic#*#}/spec.md"
          if [ -f "$epic_spec" ]; then
            [ -n "$(git status --porcelain -- "$epic_spec")" ] && set -- "$@" "$epic_spec"
            mid=$(sed -n 's/^issue:[[:space:]]*//p' "$epic_spec" | head -n 1 | tr -d "\"'")
            case "$mid" in
              .#m-*)
                ms=$(find backlog/milestones -maxdepth 1 -type f -name "${mid#*#} - *.md" 2>/dev/null | head -n 1)
                [ -n "$ms" ] && [ -n "$(git status --porcelain -- "$ms")" ] && set -- "$@" "$ms"
                ;;
            esac
          fi
          ;;
      esac
      ;;
    ?*#?*) other_board=1 ;;
  esac
fi

errout=$(mktemp "${TMPDIR:-/tmp}/kentra-rpir-commit.XXXXXX")
trap 'rm -f "$errout"' EXIT

git add -- "$change" "$@" 2>"$errout"

if grep -q 'embedded git repository' "$errout"; then
  repo=$(sed -n 's/.*embedded git repository:[[:space:]]*//p' "$errout" | head -n 1)
  [ -n "$repo" ] || repo="$change"
  git reset -q -- "$change" "$@"
  echo "kentra-rpir: $repo is a git repository inside the change folder; remove it and keep only the spike files" >&2
  exit 1
fi

[ -s "$errout" ] && cat "$errout" >&2

git commit -m "$message" -- "$change" "$@"
rc=$?
if [ "$rc" -eq 0 ] && [ -n "$other_board" ]; then
  rpir tracker commit "$change" "$message" ||
    echo "kentra-rpir: the Backlog.md task was not committed; run: rpir tracker commit $change '<message>'" >&2
fi
exit "$rc"
