# Content

Every page of the site is a Markdown file in `src/content/docs/`. The folder
of a page is its group in the sidebar, and its file name is its address:
`src/content/docs/guides/exclude-columns.md` is
`https://dbtpl.xoxo.sh/guides/exclude-columns/`.

## The groups

| Folder                      | Group of the sidebar | What goes there                                   |
| --------------------------- | -------------------- | ------------------------------------------------- |
| `src/content/docs/index.md` | the home page        | what dbtpl is, and a first example                |
| `start/`                    | Get started          | install and the quick start                       |
| `guides/`                   | Guides               | one task for each page, named as a reader asks it |
| `reference/`                | Reference            | lists that a program makes from dbtpl             |
| `project/`                  | Project              | agents and the project                            |

To add a group, add three things in one change: the folder, a group in the
`sidebar` of `astro.config.mjs`, and the group in `groups` of
`src/lib/twins.ts`, which orders `llms.txt`.

## The frontmatter

```md
---
title: Leave out the columns that the database sets
description: Use the exclude flag of dbtpl schema to leave columns out of the generated Go code.
sidebar:
  order: 3
---
```

`title` is required, and it is 60 characters or fewer, because the site name
follows it in the title of the browser. `description` is 50 to 200 characters.
Search engines, link previews and `llms.txt` show it. Each page has its own
title and its own description.

## Name a guide as a reader asks it

A guide answers one question in the words that a developer types in a search
box: "generate Go code from a database schema", "leave out a column". Open
the guide with the answer. Put the command next, then the output, then the
explanation.

## Add an example

An example is a folder `examples/<name>/` that holds:

| File           | What it is                                                                      |
| -------------- | ------------------------------------------------------------------------------- |
| `schema.sql`   | the SQLite schema. The test makes the database `app.db` from it                 |
| `run.sh`       | the commands, as a reader types them. bash runs them with `-e`                  |
| other inputs   | a query, a patch or a folder of templates that `run.sh` reads                   |
| `models/`      | what dbtpl wrote. `go test ./examples -update` writes it                        |
| `expected.txt` | what the commands printed, if anything. The same command writes it              |
| `app/main.go`  | optional. A program that uses the code in `models`, with its own `expected.txt` |

`run.sh` makes the folder `models` first, because dbtpl writes only to a
folder that exists. It reaches the database as `moderncsqlite:app.db`. The
test runs it in a new folder that holds a copy of the inputs. `PATH` holds
`dbtpl`, `go`, `/usr/bin` and `/bin`. The environment holds the C locale and
the variables that Go needs, such as `HOME` and `GOCACHE`, and nothing else.

The Go code in `models` is a package of the site, so `go vet ./examples/...`
builds it. When an input folder holds Go that dbtpl runs, such as a
template, give it a `go.mod` of its own, so that it stays out of the module
of the site.

Then run:

```bash
go test ./examples -update
go run ./cmd/sync
```

## Show code and output

Never type code or output in a page. Mark the place in the page, and
`go run ./cmd/sync` fills it:

```md
<!-- include examples/quickstart/schema.sql -->
<!-- /include -->

<!-- include examples/quickstart/models/book.dbtpl.go#decl:BookByIsbn -->
<!-- /include -->

<!-- output examples/quickstart -->
<!-- /output -->
```

`include` shows a file. `#decl:NAME` shows one declaration of a Go file with
its doc comment: a function, a type, or a method as `TYPE.METHOD`. `output`
shows `expected.txt`. The extension of the file sets the language of the code
block.

`generate` writes a fact of dbtpl from the source tree of `DBTPL_SRC`:

| Marker                                  | What it writes                                  |
| --------------------------------------- | ----------------------------------------------- |
| `<!-- generate databases -->`           | the table of `docs/DATABASES.md` of dbtpl       |
| `<!-- generate tested -->`              | the drivers of the tier `tested`                |
| `<!-- generate help schema -->`         | what `dbtpl schema --help` prints               |
| `<!-- generate section DOC#HEADING -->` | the section `## HEADING` of a document of dbtpl |

## Facts

Check each fact against dbtpl. Run the command before you write what it does.
The README of dbtpl and its `docs/DATABASES.md` are the sources for the tiers.
Quote a count only when a test can check it. Never write that a database
works without its tier.
