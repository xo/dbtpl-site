---
title: Install dbtpl
description: Install the dbtpl command with go install or from a release archive, and build it with fewer database drivers or with no C compiler.
sidebar:
  order: 1
---

dbtpl is one binary. Install it in one of these ways.

## With Go

You need Go 1.27.1 or later.

```sh
go install github.com/xo/dbtpl@latest
```

This site follows the `main` branch of dbtpl. If it shows something that the latest release does not have, install from `main`:

```sh
go install github.com/xo/dbtpl@main
```

## From a release

1. Download the archive for your platform from the [releases of dbtpl](https://github.com/xo/dbtpl/releases).
2. Extract `dbtpl`, or `dbtpl.exe` on Windows, from the archive.
3. Move the file to a folder of your `PATH`.

The 32 bit arm archive for Linux has no DuckDB driver, because DuckDB has no library for that platform.

## Choose the drivers

A plain build links the driver of every database in [the databases reference](/reference/databases/), except SAP HANA and YDB. Each driver has a build tag, which is the scheme of its URL.

- `-tags no_duckdb` leaves one driver out.
- `-tags 'no_drivers pgx moderncsqlite'` links only the drivers that it names.
- `-tags hdb` or `-tags ydb` adds SAP HANA or YDB.

The DuckDB driver needs cgo, which needs a C compiler. With no C compiler, leave it out. Every SQLite URL opens the `moderncsqlite` driver, which reads SQLite in pure Go. So `sqlite:app.db`, `file:app.db` and the path of the file all work.

```sh
CGO_ENABLED=0 go install -tags no_duckdb github.com/xo/dbtpl@latest
```

## Keep Go in your PATH

dbtpl runs the `go` command when it fixes the imports of the Go code that it writes. Keep `go` in your `PATH` when you generate Go code. Without it, dbtpl stops with the error `go command required, not found`.

## Next

Go to the [quick start](/start/quick-start/).
