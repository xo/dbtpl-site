# D5. The facts of dbtpl come from its own documents

Status: Proposed.

The table of databases, the tiers, the sections on dialects and the help of
each command are not written by hand. `cmd/sync` reads `docs/DATABASES.md`
and `docs/DIALECTS.md` of the source tree of `DBTPL_SRC`, and runs
`dbtpl --help`, and writes the result between `<!-- generate -->` comments.
`go generate` in dbtpl writes the table of `DATABASES.md` from its driver
list, so the site copies a table that a program wrote. `cmd/sync` also writes
`public/api/databases.json` from the same table.

The output is committed, so the build needs neither Go nor dbtpl.
`go run ./cmd/sync -check` fails when a page differs from dbtpl. A test checks
that a count of drivers in the prose equals the table.
