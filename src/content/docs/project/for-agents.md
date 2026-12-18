---
title: dbtpl for coding agents
description: How a coding agent can read this site and use dbtpl. llms.txt, a Markdown twin of every page, the databases as JSON, and examples that a test runs.
sidebar:
  order: 1
---

This site is made to be read by programs as well as by people.

| Address | What it holds |
| --- | --- |
| [/llms.txt](/llms.txt) | every page, with a link to its Markdown |
| [/llms-full.txt](/llms-full.txt) | every page as Markdown, in one file |
| the address of a page with `.md`, such as [/start/quick-start.md](/start/quick-start.md) | the Markdown of that page |
| [/api/databases.json](/api/databases.json) | every database that dbtpl links, with its scheme, dialect, tier, modes and driver |
| [/sitemap-index.xml](/sitemap-index.xml) | the sitemap for search engines |

Each page links to its Markdown in its head with `<link rel="alternate" type="text/markdown">`.

## The examples are tested

Each example on this site is a folder in [examples](https://github.com/xo/dbtpl-site/tree/main/examples). It holds a schema, the script `run.sh` with the commands, and the files that dbtpl writes. A test builds dbtpl, makes a SQLite database from the schema, runs the script, and compares the output with the files. A Go program that uses the generated code is run too.

## Rules that help

- Make the output folder before you run dbtpl. dbtpl writes only to a folder that exists.
- Keep `go` in `PATH` when you generate Go code.
- Give the database as a URL. The scheme names the driver, such as `pgx`, `mysql`, `sqlserver` or `sqlite`. A SQLite file can be `sqlite:app.db`, `file:app.db` or its path.
- Use `-2` when a second run of dbtpl writes to a folder that already has `dbtpl.dbtpl.go`.
- In query mode, write a parameter as `%%name type%%`, and name every computed column with `AS`.
- Pass `-T` with a type name in query mode.
- The generated code imports no driver. The program that uses it imports one.
- Check the tier of a database in [the databases reference](/reference/databases/) before you trust the code for it.

## The source of dbtpl

The code is at [github.com/xo/dbtpl](https://github.com/xo/dbtpl). Its `AGENTS.md` holds the rules for an agent that changes dbtpl, and `docs/decisions/` holds the reason for every choice.
