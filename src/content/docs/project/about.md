---
title: About dbtpl
description: What dbtpl is for and what it is not, how it reads a schema through dbmeta, how it is tested, and where to read its decisions. A code generator of the xo project.
sidebar:
  order: 2
---

dbtpl is a command at [github.com/xo/dbtpl](https://github.com/xo/dbtpl), under the MIT license. Its name was `xo` until 2025.

## What it is for

dbtpl writes the code that a program needs to read and write the rows of its tables, from the schema itself. The schema is the source of truth. When the schema changes, you run dbtpl again.

It is not an ORM, and it does not write the SQL of every query for you. It writes plain Go with `database/sql`, and the templates are yours to change.

## How it works

1. dbtpl opens the database with the driver that the scheme of the URL names. [dburl](https://github.com/xo/dburl) maps the scheme to the driver and the dialect.
2. It reads the schema through [dbmeta](https://dbmeta.xoxo.sh), which holds every catalog query. dbtpl holds none.
3. It runs the templates against what it read, and against the profile of the dialect, which says how to write the SQL.
4. It writes the files, and formats the Go code.

## How it is tested

`go test` in the repository of dbtpl generates code against SQLite in memory and needs no server. The booktest example of dbtpl is generated, built and run against a database before the database moves to the tier `tested`. [The databases reference](/reference/databases/) lists the tiers.

## Read more

- The [README](https://github.com/xo/dbtpl#readme) of dbtpl.
- The [decisions](https://github.com/xo/dbtpl/tree/main/docs/decisions), one file for each.
- [dbmeta](https://dbmeta.xoxo.sh), the library that reads the schema, and [usql](https://github.com/xo/usql), a client for the same databases.

## This site

The site is a static site that Astro and Starlight build. Its [repository](https://github.com/xo/dbtpl-site) holds the pages and the examples.
