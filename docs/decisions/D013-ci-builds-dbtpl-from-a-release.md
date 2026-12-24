# D13. CI builds dbtpl from a release

Status: Decided. Amends D4.

The maintainers decided on 2026-12-25 that CI builds the examples with a
release of dbtpl, and not with its `main` branch. `DBTPL_REF` in
`.github/workflows/site.yml` names the tag, which is v1.4.1. D4 used `main`
because no release held the changes that the site shows. v1.4.1 holds them.

So the pages show what a reader gets from `go install` with `@latest`, from
Homebrew, from apt and from dnf. The install page no longer tells a reader to
install from `main`.

A change on the `main` branch of dbtpl no longer fails the check of this site.
The cost is one step for each release: a person changes the tag, and writes
the outputs again. [CONTRIBUTING.md](../../CONTRIBUTING.md) has the steps.

The rest of D4 stands. The site does not import dbtpl, and `internal/dbtpl`
builds the binary from the source tree that `DBTPL_SRC` names.
