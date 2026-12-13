#!/bin/sh
# Tests for scripts/commit-change.sh. POSIX sh; run from the repo root.
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
script="$here/scripts/commit-change.sh"
fails=0
check() { # check <description> <command...>
  desc=$1; shift
  if "$@"; then echo "ok   - $desc"; else echo "FAIL - $desc"; fails=$((fails + 1)); fi
}

root=$(mktemp -d "${TMPDIR:-/tmp}/rpir-commit.XXXXXX")
trap 'rm -rf "$root"' EXIT

repo="$root/repo"
mkdir -p "$repo"
git -C "$repo" init -q
git -C "$repo" config user.email test@example.com
git -C "$repo" config user.name "Test User"

change=rpir/changes/2026-10-11-demo
mkdir -p "$repo/$change"
echo "spec" > "$repo/$change/spec.md"
git -C "$repo" add -A
git -C "$repo" commit -q -m init

# 1. A change folder holding an embedded repository blocks the commit.
mkdir -p "$repo/$change/research/x"
echo "spike output" > "$repo/$change/research/x/file.txt"
git -C "$repo/$change/research/x" init -q

stdout1="$root/cc-stdout1"; stderr1="$root/cc-stderr1"
(cd "$repo" && sh "$script" "$change" "add demo") >"$stdout1" 2>"$stderr1"
rc=$?
check "embedded repo exits 1" test "$rc" -eq 1
check "embedded repo message names the offending path" grep -q 'research/x' "$stderr1"
check "embedded repo: nothing staged" sh -c "cd '$repo' && git diff --cached --quiet"

rm -rf "$repo/$change/research/x/.git"

# 2. A clean change folder commits successfully, touching only the given
# paths. An unrelated file that was already staged (e.g. by another skill
# step) must NOT be swept into this commit, and must remain staged
# afterwards — the commit is pathspec-scoped, not a blanket `git commit`.
echo "extra" > "$repo/notes.txt"
echo "unrelated" > "$repo/unrelated.txt"
git -C "$repo" add unrelated.txt

stdout2="$root/cc-stdout2"; stderr2="$root/cc-stderr2"
(cd "$repo" && sh "$script" "$change" "add demo" notes.txt) >"$stdout2" 2>"$stderr2"
rc2=$?
check "clean commit exits 0" test "$rc2" -eq 0

files=$(cd "$repo" && git show --name-only --pretty=format: HEAD | sed '/^$/d')
check "commit touched at least one file" sh -c "[ -n '$files' ]"
outside=0
for f in $files; do
  case "$f" in
    "$change"/*) ;;
    notes.txt) ;;
    *) outside=1 ;;
  esac
done
check "commit's paths are only the change folder and the extra path" test "$outside" -eq 0
check "the change folder's research file is in the commit" sh -c "printf '%s\n' \"$files\" | grep -qx '$change/research/x/file.txt'"
check "the extra path is in the commit" sh -c "printf '%s\n' \"$files\" | grep -qx 'notes.txt'"
check "an unrelated already-staged file is not swept into the commit" \
  sh -c "! printf '%s\n' \"$files\" | grep -qx 'unrelated.txt'"
check "the unrelated file remains staged after the commit" \
  sh -c "cd '$repo' && git diff --cached --name-only | grep -qx 'unrelated.txt'"

# 3. Local state present but not gitignored: refuse, name the pattern.
mkdir -p "$repo/$change/.local/spikes/y"
echo "spike" > "$repo/$change/.local/spikes/y/run.sh"
stdout3="$root/cc-stdout3"; stderr3="$root/cc-stderr3"
(cd "$repo" && sh "$script" "$change" "with local") >"$stdout3" 2>"$stderr3"
rc3=$?
check "unignored .local exits 1" test "$rc3" -eq 1
check "unignored .local message names the pattern" grep -q 'rpir/\*\*/.local/' "$stderr3"
check "unignored .local: nothing local staged" sh -c "cd '$repo' && ! git diff --cached --name-only | grep -q '\.local/'"

# 4. Once ignored, the commit goes through, the local state stays out of it,
# and a repository inside .local/ does not block it.
git -C "$repo/$change/.local/spikes/y" init -q
echo 'rpir/**/.local/' > "$repo/.gitignore"
(cd "$repo" && sh "$script" "$change" "with ignored local" .gitignore) >/dev/null 2>&1
rc4=$?
check "ignored .local: commit succeeds" test "$rc4" -eq 0
check "ignored .local: nothing local in HEAD" sh -c "cd '$repo' && ! git ls-tree -r --name-only HEAD | grep -q '\.local/'"

# 4b. A gitignored extra path (rpir/improvements/) is left out; the change still commits.
mkdir -p "$repo/rpir/improvements"
echo '{}' > "$repo/rpir/improvements/x.json"
echo "retro" > "$repo/$change/spec-retro.md"
printf 'rpir/**/.local/\nrpir/improvements/\n' > "$repo/.gitignore"
git -C "$repo" commit -q -m ignore -- .gitignore
(cd "$repo" && sh "$script" "$change" "retro" rpir/improvements) >/dev/null 2>&1
rc4b=$?
check "ignored extra path: commit succeeds" test "$rc4b" -eq 0
check "ignored extra path: the change is committed" sh -c "cd '$repo' && git ls-tree -r --name-only HEAD | grep -q 'spec-retro.md'"
check "ignored extra path: it stays out" sh -c "cd '$repo' && ! git ls-tree -r --name-only HEAD | grep -q 'rpir/improvements'"

# 5. Untracked mode: rpir/ gitignored, or no git repository at all.
repo2="$root/repo2"
mkdir -p "$repo2/$change"
git -C "$repo2" init -q
git -C "$repo2" config user.email test@example.com
git -C "$repo2" config user.name "Test User"
echo '/rpir/' > "$repo2/.gitignore"
echo "spec" > "$repo2/$change/spec.md"
out5=$(cd "$repo2" && sh "$script" "$change" "add demo" 2>&1)
rc5=$?
check "gitignored rpir/ exits 0" test "$rc5" -eq 0
check "gitignored rpir/ prints the untracked-mode line" test "$out5" = "kentra-rpir: untracked mode (rpir/ is gitignored); nothing committed"
check "gitignored rpir/ commits nothing" sh -c "cd '$repo2' && ! git rev-parse -q --verify HEAD >/dev/null"

plain="$root/plain"
mkdir -p "$plain/$change"
out6=$(cd "$plain" && sh "$script" "$change" "add demo" 2>&1)
rc6=$?
check "a non-git directory exits 0" test "$rc6" -eq 0
check "a non-git directory prints the untracked-mode line" test "$out6" = "kentra-rpir: untracked mode (not a git work tree); nothing committed"

# 6. The Backlog.md task rides the plan commit when the change is planned.
mkfix() { # mkfix <dir> <issue>: a planned change whose spec names <issue>, and a task file for TASK-1
  mkdir -p "$1/repo/rpir/changes/2026-10-11-demo" "$1/repo/backlog/tasks" "$1/sib/backlog/tasks"
  for r in repo sib; do
    git -C "$1/$r" init -q
    git -C "$1/$r" config user.email test@example.com
    git -C "$1/$r" config user.name "Test User"
  done
  echo "tracker: backlog" > "$1/repo/rpir/config.yaml"
  echo "other" > "$1/sib/other.txt"
  : > "$1/sib/backlog/config.yml"
  git -C "$1/repo" add -A && git -C "$1/repo" commit -q -m init
  git -C "$1/sib" add -A && git -C "$1/sib" commit -q -m init
  printf -- '---\ntitle: Demo\nstatus: planned\nissue: %s\n---\n' "$2" > "$1/repo/rpir/changes/2026-10-11-demo/spec.md"
}
commits() { git -C "$1" rev-list --count HEAD; }

own="$root/own"
mkfix "$own" ".#TASK-1"
echo "task" > "$own/repo/backlog/tasks/task-1 - Demo.md"
before=$(commits "$own/repo")
(cd "$own/repo" && sh "$script" rpir/changes/2026-10-11-demo "plan demo") >/dev/null 2>&1
rc7=$?
files7=$(git -C "$own/repo" show --name-only --pretty=format: HEAD | sed '/^$/d')
check "Backlog.md task in the plan commit: exits 0" test "$rc7" -eq 0
check "Backlog.md task in the plan commit: one commit holds the change folder and the task file" \
  test "$files7" = "backlog/tasks/task-1 - Demo.md
rpir/changes/2026-10-11-demo/spec.md"
check "Backlog.md task in the plan commit: no second commit" test "$(commits "$own/repo")" -eq $((before + 1))

epicfix="$root/epicfix"
mkfix "$epicfix" ".#TASK-1"
mkdir -p "$epicfix/repo/rpir/changes/2026-10-10-epic" "$epicfix/repo/backlog/milestones"
printf -- '---\ntitle: Epic\ntype: epic\nissue:\n---\n' > "$epicfix/repo/rpir/changes/2026-10-10-epic/spec.md"
git -C "$epicfix/repo" add -A && git -C "$epicfix/repo" commit -q -m epic
printf -- '---\ntitle: Demo\nstatus: planned\nepic: .#2026-10-10-epic\nissue: .#TASK-1\n---\n' > "$epicfix/repo/rpir/changes/2026-10-11-demo/spec.md"
printf -- '---\ntitle: Epic\ntype: epic\nissue: .#m-1\n---\n' > "$epicfix/repo/rpir/changes/2026-10-10-epic/spec.md"
echo "task" > "$epicfix/repo/backlog/tasks/task-1 - Demo.md"
echo "milestone" > "$epicfix/repo/backlog/milestones/m-1 - e.md"
before=$(commits "$epicfix/repo")
(cd "$epicfix/repo" && sh "$script" rpir/changes/2026-10-11-demo "plan demo") >/dev/null 2>&1
rc9=$?
check "Backlog.md task and its epic's milestone in the plan commit: exits 0" test "$rc9" -eq 0
check "Backlog.md task and its epic's milestone in the plan commit: one commit holds the change, task, epic spec and milestone" \
  test "$(git -C "$epicfix/repo" show --name-only --pretty=format: HEAD | sed '/^$/d')" = "backlog/milestones/m-1 - e.md
backlog/tasks/task-1 - Demo.md
rpir/changes/2026-10-10-epic/spec.md
rpir/changes/2026-10-11-demo/spec.md"
check "Backlog.md task and its epic's milestone in the plan commit: no second commit" test "$(commits "$epicfix/repo")" -eq $((before + 1))
check "Backlog.md task and its epic's milestone in the plan commit: the repository is clean" test -z "$(git -C "$epicfix/repo" status --porcelain)"

if command -v go >/dev/null 2>&1; then
  mkdir -p "$root/bin"
  (cd "$here/cli" && go build -o "$root/bin/rpir" ./cmd/rpir)
  sibfix="$root/sibfix"
  mkfix "$sibfix" "../sib#TASK-1"
  mkdir -p "$sibfix/sib/rpir/changes/2026-10-01-ep" "$sibfix/sib/backlog/milestones"
  printf -- '---\ntitle: Demo epic\ntype: epic\nstatus: planned\nissue: .#m-1\n---\n' > "$sibfix/sib/rpir/changes/2026-10-01-ep/spec.md"
  printf -- '---\nid: m-1\ntitle: Demo epic\n---\n' > "$sibfix/sib/backlog/milestones/m-1 - demo-epic.md"
  git -C "$sibfix/sib" add -A && git -C "$sibfix/sib" commit -q -m epic
  printf -- '---\ntitle: Demo\nstatus: planned\nepic: ../sib#2026-10-01-ep\nissue: ../sib#TASK-1\n---\n' > "$sibfix/repo/rpir/changes/2026-10-11-demo/spec.md"
  echo "task" > "$sibfix/sib/backlog/tasks/task-1 - Demo.md"
  echo "changed" >> "$sibfix/sib/other.txt"
  before_repo=$(commits "$sibfix/repo")
  before_sib=$(commits "$sibfix/sib")
  (cd "$sibfix/repo" && PATH="$root/bin:$PATH" sh "$script" rpir/changes/2026-10-11-demo "plan demo") >/dev/null 2>&1
  rc8=$?
  check "Backlog.md task committed in its repository: exits 0" test "$rc8" -eq 0
  check "Backlog.md task committed in its repository: the change's repository has the change-folder commit" \
    test "$(commits "$sibfix/repo")" -eq $((before_repo + 1))
  check "Backlog.md task committed in its repository: the change's repository commit holds the change folder" \
    test "$(git -C "$sibfix/repo" show --name-only --pretty=format: HEAD | sed '/^$/d')" = "rpir/changes/2026-10-11-demo/spec.md"
  check "Backlog.md task committed in its repository: the sibling has one new commit" \
    test "$(commits "$sibfix/sib")" -eq $((before_sib + 1))
  check "Backlog.md task committed in its repository: that commit holds only the task file" \
    test "$(git -C "$sibfix/sib" show --name-only --pretty=format: HEAD | sed '/^$/d')" = "backlog/tasks/task-1 - Demo.md"
  check "Backlog.md task committed in its repository: the other file stays modified" \
    test "$(git -C "$sibfix/sib" status --porcelain)" = " M other.txt"
  check "Backlog.md task committed in its repository: the committed epic spec and milestone are untouched" \
    test "$(git -C "$sibfix/sib" show --name-only --pretty=format: HEAD | grep -c -e epic -e milestones)" -eq 0
elif [ -n "${RPIR_REQUIRE_TOOLS:-}" ]; then
  check "Backlog.md task committed in its repository: go is installed" false
else
  echo "skipping Backlog.md task committed in its repository: go not found"
fi

[ "$fails" -eq 0 ] && echo "all commit-change tests passed"
exit "$fails"
