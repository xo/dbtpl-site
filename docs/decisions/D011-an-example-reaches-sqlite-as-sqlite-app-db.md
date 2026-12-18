# D11. An example reaches SQLite as sqlite:app.db

Status: Decided.

The maintainers decided on 2026-12-18 that every example, and every command
on a page, reaches its database as `sqlite:app.db`. Before, they used
`moderncsqlite:app.db`.

The scheme `sqlite` is the one that a reader knows. The scheme
`moderncsqlite` names one Go driver, and a reader does not need to know it.
dbtpl gives every SQLite URL to the driver `modernc.org/sqlite`, the one
SQLite driver that it links (D016 of `xo/dbtpl`). So `sqlite:app.db`,
`sqlite:///abs/path/app.db`, `file:app.db` and the path of the file all open
the same driver. `file://app.db` does not work, because a URL reads `app.db`
there as the name of a host.

The build tag `moderncsqlite` does not change, because a build tag names a
driver. The table of the databases still gives `moderncsqlite` as the scheme
of the driver, because it comes from dbtpl.
