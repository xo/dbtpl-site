# D4. CI builds dbtpl from its main branch

Status: Proposed. Amended by D13.

The site documents changes of dbtpl that are not in a release yet: the move
to dbmeta, the 49 drivers and the scheme `moderncsqlite`. `dbmeta-site` pins
dbmeta in `go.mod`, and that is not possible here for three reasons. No
release holds the changes. A pin of v1.2.0 runs a dbtpl that gives other
output, so the check fails or the pages are wrong. And `go.mod` of dbtpl
pulls nearly ninety modules, with cgo for DuckDB, into the module of the
site.

So the site does not import dbtpl. `internal/dbtpl` builds the binary from
the source tree that `DBTPL_SRC` names, with the tags
`no_drivers moderncsqlite`, which need no C compiler. CI checks out
`xo/dbtpl` at `DBTPL_REF` in `.github/workflows/site.yml`, which is `main`.
A local run uses the checkout of the person who runs it.

Two other ways were rejected. A `replace` directive names a path on one
computer, and CI cannot follow it. A pin cannot name changes that are not in
a commit.

The cost is that the check of the site can fail when dbtpl changes, with no
change here. That is the purpose. The failure says that a page no longer
matches dbtpl. Until the changes of dbtpl are on its `main` branch, CI fails.
When dbtpl makes a release, `DBTPL_REF` names the tag, and W1 of the backlog
tracks that.
