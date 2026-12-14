#!/bin/sh
# stage-start.sh — every kentra-rpir stage (plan, implement, self-review, review, complete, research)
# runs this first. POSIX sh.
#
#   stage-start.sh <project root> [--change <change> --stage <stage>]
#
# --change and --stage come together; the pair takes the change's claim.
# Exit 2 on a usage error.
#
# Prints, in order:
#   config: new | existing      rpir/config.yaml now holds the project id
#   mode: tracked | untracked   untracked: root is no git work tree, rpir/ is gitignored,
#                               or the config says track: false (warns when not ignored)
#   claim: taken | held | skipping claims: no remote origin
#                               only with --change; the stage releases the claim
#                               only on "claim: taken". Never released here.
#   user-config: <path>         or "user-config: missing" and instructions to follow
#
# Exit 3 when rpir is missing or older than $min_rpir (nothing is written), when the
# project uses the old layout (.kentra-rpir.yaml or .kentra-rpir/ without
# rpir/config.yaml; nothing written), when rpir/config.yaml sets an implement.mode other
# than standard or handsoff (nothing written), when `rpir list` refuses the project (a
# factory project without tracking), or when the change's claim is not available.
set -u

min_rpir=0.9.0
usage() {
  echo "kentra-rpir: usage: stage-start.sh <project root> [--change <change> --stage <stage>]" >&2
  exit 2
}

root="${1:-}"
if [ -z "$root" ] || [ ! -d "$root" ]; then usage; fi
shift
change=
stage=
while [ $# -gt 0 ]; do
  case $1 in
    --change) [ $# -ge 2 ] || usage; change=$2; shift 2 ;;
    --stage) [ $# -ge 2 ] || usage; stage=$2; shift 2 ;;
    *) usage ;;
  esac
done
if [ -z "$change" ] && [ -n "$stage" ]; then usage; fi
if [ -n "$change" ] && [ -z "$stage" ]; then usage; fi

install_line="kentra-rpir needs rpir $min_rpir or later: brew install kentra-io/tap/rpir"
ver=$(rpir --version 2>/dev/null) || ver=
ver=${ver#rpir }
ok=0
if [ "$ver" = dev ]; then
  ok=1
else
  case $ver in
    [0-9]*.[0-9]*.[0-9]*)
      IFS=. read -r a b c <<EOV
$ver
EOV
      IFS=. read -r ma mb mc <<EOV
$min_rpir
EOV
      c=${c%%[!0-9]*}
      if [ "$a" -gt "$ma" ] 2>/dev/null \
        || { [ "$a" -eq "$ma" ] && [ "$b" -gt "$mb" ]; } 2>/dev/null \
        || { [ "$a" -eq "$ma" ] && [ "$b" -eq "$mb" ] && [ "${c:-0}" -ge "$mc" ]; } 2>/dev/null; then
        ok=1
      fi ;;
  esac
fi
if [ "$ok" -ne 1 ]; then echo "$install_line"; exit 3; fi

here=$(cd "$(dirname "$0")" && pwd)
config="$root/rpir/config.yaml"

if [ ! -f "$config" ] && { [ -e "$root/.kentra-rpir.yaml" ] || [ -e "$root/.kentra-rpir" ]; }; then
  echo "kentra-rpir: this project uses the old layout; run sh $here/migrate-layout.sh $root and start again"
  exit 3
fi

if [ -f "$config" ]; then
  mode=$(awk '
    /^[^ \t#]/ { in_implement = /^implement:/; next }
    in_implement && /^[ \t]+mode:/ {
      sub(/^[ \t]+mode:[ \t]*/, ""); sub(/[ \t\r]*(#.*)?$/, ""); gsub(/["\047]/, ""); print; exit
    }
  ' "$config")
  case $mode in
    ""|standard|handsoff) ;;
    *) echo "kentra-rpir: rpir/config.yaml sets implement.mode: $mode; use standard or handsoff"; exit 3 ;;
  esac
fi

id=$(basename "$(cd "$root" && pwd)")
if [ ! -f "$config" ]; then
  mkdir -p "$root/rpir" || exit 1
  printf 'project: %s\n' "$id" > "$config"
  echo "config: new"
else
  if ! grep -q '^project:' "$config"; then
    tmp=$(mktemp "$root/rpir/.config.XXXXXX") || exit 1
    { printf 'project: %s\n' "$id"; cat "$config"; } > "$tmp" && mv "$tmp" "$config"
  fi
  echo "config: existing"
fi

if ! git -C "$root" rev-parse --is-inside-work-tree >/dev/null 2>&1 \
  || (cd "$root" && git check-ignore -q --no-index rpir/.kentra-rpir-probe); then
  echo "mode: untracked"
elif grep -q '^track:[[:space:]]*false' "$config"; then
  echo "mode: untracked"
  echo "kentra-rpir: rpir/config.yaml says track: false but .gitignore does not ignore /rpir/; add it"
else
  echo "mode: tracked"
fi

if ! err=$(cd "$root" && rpir list 2>&1 >/dev/null); then
  echo "$err"
  exit 3
fi

if [ -n "$change" ]; then
  if ! out=$(cd "$root" && rpir claim take "$change" --stage "$stage" 2>&1); then
    echo "$out"
    case $out in
      *claimLabel*)
        cat <<EOT
Ask the user for a label for this machine, such as factory-1 or workstation (never a hostname or username).
Write it as claimLabel: in ${XDG_CONFIG_HOME:-$HOME/.config}/kentra-rpir/config.yaml, then run stage-start again.
EOT
        ;;
    esac
    exit 3
  fi
  echo "claim: $(printf '%s\n' "$out" | tail -n 1)"
fi

user_config="${XDG_CONFIG_HOME:-$HOME/.config}/kentra-rpir/config.yaml"
if [ -f "$user_config" ]; then
  echo "user-config: $user_config"
else
  cat <<EOT
user-config: missing
Set up the user config before going on. Ask the user these questions in one message:
1. Record plugin findings from retros? Default yes, recorded silently.
2. Nudge about plugin findings at session start? Default no.
3. The path of the plugin source. Ask only when the answer to 2 is yes.
4. A default audit skill, e.g. ponytail:ponytail-audit? Default none.
5. A label for this machine, for claims, such as factory-1 or workstation (never a hostname or username)? Default none.
Then write $user_config from $here/../templates/user-config.yaml, with the answers in place of the defaults.
EOT
fi
