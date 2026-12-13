#!/bin/sh
# usage: setup.sh <run> <source-repo> <base-commit> <change-dir> <plan.yaml> <verifier|check> <review-rounds>
# env:   IMPL_MODEL (opus) MAX_VERIFY (7) CONFORMANCE (1) CHECK ("sh tests/run.sh"; the project's full check, e.g. "./gradlew check")
set -eu
run=$1 src=$(cd "$2" && pwd) change=$4 plan=$(cd "$(dirname "$5")" && pwd)/$(basename "$5") gate=$6 rounds=$7
base=$(git -C "$src" rev-parse "$3")
F=$(cd "$(dirname "$0")" && pwd); E=${EVAL_ROOT:-$HOME/kentra-rpir-evals}
R=$E/runs/$run; repo=$R/repo
[ -e "$R" ] && { echo "exists: $R"; exit 1; }
trap '[ $? = 0 ] || rm -rf "${R:?}"' EXIT
mkdir -p "$R/logs" "$R/tmp" "$R/gobin" "$repo"

git -C "$src" archive "$base" | tar -x -C "$repo"
cp "$plan" "$repo/$change/plan.yaml"
cfg=$repo/rpir/config.yaml
[ -f "$cfg" ] || { echo "no rpir/config.yaml in the snapshot"; exit 1; }
grep -q '^roles:' "$cfg" && { echo "rpir/config.yaml already has roles:; set the implementer by hand"; exit 1; }
if grep -q '^implement:' "$cfg"; then
  sed -i '' -E '/^  (openPullRequest|maxVerifyRounds):/d' "$cfg"
  awk -v m="${MAX_VERIFY:-7}" '{print} /^implement:/{print "  openPullRequest: false"; print "  maxVerifyRounds: " m}' "$cfg" > "$cfg.new" && mv "$cfg.new" "$cfg"
else
  printf 'implement:\n  openPullRequest: false\n  maxVerifyRounds: %s\n' "${MAX_VERIFY:-7}" >> "$cfg"
fi
printf 'roles:\n  implementer: { agent: "kentra-rpir:implementer", model: %s }\n' "${IMPL_MODEL:-opus}" >> "$cfg"

git -C "$repo" init -q -b main
git -C "$repo" add -A
git -C "$repo" -c user.name=eval -c user.email=eval@localhost commit -qm "Snapshot for eval run $run"
git init -q --bare "$R/origin.git"
git -C "$repo" remote add origin "$R/origin.git"
git -C "$repo" push -q origin main

{ sed "s#@CHANGE@#$change#g; s#@SANDBOX@#$R#g" "$F/prompts/standing.txt"
  cat "$F/prompts/gate-$gate.txt"; echo
  sed "s/@ROUNDS@/$rounds/g; s#@CHECK@#${CHECK:-sh tests/run.sh}#g" "$F/prompts/review-loop.txt"
  if [ "${CONFORMANCE:-1}" = 1 ]; then sed "s#@CHECK@#${CHECK:-sh tests/run.sh}#g" "$F/prompts/conformance.txt"; fi
} > "$R/prompt.txt"
printf 'src=%s\nbase=%s\nchange=%s\nplan=%s\ngate=%s\nrounds=%s\nimpl=%s\nmaxVerify=%s\nconformance=%s\ncheck=%s\n' \
  "$src" "$base" "$change" "$plan" "$gate" "$rounds" "${IMPL_MODEL:-opus}" "${MAX_VERIFY:-7}" "${CONFORMANCE:-1}" "${CHECK:-sh tests/run.sh}" > "$R/run.conf"
echo "ready: $R (start with: nohup sh $F/run.sh $run &)"
