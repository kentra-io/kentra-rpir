# Roadmap

Ideas worth doing later. Nothing here is scheduled.

## Repository map

A command that reads a repository once and writes down its conventions:
architecture, tests and docs. Planning, implementation and review load the
map, and a refactoring pass over the finished change checks the code against
it.

- Keep it small: only rules that can be checked and that the code does not
  already make obvious, not an overview of the repository.
- Open: what it reads, where it lives, how it stays current, and whether the
  refactoring pass needs its own agent or extends `/simplify`.
- Deferred from `rpir/changes/2026-12-12-correction-rules`.
