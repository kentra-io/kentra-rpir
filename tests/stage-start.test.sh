#!/bin/sh
# Tests for scripts/stage-start.sh. POSIX sh; run from the repo root.
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
script="$here/scripts/stage-start.sh"
fails=0
check() { # check <description> <command...>
  desc=$1; shift
  if "$@"; then echo "ok   - $desc"; else echo "FAIL - $desc"; fails=$((fails + 1)); fi
}
checkeq() { # checkeq <description> <actual> <expected>
  if [ "$2" = "$3" ]; then echo "ok   - $1"; else echo "FAIL - $1 (got [$2], want [$3])"; fails=$((fails + 1)); fi
}

root=$(mktemp -d "${TMPDIR:-/tmp}/rpir-stage-start.XXXXXX")
trap 'rm -rf "$root"' EXIT
export XDG_CONFIG_HOME="$root/xdg"
mkdir -p "$XDG_CONFIG_HOME/kentra-rpir"
echo "plugin: {}" > "$XDG_CONFIG_HOME/kentra-rpir/config.yaml"

# An rpir stub on PATH; behaviour comes from RPIR_STUB_* variables, calls are logged to $RPIR_STUB_LOG.
stubdir="$root/stub"
mkdir -p "$stubdir"
cat > "$stubdir/rpir" <<'EOS'
#!/bin/sh
echo "$*" >> "$RPIR_STUB_LOG"
case $1 in
  --version) echo "rpir ${RPIR_STUB_VERSION:-0.9.0}" ;;
  list) [ "${RPIR_STUB_LIST_RC:-0}" -eq 0 ] || { echo "${RPIR_STUB_LIST_ERR:-}" >&2; exit "$RPIR_STUB_LIST_RC"; } ;;
  claim)
    if [ "${RPIR_STUB_CLAIM_RC:-0}" -ne 0 ]; then echo "${RPIR_STUB_CLAIM_ERR:-}" >&2; exit "$RPIR_STUB_CLAIM_RC"; fi
    echo "${RPIR_STUB_CLAIM_OUT:-taken}" ;;
esac
EOS
chmod +x "$stubdir/rpir"
export RPIR_STUB_LOG="$root/stub.log"
: > "$RPIR_STUB_LOG"
origpath=$PATH
PATH="$stubdir:$origpath"

# Old layout: exit 3, nothing written.
old="$root/old"
mkdir -p "$old/.kentra-rpir"
out=$(sh "$script" "$old"); rc=$?
checkeq "old layout exits 3" "$rc" "3"
case "$out" in *"migrate-layout.sh $old"*) echo "ok   - old layout names the migration script" ;; *) echo "FAIL - old layout message (got [$out])"; fails=$((fails + 1)) ;; esac
check "old layout writes no rpir/" test ! -e "$old/rpir"
oldfile="$root/oldfile"
mkdir -p "$oldfile"; : > "$oldfile/.kentra-rpir.yaml"
sh "$script" "$oldfile" >/dev/null; checkeq "old config file exits 3" "$?" "3"
mkdir -p "$old/rpir"; echo "project: x" > "$old/rpir/config.yaml"
sh "$script" "$old" >/dev/null; checkeq "old files beside rpir/config.yaml do not block" "$?" "0"

# Project id.
git init -q "$root/my-proj"
out=$(sh "$script" "$root/my-proj" | sed -n 1p)
checkeq "missing config prints config: new" "$out" "config: new"
checkeq "project id is the root's basename" "$(cat "$root/my-proj/rpir/config.yaml")" "project: my-proj"
printf 'project: edited\ntrack: true\n' > "$root/my-proj/rpir/config.yaml"
out=$(sh "$script" "$root/my-proj" | sed -n 1p)
checkeq "existing config prints config: existing" "$out" "config: existing"
checkeq "an edited project id is kept" "$(sed -n 1p "$root/my-proj/rpir/config.yaml")" "project: edited"
printf 'track: false\n' > "$root/my-proj/rpir/config.yaml"
sh "$script" "$root/my-proj" >/dev/null
checkeq "a missing project line is inserted first" "$(cat "$root/my-proj/rpir/config.yaml")" "project: my-proj
track: false"

# Mode.
checkeq "track: false without an ignore line is untracked" "$(sh "$script" "$root/my-proj" | grep '^mode:')" "mode: untracked"
checkeq "track: false without an ignore line warns" "$(sh "$script" "$root/my-proj" | grep -c 'does not ignore /rpir/')" "1"
printf 'project: my-proj\n' > "$root/my-proj/rpir/config.yaml"
checkeq "a git repo is tracked" "$(sh "$script" "$root/my-proj" | grep '^mode:')" "mode: tracked"
echo '/rpir/' > "$root/my-proj/.gitignore"
checkeq "rpir/ in .gitignore is untracked" "$(sh "$script" "$root/my-proj" | grep '^mode:')" "mode: untracked"
mkdir "$root/plain"
checkeq "a non-git dir is untracked" "$(sh "$script" "$root/plain" | grep '^mode:')" "mode: untracked"

# User config.
checkeq "an existing user config is named" "$(sh "$script" "$root/plain" | grep '^user-config:')" "user-config: $XDG_CONFIG_HOME/kentra-rpir/config.yaml"
rm "$XDG_CONFIG_HOME/kentra-rpir/config.yaml"
out=$(sh "$script" "$root/plain"); rc=$?
checkeq "a missing user config exits 0" "$rc" "0"
check "a missing user config prints user-config: missing" sh -c "printf '%s\n' \"\$1\" | grep -qx 'user-config: missing'" _ "$out"
check "the instructions name the template" sh -c "printf '%s\n' \"\$1\" | grep -q 'templates/user-config.yaml'" _ "$out"

check "the instructions ask the fifth question" sh -c "printf '%s\n' \"\$1\" | grep -q 'label for this machine'" _ "$out"

# rpir version gate: a PATH of symlinks to the tools the script needs, with no rpir.
norpir="$root/norpir"
mkdir -p "$norpir"
for t in sh cat grep sed git mktemp mv mkdir basename dirname tail rm; do
  p=$(command -v "$t") && ln -sf "$p" "$norpir/$t"
done
gate="$root/gate"; mkdir "$gate"
installline='kentra-rpir needs rpir 0.9.0 or later: brew install kentra-io/tap/rpir'
out=$(PATH="$norpir" "$norpir/sh" "$script" "$gate"); rc=$?
checkeq "rpir version gate: no rpir exits 3" "$rc" "3"
checkeq "rpir version gate: no rpir prints the install line" "$out" "$installline"
check "rpir version gate: nothing written" test ! -e "$gate/rpir"
out=$(RPIR_STUB_VERSION=0.8.4 sh "$script" "$gate"); rc=$?
checkeq "rpir older than 0.9.0 is refused: 0.8.4 exits 3" "$rc" "3"
checkeq "rpir older than 0.9.0 is refused: 0.8.4 prints the install line" "$out" "$installline"
for v in 0.9.0 0.10.0 1.0.0 dev; do
  RPIR_STUB_VERSION=$v sh "$script" "$gate" >/dev/null; checkeq "rpir version gate: $v passes" "$?" "0"
done

# factory project needs tracking
fac="$root/fac"; mkdir -p "$fac/rpir"
printf 'project: fac\nfactory: true\ntracker: none\n' > "$fac/rpir/config.yaml"
msg='rpir: factory: true needs tracker: backlog (it is "none")'
out=$(RPIR_STUB_LIST_RC=1 RPIR_STUB_LIST_ERR="$msg" sh "$script" "$fac"); rc=$?
checkeq "factory project needs tracking: stub exits 3" "$rc" "3"
case $out in *tracker*) echo "ok   - factory project needs tracking: names tracker" ;; *) echo "FAIL - factory project needs tracking: names tracker (got [$out])"; fails=$((fails + 1)) ;; esac
if command -v "${GO:-go}" >/dev/null 2>&1; then
  mkdir -p "$root/realbin"
  if (cd "$here/cli" && "${GO:-go}" build -o "$root/realbin/rpir" ./cmd/rpir); then
    out=$(PATH="$root/realbin:$origpath" sh "$script" "$fac"); rc=$?
    checkeq "factory project needs tracking: real rpir exits 3" "$rc" "3"
    case $out in *tracker*) echo "ok   - factory project needs tracking: real rpir names tracker" ;; *) echo "FAIL - factory project needs tracking: real rpir names tracker (got [$out])"; fails=$((fails + 1)) ;; esac
  else
    echo "FAIL - factory project needs tracking: go build"; fails=$((fails + 1))
  fi
else
  echo "skip - factory project needs tracking: real rpir: go not found"
fi

# stage needs the claim
cproj="$root/cproj"; mkdir "$cproj"
ch=rpir/changes/2026-01-01-x
: > "$RPIR_STUB_LOG"
out=$(RPIR_STUB_CLAIM_RC=1 RPIR_STUB_CLAIM_ERR="rpir: claimed by factory-1 for implement, 5m ago" sh "$script" "$cproj" --change "$ch" --stage implement); rc=$?
checkeq "stage needs the claim: claimed elsewhere exits 3" "$rc" "3"
case $out in *factory-1*) echo "ok   - stage needs the claim: names factory-1" ;; *) echo "FAIL - stage needs the claim: names factory-1 (got [$out])"; fails=$((fails + 1)) ;; esac
out=$(sh "$script" "$cproj" --change "$ch" --stage implement); rc=$?
checkeq "stage needs the claim: taken exits 0" "$rc" "0"
check "stage needs the claim: prints claim: taken" sh -c "printf '%s\n' \"\$1\" | grep -qx 'claim: taken'" _ "$out"
checkeq "stage needs the claim: both calls logged" "$(grep -c "^claim take $ch --stage implement\$" "$RPIR_STUB_LOG")" "2"

# claim take names claimLabel
out=$(RPIR_STUB_CLAIM_RC=1 RPIR_STUB_CLAIM_ERR="rpir: no claimLabel in the user config" sh "$script" "$cproj" --change "$ch" --stage implement); rc=$?
checkeq "claimLabel missing exits 3" "$rc" "3"
case $out in *"claimLabel:"*"run stage-start again"*) echo "ok   - claimLabel missing prints the instruction" ;; *) echo "FAIL - claimLabel missing prints the instruction (got [$out])"; fails=$((fails + 1)) ;; esac

# amend under a held claim
: > "$RPIR_STUB_LOG"
out=$(RPIR_STUB_CLAIM_OUT=held sh "$script" "$cproj" --change "$ch" --stage amend); rc=$?
checkeq "amend under a held claim: exits 0" "$rc" "0"
check "amend under a held claim: prints claim: held" sh -c "printf '%s\n' \"\$1\" | grep -qx 'claim: held'" _ "$out"
check "amend under a held claim: no claim release" test "$(grep -c 'claim release' "$RPIR_STUB_LOG")" = 0
out=$(RPIR_STUB_CLAIM_RC=1 RPIR_STUB_CLAIM_ERR="rpir: claimed by factory-1 for implement, 5m ago" sh "$script" "$cproj" --change "$ch" --stage amend); rc=$?
checkeq "amend under a held claim: claimed elsewhere exits 3" "$rc" "3"
case $out in *factory-1*) echo "ok   - amend under a held claim: names factory-1" ;; *) echo "FAIL - amend under a held claim: names factory-1 (got [$out])"; fails=$((fails + 1)) ;; esac

# unknown implement.mode is rejected
mproj="$root/mproj"; mkdir -p "$mproj/rpir"
printf 'project: mproj\nimplement:\n  mode: auto   # typo\n' > "$mproj/rpir/config.yaml"
: > "$RPIR_STUB_LOG"
out=$(sh "$script" "$mproj" --change "$ch" --stage implement); rc=$?
checkeq "unknown implement.mode is rejected: exits 3" "$rc" "3"
case $out in *auto*standard*handsoff*) echo "ok   - unknown implement.mode is rejected: names auto, standard and handsoff" ;; *) echo "FAIL - unknown implement.mode is rejected: names auto, standard and handsoff (got [$out])"; fails=$((fails + 1)) ;; esac
checkeq "unknown implement.mode is rejected: no claim taken" "$(grep -c 'claim take' "$RPIR_STUB_LOG")" "0"
printf 'project: mproj\nimplement:\n  mode: "handsoff"\n' > "$mproj/rpir/config.yaml"
out=$(sh "$script" "$mproj" --change "$ch" --stage implement); rc=$?
checkeq "implement.mode handsoff is accepted: exits 0" "$rc" "0"
check "implement.mode handsoff is accepted: prints claim: taken" sh -c "printf '%s\n' \"\$1\" | grep -qx 'claim: taken'" _ "$out"
printf 'project: mproj\nimplement:\n  mode: standard   \r\n' > "$mproj/rpir/config.yaml"
sh "$script" "$mproj" --change "$ch" --stage implement >/dev/null; checkeq "implement.mode with trailing whitespace is accepted" "$?" "0"
printf 'project: mproj\nreview:\n  mode: auto\nimplement:\n  maxParallel: 3\n' > "$mproj/rpir/config.yaml"
sh "$script" "$mproj" >/dev/null; checkeq "mode: outside implement is not read" "$?" "0"

# usage
sh "$script" "$cproj" --change "$ch" >/dev/null 2>&1; checkeq "usage: --change without --stage exits 2" "$?" "2"
sh "$script" "$cproj" --stage implement >/dev/null 2>&1; checkeq "usage: --stage without --change exits 2" "$?" "2"

[ "$fails" -eq 0 ] && echo "all stage-start tests passed"
exit "$fails"
