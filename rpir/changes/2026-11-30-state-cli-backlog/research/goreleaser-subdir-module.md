# GoReleaser v2 releases a subdirectory Go module via goreleaser-action workdir, plain v* tag, cask to another repo

## Conclusion

- **Answer:** Yes in the free version: with `workdir: cli` the action runs goreleaser in cli/, builds use `dir`/`main` relative to that directory, the version comes from the tag on HEAD (or the last tag) with the `v` stripped, and `homebrew_casks` pushes to another repo with `repository.token`. The monorepo feature (tag prefixes such as `cli/v1.2.3`) is Pro only and is not needed for a plain `v*` tag.
- **Verdict:** verified
- **Confidence:** medium
- **Rests on:** official docs (goreleaser.com, current) and source code (goreleaser v2.17.1 `internal/pipe/git/git.go`); installed version is 2.17.1 (Homebrew). No experiment, as the task asked.
- **Size:** plain premise, as sized.

Medium because no doc states "module in a subdirectory with a repo-root tag" as one case. It follows from the pieces. The fetched source summary did not show `git.IsRepo`, so that git commands work from a subdirectory is inferred, not read. The release config must live in cli/ (goreleaser reads it from its working directory), `dist/` lands in cli/dist, and the workflow checkout needs `fetch-depth: 0`. milestoned-plan-dag's config (`main: ./cmd/...`, `homebrew_casks` with `repository.token: "{{ .Env.HOMEBREW_TAP_TOKEN }}"`, `skip_upload: auto`) carries over once its paths are relative to cli/. Check milestoned-plan-dag's `files:` entries (LICENSE, README.md), which sit at the repo root and would not resolve from cli/. Fixing this is a plan concern, not a blocker. Advisor not used (normal premise).

## References

- [docs] goreleaser.com, current (v2), version 2.x — https://goreleaser.com/customization/monorepo/ — "This feature is exclusively available with GoReleaser Pro." ; "GoReleaser will then ignore the tags that are not prefixed with `v`" (tag_prefix is the Pro monorepo mechanism)
- [docs] goreleaser.com, current — https://goreleaser.com/customization/builds/go/ — `dir`: "Path to project's (sub)directory containing Go code." "This is the working directory for the Go build command(s)." Default `.`; `main`: "Path to main.go file or main package."
- [docs] goreleaser-action README, v7 — https://github.com/goreleaser/goreleaser-action — `workdir`: "Working directory (below repository root)", default `.`; example `version: '~> v2'`, `args: release --clean`, `workdir: myfolder`; "`fetch-depth: 0` ... is required for the changelog to work correctly."
- [source] goreleaser, v2.17.1 — internal/pipe/git/git.go — getTag order: `GORELEASER_CURRENT_TAG`, then `git tag --points-at HEAD`, then `git describe --tags --abbrev=0 HEAD`; no prefix required.
- [docs] goreleaser.com, current — https://goreleaser.com/customization/templates/ — ".Version ... The `v` prefix is stripped"
- [docs] goreleaser.com, current — https://goreleaser.com/customization/homebrew_casks/ — "Optionally a token can be provided, if it differs from the token provided to GoReleaser."; "To publish a cask from one repository to another using GitHub Actions, you cannot use the default action token." `homebrew_casks` is not marked Pro (some options are).
- [local] `goreleaser --version` — GitVersion 2.17.1, BuiltBy Homebrew
