# D3. An example is a folder that a test runs against SQLite

Status: Decided.

The maintainers decided on 2026-12-12, in D008 of `xo/dbtpl`, that every
example on the site is a folder with a schema, the command that runs dbtpl,
and the output the command gives, and that a test runs each example against
SQLite.

An example is a folder of `examples/` with `schema.sql`, `run.sh` and the
folder `models` that dbtpl wrote. `go test ./examples` makes the database
from the schema, runs the script, and compares the files. The Go code in
`models` is a package of the site, so `go vet` builds it, and a program in
`app/` runs it. `cmd/sync` copies the files into the pages, between comments
that stay in the Markdown. A page is plain Markdown, so the Markdown twin of
a page is the page.

The script is a shell script, and not a list of arguments, so that a reader
can copy it as it is. The test runs it with bash, a fixed `PATH` and almost
no environment, so that the output is the same on every computer.
