# A change claim as a create-only git ref on GitHub

## Conclusion

- **Answer:** Yes. GitHub accepts pushes to a custom namespace (`refs/rpir/claims/<change>`). A create-only push (`git push --force-with-lease=<ref>: origin <sha>:<ref>`) succeeds when the ref is absent and is refused when it exists. A delete with `--force-with-lease=<ref>:<sha>` succeeds only when the ref still points at `<sha>`. Under a true race, the server decides: of two simultaneous create-only pushes, exactly one wins, and the other gets `[remote rejected] (cannot lock ref '…': reference already exists)`. `git ls-remote origin 'refs/rpir/claims/*'` lists the claims without fetching.
- **Verdict:** verified
- **Confidence:** high
- **Rests on:** experiments against github.com (kentra-io/kentra-rpir, git 2.50.1, 2026-12-12), including new parentless claim commits

## Evidence

Run from a clone, with two commits already on the remote as the claim values (no new objects pushed):

| Step | Result |
|---|---|
| create-only push, ref absent | `[new reference]` |
| `ls-remote 'refs/rpir/claims/*'` | lists the ref |
| create-only push, ref present, other sha | `[rejected] (stale info)` (client-side check against the advertised ref) |
| delete with a wrong lease | `[rejected] (stale info)` |
| delete with the right lease | `[deleted]` |
| 5 rounds of two simultaneous create-only pushes | each round exactly one `[new reference]`; the other `[remote rejected] (cannot lock ref …: reference already exists)` (server-side) |

A second run pushed new objects, as the design does: a parentless commit on the empty tree (`git commit-tree 4b825dc…` with message `<label> <time> <stage>`) was accepted as `[new reference]`; a re-take with a new parentless commit leased on the old sha was accepted as `(forced update)`; `git fetch origin '+refs/rpir/claims/*:refs/rpir/claims/*'` fetched it and `git log -1 --format=%s` printed the label, time and stage; the leased delete succeeded.

Every test ref was deleted afterwards; `ls-remote origin 'refs/rpir/*'` printed nothing.

Untested: other hosts (GitLab, Gitea, a bare SSH remote); a repository whose rules restrict ref creation.
