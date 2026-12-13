#!/bin/sh
# usage: blind.sh <grade-dir> <change-dir> <mapping-file>
# mapping-file lines: "<run> <tag> <letter>", e.g. "a7 refined L". Writes <grade-dir>/S (snapshot) and one tree per letter.
# Keep the mapping file outside <grade-dir>: graders must not see it.
set -eu
E=${EVAL_ROOT:-$HOME/kentra-rpir-evals}
G=$1 C=$2 M=$3
mkdir -p "$G/metrics" "$G/reports"
first=$(awk 'NR==1{print $1}' "$M")
if [ ! -d "$G/S" ]; then
  src=$(sed -n 's/^src=//p' "$E/runs/$first/run.conf"); base=$(sed -n 's/^base=//p' "$E/runs/$first/run.conf")
  mkdir "$G/S"; git -C "$src" archive "$base" | tar -x -C "$G/S"
fi
while read -r run tag L || [ -n "$run" ]; do
  [ -n "$run" ] || continue
  d=$G/$L; [ -e "$d" ] && { echo "exists: $d"; exit 1; }
  mkdir "$d"
  git -C "$E/runs/$run/repo" archive "$tag" | tar -x -C "$d"
  rm -rf "${d:?}/${C:?}/audit" "${d:?}/${C:?}/.local" "${d:?}/${C:?}/impl-report.md" "${d:?}/${C:?}/planning-log.jsonl"
  find "$d" -name findings.jsonl -delete
  # same spec, plan and config in every tree, so plan shape and run settings do not leak
  cp "$G/S/$C/spec.md" "$G/S/$C/plan.yaml" "$d/$C/"
  cp "$G/S/rpir/config.yaml" "$d/rpir/config.yaml"
done < "$M"
ls "$G"
