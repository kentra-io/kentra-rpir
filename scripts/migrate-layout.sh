#!/bin/sh
# migrate-layout.sh — moves a project from the old kentra-rpir layout to rpir/.
# POSIX sh, no jq. Never commits; run it by hand, then review `git status`.
#
#   migrate-layout.sh [<project root>]     default: git toplevel, else pwd
#
# Prints one line per action and nothing when there is nothing to do (no
# .kentra-rpir.yaml and no .kentra-rpir/). Moves:
#   .kentra-rpir.yaml                 -> rpir/config.yaml (changesDir, research.dir and
#                                        research.index dropped; project: added when
#                                        absent; track: false when the old change folder
#                                        or config was gitignored)
#   <changesDir>/<change>/            -> rpir/changes/<change>/
#   <change>/research/spikes/         -> <change>/.local/spikes/
#   .kentra-rpir/spikes/<change>/     -> <change>/.local/spikes/kentra-rpir-0.6/
#   <research.dir>/spikes/            -> rpir/research/.local/spikes/
#   <research.dir>/, the index        -> rpir/research/, rpir/research/index.jsonl
#   .kentra-rpir/sessions.map         -> <change>/.local/sessions, split per change
#   .kentra-rpir/reviewed/<change>/   -> <change>/.local/reviewed/
#   .kentra-rpir/implement-state*.json -> <change>/.local/implement-state.json; a finished
#                                        run's (spec in-review or done, or impl-report.md
#                                        with every milestone merged) to
#                                        <change>/.local/implement-state.finished.json
#   .kentra-rpir/research-queue/*.tsv -> each row to the queue of the change its report
#                                        path names, else of the session's last change,
#                                        else rpir/research/.local/research-queue.tsv
# A whole folder moves with one mv when its destination is absent (modes kept).
# Old path prefixes (the old changesDir and research.dir, docs/changes/ and
# docs/research/, absolute under the root, or led by the project folder's name)
# and <change>/research/spikes/ (bare research/spikes/ in a change's documents) are
# rewritten in the index, the queues, the
# implement state's change and the text files of rpir/changes and rpir/research.
# The old folders that are symlinks into rpir/ are removed, with their .gitignore
# lines. .gitignore gets rpir/**/.local/ (and /rpir/ with track: false); the old
# entries leave it (.kentra-rpir/ only once that folder is gone). It then lists
# index rows whose report is missing, and unfinished changes whose plan.yaml is
# older than schema 0.5.0.
# Nothing is overwritten: identical files are deduplicated, and different content at
# a destination stops the run. The config, index, research and change moves are
# checked first, so that stop happens before anything moves. Running it twice is safe.
#
# Exit 0 done or nothing to do; 1 a conflict or a failed step; 2 bad root.
set -u

root=${1:-}; caller=$PWD
[ -n "$root" ] || root=$(git rev-parse --show-toplevel 2> /dev/null) || root=$(pwd)
cd "$root" 2> /dev/null || { echo "kentra-rpir: migrate-layout.sh: $root is not a directory" >&2; exit 2; }
root=$(pwd); rootp=$(pwd -P); base=$(basename "$root")
rootl=$root; [ "$caller" -ef "$root" ] && rootl=$caller
[ -f .kentra-rpir.yaml ] || [ -d .kentra-rpir ] || exit 0
# Leftovers alone (logs, prompts) are no migration: documents written since are left as they are.
migrating=0
for e in .kentra-rpir.yaml .kentra-rpir/sessions.map .kentra-rpir/research-queue .kentra-rpir/reviewed .kentra-rpir/spikes .kentra-rpir/implement-state*.json; do
  [ -e "$e" ] && migrating=1
done

tmp=$(mktemp "${TMPDIR:-/tmp}/rpir-migrate.XXXXXX") || exit 1
trap 'rm -f "$tmp"' EXIT
tab=$(printf '\t')
say() { printf '%s\n' "$*"; }
conflict() {
  echo "kentra-rpir: migrate-layout.sh: $1 and $2 both exist with different content; merge them by hand, then run again" >&2
  exit 1
}

getkey() { # getkey top|research <key>: a value of .kentra-rpir.yaml, comment and quotes removed
  [ -f .kentra-rpir.yaml ] || return 0
  awk -v sect="$1" -v key="$2" '
    /^[^ \t#]/ { cur = ($0 ~ /^research:/) ? "research" : "top" }
    cur == sect && (sect == "top" ? $0 ~ ("^" key ":") : $0 ~ ("^[ \t]+" key ":")) {
      sub(/^[^:]*:[ \t]*/, ""); sub(/(^|[ \t]+)#.*$/, ""); sub(/[ \t]+$/, ""); print; exit
    }' .kentra-rpir.yaml | tr -d "\"'"
}
norm() { v=${1#./}; printf '%s' "${v%/}"; }

v=$(getkey top changesDir);   cdir=$(norm "${v:-docs/changes}")
v=$(getkey research dir);     rdir=$(norm "${v:-docs/research}")
v=$(getkey research index);   ridx=$(norm "${v:-$rdir/index.jsonl}")

# A partly migrated project (config already moved) keeps whatever sits at the default old paths.
trees=1
[ ! -f .kentra-rpir.yaml ] && [ -f rpir/config.yaml ] && trees=0

ignored=0
if git check-ignore -q --no-index "$cdir/x" 2> /dev/null || git check-ignore -q --no-index .kentra-rpir.yaml 2> /dev/null; then
  ignored=1
fi

# awk: fix(s) rewrites old path prefixes. strip=1 makes paths under the root relative.
FIX='
function rep(s, a, b,   i, out) { out = ""; while ((i = index(s, a)) > 0) { out = out substr(s, 1, i - 1) b; s = substr(s, i + length(a)) } return out s }
function repb(s, a, b,   i, out, pre) {
  out = ""
  while ((i = index(s, a)) > 0) {
    pre = out substr(s, 1, i - 1)
    out = (pre == "" || pre ~ /(^|[^A-Za-z0-9._\/-])\.\/$/ || substr(pre, length(pre), 1) !~ /[A-Za-z0-9._\/-]/) ? pre b : pre a
    s = substr(s, i + length(a))
  }
  return out s
}
function fix(s,   k, seg, out) {
  if (strip) { s = rep(s, root "/", ""); s = rep(s, rootp "/", ""); s = rep(s, rootl "/", "") }
  for (k = 1; k <= 4; k++) {
    s = rep(s, root "/" old[k], root "/" new[k]); s = rep(s, rootp "/" old[k], rootp "/" new[k]); s = rep(s, rootl "/" old[k], rootl "/" new[k])
    s = repb(s, base "/" old[k], new[k])
    s = repb(s, old[k], new[k])
  }
  out = ""
  while (match(s, /rpir\/changes\/[^\/ \t"]+\/research\/spikes\//)) {
    seg = substr(s, RSTART, RLENGTH); sub(/\/research\/spikes\/$/, "/.local/spikes/", seg)
    out = out substr(s, 1, RSTART - 1) seg; s = substr(s, RSTART + RLENGTH)
  }
  s = rep(out s, "rpir/research/spikes/", "rpir/research/.local/spikes/")
  return bare ? repb(s, "research/spikes/", ".local/spikes/") : s
}
BEGIN {
  old[1] = cdir "/"; new[1] = "rpir/changes/"; old[2] = rdir "/"; new[2] = "rpir/research/"
  old[3] = "docs/changes/"; new[3] = "rpir/changes/"; old[4] = "docs/research/"; new[4] = "rpir/research/"
}
'
fixawk() { # fixawk <strip> <program> <file>
  awk -v strip="$1" -v root="$root" -v rootp="$rootp" -v rootl="$rootl" -v bare="${BARE:-0}" -v base="$base" -v cdir="$cdir" -v rdir="$rdir" "$FIX
$2" "$3"
}
rewrite() { # rewrite <strip> <file> [quiet]: fix the whole file in place; returns 0 when it changed
  fixawk "$1" '{ t = fix($0); if (t != $0) ch = 1; print t } END { exit !ch }' "$2" > "$tmp" || return 1
  cat "$tmp" > "$2" || return 1
  [ -n "${3:-}" ] || say "rewrote old paths in $2"
  return 0
}

into_rpir() { # into_rpir <symlink>: it resolves into rpir/
  t=$(cd -P "$1" 2> /dev/null && pwd -P) || return 1
  case "$t" in "$rootp"/rpir|"$rootp"/rpir/*) return 0 ;; esac
  return 1
}

DRY=1
mvt() { # mvt <src> <dest> [nested]: merge src into dest; with DRY=1 only look for conflicts
  [ "$1" = "$2" ] && return 0
  [ -e "$1" ] || [ -L "$1" ] || return 0
  if [ -z "${3:-}" ] && [ -L "$1" ]; then
    into_rpir "$1" && return 0
    echo "kentra-rpir: migrate-layout.sh: $1 is a symlink to outside rpir/; replace it by the folder it points to, then run again" >&2
    exit 1
  fi
  if [ -L "$1" ] && [ "$1" -ef "$2" ]; then
    [ "$DRY" = 1 ] || { rm "$1" && say "removed symlink $1 (it points to $2)"; }
    return 0
  fi
  if [ -d "$1" ] && [ ! -L "$1" ]; then
    if [ ! -e "$2" ] && [ ! -L "$2" ]; then
      [ "$DRY" = 1 ] || { mkdir -p "$(dirname "$2")" && mv "$1" "$2" && say "moved $1 to $2"; }
      return 0
    fi
    if [ ! -d "$2" ]; then conflict "$1" "$2"; fi
    for e in "$1"/* "$1"/.[!.]*; do
      [ -e "$e" ] || [ -L "$e" ] || continue
      mvt "$e" "$2/${e##*/}" nested
    done
    [ "$DRY" = 1 ] || rmdir "$1" 2> /dev/null
    return 0
  fi
  if [ -e "$2" ] || [ -L "$2" ]; then
    cmp -s "$1" "$2" || conflict "$1" "$2"
    [ "$DRY" = 1 ] || { rm "$1" && say "removed $1 (same content as $2)"; }
    return 0
  fi
  [ "$DRY" = 1 ] || { mkdir -p "$(dirname "$2")" && mv "$1" "$2" && say "moved $1 to $2"; }
}

mvindex() {
  dest=rpir/research/index.jsonl
  [ -f "$ridx" ] || return 0
  [ "$ridx" = "$dest" ] && return 0
  [ "$ridx" -ef "$dest" ] && return 0
  fixawk 1 '{ print fix($0) }' "$ridx" > "$tmp"
  if [ -e "$dest" ]; then
    cmp -s "$tmp" "$dest" || conflict "$ridx" "$dest"
    [ "$DRY" = 1 ] || { rm "$ridx" && say "removed $ridx (same content as $dest)"; }
    return 0
  fi
  [ "$DRY" = 1 ] || { mkdir -p rpir/research && cat "$tmp" > "$dest" && rm "$ridx" && say "moved $ridx to $dest, with its paths rewritten"; }
}

trees() {
  [ "$trees" = 1 ] || return 0
  mvindex
  mvt "$rdir" rpir/research
  mvt "$cdir" rpir/changes
}

# Which file the new config is made from: the old one, else the one already in rpir/.
if [ -f .kentra-rpir.yaml ] && [ -f rpir/config.yaml ]; then
  cmp -s .kentra-rpir.yaml rpir/config.yaml || conflict .kentra-rpir.yaml rpir/config.yaml
fi

trees
DRY=0

# Config: project: and track: go below the leading comment block.
[ -f .kentra-rpir.yaml ] || ignored=0
src=""
if [ -f rpir/config.yaml ]; then src=rpir/config.yaml; elif [ -f .kentra-rpir.yaml ]; then src=.kentra-rpir.yaml; fi
hdr=""
if [ -z "$src" ] || ! grep -q '^project:' "$src"; then hdr="project: $base"; fi
if [ "$ignored" = 1 ] && { [ -z "$src" ] || ! grep -q '^track:' "$src"; }; then hdr="${hdr:+$hdr
}track: false"; fi
if [ -n "$src" ]; then
  HDR=$hdr awk -v tr="$ignored" '
    !done && !/^(#|[ \t]*$)/ { if (ENVIRON["HDR"] != "") print ENVIRON["HDR"]; done = 1 }
    /^[^ \t#]/ { inres = ($0 ~ /^research:/) }
    /^changesDir:/ { next }
    inres && /^[ \t]+(dir|index):/ { next }
    tr && /^track:/ { print "track: false"; next }
    { print }
    END { if (!done && ENVIRON["HDR"] != "") print ENVIRON["HDR"] }' "$src" > "$tmp"
else
  printf '%s\n' "$hdr" > "$tmp"
fi
if [ ! -f rpir/config.yaml ] || ! cmp -s "$tmp" rpir/config.yaml; then
  mkdir -p rpir && cat "$tmp" > rpir/config.yaml && say "wrote rpir/config.yaml"
fi
if [ -f .kentra-rpir.yaml ]; then rm .kentra-rpir.yaml && say "removed .kentra-rpir.yaml"; fi

trees
for s in rpir/changes/*/research/spikes; do
  [ -d "$s" ] && mvt "$s" "${s%/research/spikes}/.local/spikes"
done
[ ! -d rpir/research/spikes ] || mvt rpir/research/spikes rpir/research/.local/spikes

# Machine-local state; ignored before any of it moves, so a stop below leaves none of it addable.
if [ -f .gitignore ] && ! grep -qxF 'rpir/**/.local/' .gitignore; then
  [ -z "$(tail -c 1 .gitignore)" ] || echo >> .gitignore
  echo 'rpir/**/.local/' >> .gitignore
fi
old=.kentra-rpir
map=$old/sessions.map
changeof() { # changeof <path>: the change name a path names under rpir/changes/, if that change exists
  n=$(printf '%s\n' "$1" | sed -n 's#.*rpir/changes/\([^/][^/]*\).*#\1#p')
  [ -n "$n" ] && [ -d "rpir/changes/$n" ] && printf '%s' "$n"
}
for q in "$old"/research-queue/*.tsv; do
  [ -f "$q" ] || continue
  sid=${q##*/}; sid=${sid%.tsv}
  f=$(awk -v s="$sid" '$1 == s { f = $2 } END { print f }' "$map" 2> /dev/null)
  last=${f%/}; last=${last##*/}
  [ -n "$last" ] && [ -d "rpir/changes/$last" ] || last=""
  fixawk 0 'BEGIN { FS = OFS = "\t" } NF == 0 { next } { $4 = fix($4); print }' "$q" > "$tmp" || exit 1
  while IFS= read -r row; do
    n=$(changeof "$(printf '%s\n' "$row" | cut -f4)")
    [ -n "$n" ] || n=$last
    if [ -n "$n" ]; then dest=rpir/changes/$n/.local/research-queue.tsv; else dest=rpir/research/.local/research-queue.tsv; fi
    mkdir -p "${dest%/*}"
    [ -e "$dest" ] || (umask 077 && : > "$dest")
    id=$(awk -F "$tab" '$1 + 0 > m { m = $1 + 0 } END { print m + 1 }' "$dest")
    printf '%s\n' "$row" | awk -F "$tab" -v OFS="$tab" -v id="$id" '{ $1 = id; print }' >> "$dest"
    say "moved job $(printf '%s\n' "$row" | cut -f1) of $q to $dest as job $id"
  done < "$tmp"
  rm "$q"
done
rmdir "$old/research-queue" 2> /dev/null

if [ -f "$map" ]; then
  while read -r sid folder stage; do
    [ -n "$sid" ] || continue
    n=${folder%/}; n=${n##*/}
    if [ -d "rpir/changes/$n" ]; then
      mkdir -p "rpir/changes/$n/.local"
      grep -qxF "$sid $stage" "rpir/changes/$n/.local/sessions" 2> /dev/null || echo "$sid $stage" >> "rpir/changes/$n/.local/sessions"
    else
      say "dropped session $sid: change folder $folder does not exist"
    fi
  done < "$map"
  rm "$map" && say "split $map into the changes' .local/sessions"
fi

for r in "$old"/reviewed/*; do
  [ -d "$r" ] || continue
  n=${r##*/}
  if [ -d "rpir/changes/$n" ]; then mvt "$r" "rpir/changes/$n/.local/reviewed"; fi
done
# Its own subfolder: these spikes share names with the change's research/spikes ones.
for r in "$old"/spikes/*; do
  [ -d "$r" ] || continue
  n=${r##*/}
  if [ -d "rpir/changes/$n" ]; then mvt "$r" "rpir/changes/$n/.local/spikes/kentra-rpir-0.6"; fi
done
rmdir "$old/reviewed" "$old/spikes" 2> /dev/null

finished() { # finished <change dir> <state file>
  grep -Eq '^status:[[:space:]]*(in-review|done)([[:space:]]|$)' "$1/spec.md" 2> /dev/null && return 0
  [ -f "$1/impl-report.md" ] || return 1
  phases=$(grep -o '"phase"[[:space:]]*:[[:space:]]*"[^"]*"' "$2" | sed 's/.*"\([^"]*\)"$/\1/')
  [ -n "$phases" ] && ! printf '%s\n' "$phases" | grep -vqx merged
}
for f in "$old"/implement-state*.json; do
  [ -f "$f" ] || continue
  b=${f##*/}
  if [ "$b" = implement-state.json ]; then
    n=$(sed -n 's/.*"change"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$f" | head -n 1)
  else
    n=${b#implement-state.}; n=${n%.json}
  fi
  n=${n%/}; n=${n##*/}
  [ -n "$n" ] && [ -d "rpir/changes/$n" ] || continue
  fixawk 0 '/"change"[ \t]*:/ { $0 = fix($0) } { print }' "$f" > "$tmp" && cat "$tmp" > "$f"
  if finished "rpir/changes/$n" "$f"; then
    grep -Eq '^status:[[:space:]]*implementing' "rpir/changes/$n/spec.md" 2> /dev/null &&
      say "rpir/changes/$n: every milestone is merged and impl-report.md exists, but the spec still says implementing; finish the change by hand"
    mvt "$f" "rpir/changes/$n/.local/implement-state.finished.json"
  else
    mvt "$f" "rpir/changes/$n/.local/implement-state.json"
  fi
done

# Old path prefixes in what was moved
[ "$migrating" = 0 ] || [ ! -f rpir/research/index.jsonl ] || rewrite 1 rpir/research/index.jsonl
for q in rpir/changes/*/.local/research-queue.tsv rpir/research/.local/research-queue.tsv; do
  [ "$migrating" = 1 ] && [ -f "$q" ] || continue
  fixawk 0 'BEGIN { FS = OFS = "\t" } { $4 = fix($4); print }' "$q" > "$tmp" || exit 1
  cmp -s "$tmp" "$q" || { cat "$tmp" > "$q" && say "rewrote old paths in $q"; }
done
docs=0
for d in rpir/changes rpir/research; do
  [ "$migrating" = 1 ] && [ -d "$d" ] || continue
  find "$d" -name .local -prune -o -type f \( -name '*.md' -o -name '*.yaml' -o -name '*.yml' -o -name '*.json' -o -name '*.jsonl' -o -name '*.tsv' -o -name '*.txt' \) -print > "$tmp.list"
  while IFS= read -r t; do
    [ "$t" = rpir/research/index.jsonl ] && continue
    case $t in rpir/changes/*) BARE=1 ;; *) BARE=0 ;; esac
    rewrite 0 "$t" quiet && docs=$((docs + 1))
  done < "$tmp.list"
  rm -f "$tmp.list"
done
[ "$docs" = 0 ] || say "rewrote old paths in $docs documents under rpir/"

# Old folders that are symlinks into rpir/
links=""
for l in "$cdir" "$rdir" docs/changes docs/research; do
  if [ -L "$l" ] && into_rpir "$l"; then
    rm "$l" && say "removed symlink $l (it points into rpir/)" && links="$links
$l"
  fi
done
rmdir docs 2> /dev/null

if [ -d "$old" ]; then
  # shellcheck disable=SC2012 # ls -A only names what was left, for the user to read
  if rmdir "$old" 2> /dev/null; then say "removed $old/"; else say "left in $old/: $(ls -A "$old" | tr '\n' ' ')"; fi
fi

# .gitignore
: > "$tmp"
if [ -f .gitignore ]; then
  drop=".kentra-rpir.yaml
/.kentra-rpir.yaml
$cdir/*/research/spikes/
$rdir/spikes/"
  [ -d "$old" ] || drop="$drop
.kentra-rpir/
/.kentra-rpir/"
  for l in $links; do drop="$drop
$l
/$l
$l/
/$l/"; done
  DROP=$drop awk '
    BEGIN { n = split(ENVIRON["DROP"], d, "\n"); for (i = 1; i <= n; i++) if (d[i] != "") gone[d[i]] = 1 }
    { line[NR] = $0 }
    END {
      for (i = 1; i <= NR; i++) {
        if (line[i] in gone) continue
        if (line[i] ~ /^#.*symlink/ && (i + 1) in line && line[i + 1] in gone) continue
        print line[i]
      }
    }' .gitignore > "$tmp"
fi
want='rpir/**/.local/'
grep -q '^track:[[:space:]]*false' rpir/config.yaml 2> /dev/null && want="$want
/rpir/"
printf '%s\n' "$want" | while read -r w; do grep -qxF "$w" "$tmp" || echo "$w" >> "$tmp"; done
if [ ! -f .gitignore ] || ! cmp -s "$tmp" .gitignore; then cat "$tmp" > .gitignore && say "updated .gitignore"; fi

# Left to the user
if [ -f rpir/research/index.jsonl ]; then
  sed -n 's/.*"report"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' rpir/research/index.jsonl | while IFS= read -r p; do
    [ -e "$p" ] || say "index row's report is missing: $p"
  done
fi
for p in rpir/changes/*/plan.yaml; do
  [ -f "$p" ] || continue
  c=${p%/plan.yaml}
  grep -Eq '^status:[[:space:]]*(in-review|done)([[:space:]]|$)' "$c/spec.md" 2> /dev/null && continue
  grep -Eq '^tier:[[:space:]]*(full|light)([[:space:]]|$)' "$c/spec.md" 2> /dev/null && continue
  sv=$(sed -n 's/^schemaVersion:[[:space:]]*["'\'']*\([0-9.]*\).*/\1/p' "$p" | head -n 1)
  case "$sv" in
    0.4.0) say "$p uses plan schema 0.4.0: implement and plan upgrade it to 0.5.0 when they next run" ;;
    0.[0-3].*) say "$p uses plan schema $sv: revise it with /kentra-rpir:plan before implementing" ;;
  esac
done
exit 0
