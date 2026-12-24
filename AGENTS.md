# Rules for agents working on dbtpl-site

This repository is the site of dbtpl, at `https://dbtpl.xoxo.sh`. It is a
static site built with Astro and Starlight. Its pages are Markdown files in
this repository. Each example on its pages is a folder in `examples/`, and a
test runs each example against SQLite and compares the files that dbtpl
writes with the files in the folder. This file holds the rules that an agent
can break without noticing. The reasons are in the documents listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
   Rebase on `main`, and never make a merge commit.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                    | Document                                             |
| ------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page, or adding an example        | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Making the site easy to find, for people and for agents | [docs/DISCOVERY.md](docs/DISCOVERY.md)               |
| Building and publishing the site                        | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| Planned work, and how to cite it                        | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                          | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills     | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                    | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit what a program writes. The text between a `<!-- include -->`,
   `<!-- output -->` or `<!-- generate -->` comment and its closing comment,
   in a page, comes from `cmd/sync`. So does `public/api/databases.json`. The
   folder `models` and the file `expected.txt` of an example come from
   `go test ./examples -update`. Change the source, then run the program
   again.

2. A page never holds code or output that you typed. A schema, a command, a
   template or a Go program on a page is a file of `examples/`, shown with
   `<!-- include -->`. What dbtpl writes is shown from the folder `models` of
   the example, and what the commands print from `expected.txt` (D3).

3. Every example runs with the dbtpl of the source tree that `DBTPL_SRC`
   names. CI builds the release of `xo/dbtpl` that `DBTPL_REF` names
   (D13). Run a command before you show it. Never show output that dbtpl did
   not write.

4. An example uses SQLite, with the URL `sqlite:app.db`, so that its output
   is the same on every computer. It never uses a live server or a clock
   (D11).

5. A fact about the databases of dbtpl comes from the documents of dbtpl,
   through `<!-- generate -->`. Never copy a row of `docs/DATABASES.md` or a
   section of `docs/DIALECTS.md` of dbtpl by hand (D5).

6. The pages load nothing from another host: no font, no script, no style, no
   image and no analytics. `scripts/check-dist.mjs` checks the built pages
   (D6).

7. A page is a `.md` file. It has a `title` of 60 characters or fewer and a
   `description` of 50 to 200 characters, and the two are different on every
   page. `scripts/check-seo.mjs` checks them (D7).

8. A count of drivers in the prose, such as 49 drivers, must equal the table
   of dbtpl. A test checks it. When dbtpl changes, update the count.

9. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under `docs/`.

10. Backlog identifiers are append only. Never reuse a `W` number.

11. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact (`saveExact` in
    `pnpm-workspace.yaml`), and `pnpm-lock.yaml` is committed.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. Use the words of dbtpl: "schema mode" and "query mode" are the two
commands that generate, a "template" is a folder that dbtpl runs, a "profile"
says how the SQL of a dialect is written, and a "tier" says how far the code
for a database was checked.

Do not claim that a database works without its tier. Do not claim more than
the README of dbtpl claims.

Do not name a maintainer in a page, a document or a comment. Write "the
maintainers" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
DBTPL_SRC=/path/to/dbtpl bash scripts/precommit.sh
```

It runs gofmt, `go vet`, `go test`, a check that the pages are in sync with
the examples and with dbtpl, prettier, `astro check`, the build, and a check
of the built pages, and prints one verdict on its last line.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./cmd/...`, `./internal/...` and `./examples/...`, and never
`./...`.

## Sibling repositories

| Repository         | What it holds                                                 |
| ------------------ | ------------------------------------------------------------- |
| `xo/dbtpl`         | the generator that the site documents. CI builds a release    |
| `xo/dbmeta`        | the library that reads the schema for dbtpl                   |
| `xo/dburl`         | opens a database from a URL and names its driver and dialect  |
| `xo/usql`          | a client for the same databases. dbtpl links the same drivers |
| `xoxo/dbmeta-site` | the site of dbmeta, which this site follows                   |
| `xoxo/infra`       | the hosting. Another session sets it up                       |

Do not change a sibling repository from here. If dbtpl must change for a
page, add an item to `docs/BACKLOG.md` here and tell a maintainer.
