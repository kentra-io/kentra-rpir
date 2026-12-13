#!/bin/sh
# usage: run.sh <run>   (start several with nohup ... & ; each writes runs/<run>/logs/done when finished)
run=$1; E=${EVAL_ROOT:-$HOME/kentra-rpir-evals}; R=$E/runs/$run; L=$R/logs
# headless claude otherwise exits while background agents still run
export CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0
export TMPDIR=$R/tmp GH_TOKEN=eval-disabled GIT_SSH_COMMAND=/usr/bin/false GIT_TERMINAL_PROMPT=0 GOBIN=$R/gobin PATH=$R/gobin:$PATH
cd "$R/repo" || { touch "$L/done"; exit 1; }
echo $$ > "$L/pid"
sid=$(uuidgen | tr A-Z a-z); echo "$sid" > "$L/session-id"
date -u +%s > "$L/start"
claude -p "$(cat "$R/prompt.txt")" --model opus --permission-mode auto --session-id "$sid" --output-format stream-json --verbose > "$L/main.jsonl" 2> "$L/main.err"
echo "rc=$?" > "$L/main.rc"
date -u +%s > "$L/end"; touch "$L/done"
