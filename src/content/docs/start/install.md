---
title: Install dbtpl
description: Install the dbtpl command with Homebrew, apt, dnf, go install or a release archive, and build it with fewer database drivers.
sidebar:
  order: 1
---

dbtpl is one binary. Install it in one of these ways.

## With Homebrew

On macOS and Linux, install dbtpl from the [`xo/xo` tap](https://github.com/xo/homebrew-xo):

```sh
brew install xo/xo/dbtpl
```

The formula builds dbtpl from source. It replaces the `xo` formula, so `brew upgrade` replaces an installed `xo` with `dbtpl`.

## With apt

On Debian and Ubuntu, install dbtpl from the apt repository at `apt.xoxo.sh`, for amd64 and arm64:

```sh
sudo install -d -m 0755 /etc/apt/keyrings
sudo curl -fsSLo /etc/apt/keyrings/xo.gpg https://apt.xoxo.sh/dbtpl.gpg
echo 'deb [signed-by=/etc/apt/keyrings/xo.gpg] https://apt.xoxo.sh stable main' \
  | sudo tee /etc/apt/sources.list.d/xo.list
sudo apt update
sudo apt install dbtpl
```

The repository holds the other programs of xo too. If you added it for another program, run only `sudo apt install dbtpl`. A second source for the same repository with another key file stops `apt update` with the error "Conflicting values set for option Signed-By".

## With dnf

On RHEL, Fedora and other systems that use dnf, install dbtpl from the RPM repository at `rpm.xoxo.sh`, for x86_64 and aarch64:

```sh
sudo curl -fsSLo /etc/yum.repos.d/dbtpl.repo https://rpm.xoxo.sh/dbtpl.repo
sudo dnf install dbtpl
```

The apt and RPM repositories sign with the key whose fingerprint is `676217B50889051349CA59A528421EF60123BBBF`.

## With Go

You need Go 1.27.1 or later.

```sh
go install github.com/xo/dbtpl@latest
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
