# Backlog

Work that is known and not done. Each item has a `W` number. An identifier is
never reused and never renumbered. When an item is done, delete it and record
anything decided in `docs/decisions/`.

## W1. Pin dbtpl to a release

CI builds the `main` branch of `xo/dbtpl`, because the changes that the site
shows are not in a release yet (D4). When dbtpl makes a release, set
`DBTPL_REF` in `.github/workflows/site.yml` to its tag, change the install
page to `@latest`, and record the change in a decision.

## W2. Links to the site from the other repositories

A maintainer sets the website field of `xo/dbtpl`, and links to the site from
the README of dbtpl and from dbmeta. See steps 1 and 2 in
[DISCOVERY.md](DISCOVERY.md).

## W3. Search Console and Bing Webmaster Tools

A person with access to the DNS of `xoxo.sh` submits `sitemap-index.xml`. See
steps 4 and 5 in [DISCOVERY.md](DISCOVERY.md).

## W4. Issues of dbtpl that the examples found

The examples found three behaviors of dbtpl that a maintainer of dbtpl can
fix. The site works around each, and says so where it matters.

- `dbtpl query` without `-T` writes the file `.dbtpl.go`, which a directory
  listing hides.
- `dbtpl query` panics in `camel` for a column of a SQLite query that has no
  name, such as `count(*)` with no `AS`.
- A computed column of a SQLite query, such as `CAST(count(*) AS INTEGER) AS
n`, gets the Go type `string`, because the driver reports no type.

## W5. Examples against other databases

Every example runs against SQLite. A page for PostgreSQL and one for MySQL,
with the code that dbtpl writes for each, match the searches of people who use
one database. They need a server in CI, which `dbrun` of dbmeta starts.

## W6. A page for each template function

The guides name some template functions of the `go` template, such as `short`.
A reference page that lists each function, made by a program from `go.go` of
dbtpl, does not exist yet.
