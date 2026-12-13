# Subagent hooks in an interactive session: ids, queued and resumed SendMessage

## Conclusion

- **Answer:** In an interactive Claude Code 2.1.346 session, SubagentStart, SubagentStop and the agent's own PostToolUse carry the same `agent_id` as the Agent tool result's `agentId` for a background agent. A SendMessage to a still-running agent returned "queued for delivery ... at its next tool round" and fired no SubagentStart. A SendMessage to a stopped agent returned "Resuming agent" and fired a new SubagentStart and SubagentStop with the same id. So the premise's either/or is right for each case, but incomplete (below).
- **Verdict:** verified
- **Confidence:** medium
- **Rests on:** experiment (Claude Code 2.1.346, macOS, interactive session in tmux, haiku, n=1); no docs or source excerpt addresses these cases
- **Size:** as asked.

Consequences for rpir. (1) A SubagentStop is never a terminal signal: one launch produced three Start/Stop pairs with one id, and the third came from no SendMessage at all, when the agent's own backgrounded shell finished and the agent resumed. `background_tasks` in even the last Stop still lists the agent as `running`. Count rounds as Start events, not as agent completion. (2) A SubagentStop with an id that never had a SubagentStart fired once (`ab1c5470497b6f6bb`, `agent_type` empty, `last_assistant_message` null, no tool events, transcript file absent): an internal side agent. Ignore a Stop without a matching Start. (3) Not tested: a message queued to an agent blocked in a long foreground tool (here its `sleep 40` was moved to the background, so the message landed between short tool rounds), a SendMessage after the agent and all its shells have finished, and repeat runs. The third SendMessage hit an agent that had stopped but whose shell still ran. The advisor (opus) re-read the 15 recorded events, agreed with the id and the two SendMessage results, and said "partly" on the either/or framing and the stray Stop; both are folded in above. One trust prompt for a throwaway directory under the system temp folder was accepted in the tmux session; the tmux server was killed and the directory removed.

## References

- [experiment] `sh run2.sh` (spike folder; private tmux server, `claude --model haiku --plugin-dir <job-2 plugin> --permission-mode acceptEdits`) — Agent PostToolUse: `"status":"async_launched","agentId":"a99a692324490bcdc"`; SubagentStart, the agent's Bash PostToolUse and SubagentStop carry `a99a692324490bcdc`.
- [experiment] same run, SendMessage while running — result "Message queued for delivery to a99a692324490bcdc at its next tool round."; the next events are the agent's PostToolUse (`echo second`) and a SubagentStop, both with that id; no SubagentStart between launch and that Stop.
- [experiment] same run, SendMessage to the stopped agent — `"message":"Resuming agent a99a692","resumedAgentId":"a99a692324490bcdc","revivedAgentId":"a99a692324490bcdc"`; then SubagentStart, PostToolUse (`echo third`), SubagentStop, all with that id. Later, with no message, a third SubagentStart, PostToolUse (Read) and SubagentStop with the same id.
- [experiment] same run, stray event — SubagentStop `agent_id":"ab1c5470497b6f6bb"`, `agent_type":""`, `last_assistant_message":null`, `background_tasks` lists the bg agent `"status":"running"`.
- [experiment] `sh run1.sh` — the trust dialog defaulted to "No, exit" and the session exited; no data. run2.sh moved the work directory outside the repo and selected "Yes".
