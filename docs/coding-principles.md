# Coding principles

The implementer builds by these principles and the conformance agent grades
against them; each reaches this file at the path its prompt names. Every
principle is a default: the repository's own conventions and the user's
explicit direction, in the spec or in conversation, win over it. To **ask**
means to raise the question in the hand-back: the implementer reports
NEEDS_CONTEXT, or names the open point under CONCERNS when the rest of the
work can go on.

- **Conventions first.** Follow the repository's existing conventions
  (layout, naming, test style, error handling) over these defaults.
- **One level of abstraction.** A method reads at one level of abstraction,
  at most two: a local relaxation of Composed Method and the stepdown rule,
  which say one.
- **Extract detail.** When a method mixes levels, nests deeply or grows
  long, move the detail into well-named private methods.
- **Tests that can fail.** Test what the change adds: each behaviour with a
  test that fails when the behaviour breaks, at the lowest level that proves
  it. Trivial code and the framework itself go untested.
- **Refactoring keeps behaviour.** The same tests pass before and after.
- **Migrations keep behaviour.** A migration or port keeps behaviour,
  interfaces, names, typing, log levels and dependencies, and its diff stays
  within what the migration needs. Ask about a pre-existing bug or a rename
  you would make.
- **Only the safety the need requires.** Add a guard, extra class or bean,
  startup check, CI check or gate only when the need requires it. Throw at
  the existing point, reuse what exists, and ask before adding a safety net.
- **Clean delivered code.** Delivered code, generated code included, carries
  only the imports, fields and test setup it uses, and imports types in
  place of fully qualified names.
- **Domain names.** Name classes, fields and config keys after their domain
  meaning and owner, in place of generic or framework terms. Apply a naming
  correction to every similar case in the change.
- **Loud failure.** Throw where an error occurs; let it surface in place of
  swallowing it or falling back to a default. Where a requirement forbids
  throwing, log the error with a comment saying why. Ask before keeping a
  silent fallback the code being ported has.
