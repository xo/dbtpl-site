# Backlog

Work that is known and not done. Each item has a `W` number. An identifier is
never reused and never renumbered. When an item is done, delete it and record
anything decided in `docs/decisions/`.

## W2. Links to the site from the other repositories

A maintainer sets the website field of `xo/dbtpl`, and links to the site from
the README of dbtpl and from dbmeta. See steps 1 and 2 in
[DISCOVERY.md](DISCOVERY.md).

## W3. Search Console and Bing Webmaster Tools

A person with access to the DNS of `xoxo.sh` submits `sitemap-index.xml`. See
steps 4 and 5 in [DISCOVERY.md](DISCOVERY.md).

## W5. Examples against other databases

Every example runs against SQLite. A page for PostgreSQL and one for MySQL,
with the code that dbtpl writes for each, match the searches of people who use
one database. They need a server in CI, which `dbrun` of dbmeta starts.

## W6. A page for each template function

The guides name some template functions of the `go` template, such as `short`.
A reference page that lists each function, made by a program from `go.go` of
dbtpl, does not exist yet.
