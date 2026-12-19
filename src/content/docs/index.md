---
title: Go code from a database schema or a SQL query
description: dbtpl reads a database schema or a SQL query and writes Go types and queries, JSON, YAML, Graphviz and Mermaid diagrams and CREATE scripts from templates that you can change.
tableOfContents: false
prev: false
next:
  link: /start/quick-start/
  label: Quick start
hero:
  tagline: Point dbtpl at a database. It reads the tables, the keys and the indexes, and writes Go code that you can read. The templates are yours to change.
  image:
    file: ../../assets/logo.svg
  actions:
    - text: Quick start
      link: /start/quick-start/
      icon: right-arrow
      variant: primary
    - text: Install
      link: /start/install/
      variant: secondary
    - text: dbtpl on GitHub
      link: https://github.com/xo/dbtpl
      icon: external
      variant: minimal
---

<ul class="facts">
  <li><strong>47</strong><span>database drivers</span></li>
  <li><strong>6</strong><span>built in templates</span></li>
  <li><strong>2</strong><span>modes: schema and query</span></li>
  <li><strong>0</strong><span>ORM</span></li>
</ul>

dbtpl is a command line code generator. It reads the schema of a database through [dbmeta](https://dbmeta.xoxo.sh), or the columns of a SQL query, and runs Go templates against what it read. The built in templates write Go code, JSON, YAML, a Graphviz or Mermaid diagram and a CREATE script.

The Go code is plain Go that uses `database/sql`. It is not an ORM. You get a type for each table, methods to insert, update, upsert and delete a row, and a function for each index. You import the database driver yourself.

## A first look

This is a schema in SQLite:

<!-- include examples/quickstart/schema.sql -->
```sql
CREATE TABLE authors (
  author_id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL
);

CREATE TABLE books (
  book_id INTEGER PRIMARY KEY AUTOINCREMENT,
  author_id INTEGER NOT NULL REFERENCES authors (author_id),
  isbn TEXT NOT NULL UNIQUE,
  title TEXT NOT NULL,
  year INTEGER NOT NULL
);

CREATE INDEX books_title_idx ON books (title, year);
```
<!-- /include -->

One command reads it and writes a Go package:

<!-- include examples/quickstart/run.sh -->
```sh
mkdir models
dbtpl schema sqlite:app.db -o models
ls models
```
<!-- /include -->

<!-- output examples/quickstart -->
```text
author.dbtpl.go
book.dbtpl.go
dbtpl.dbtpl.go
```
<!-- /output -->

`book.dbtpl.go` holds the type of the table `books`:

<!-- include examples/quickstart/models/book.dbtpl.go#decl:Book -->
```go
// Book represents a row from 'books'.
type Book struct {
	BookID   int    `json:"book_id"`   // book_id
	AuthorID int    `json:"author_id"` // author_id
	Isbn     string `json:"isbn"`      // isbn
	Title    string `json:"title"`     // title
	Year     int    `json:"year"`      // year
	// xo fields
	_exists, _deleted bool
}
```
<!-- /include -->

It also holds a function for each index. The unique index on `isbn` gives a function that returns one book:

<!-- include examples/quickstart/models/book.dbtpl.go#decl:BookByIsbn -->
```go
// BookByIsbn retrieves a row from 'books' as a [Book].
//
// Generated from index 'sqlite_autoindex_books_1'.
func BookByIsbn(ctx context.Context, db DB, isbn string) (*Book, error) {
	// query
	const sqlstr = `SELECT ` +
		`book_id, author_id, isbn, title, year ` +
		`FROM books ` +
		`WHERE isbn = $1`
	// run
	return queryRow(ctx, db, scanBook, sqlstr, isbn)
}
```
<!-- /include -->

The index on `title` and `year` is not unique, so its function returns an iterator. A program reads the rows with a `for` loop:

<!-- include examples/quickstart/app/main.go#decl:printEditions -->
```go
// printEditions prints each book with a title and a year. The index on title
// and year is not unique, so BooksByTitleYear returns an iterator, and the
// loop reads one row at a time.
func printEditions(ctx context.Context, db models.DB) error {
	for book, err := range models.BooksByTitleYear(ctx, db, "Schemas in Practice", 2024) {
		if err != nil {
			return err
		}
		fmt.Printf("edition %d: %s\n", book.BookID, book.Isbn)
	}
	return nil
}
```
<!-- /include -->

Every example on this site is a folder in the [repository of the site](https://github.com/xo/dbtpl-site/tree/main/examples). A test runs each one against SQLite and compares the files that dbtpl writes with the files on the page. So the output on a page is real.

## Find what you need

- [Install dbtpl](/start/install/), then follow the [quick start](/start/quick-start/).
- [Generate Go code from a database schema](/guides/generate-go-from-a-schema/).
- [Generate Go code from a SQL query](/guides/generate-go-from-a-query/).
- [Leave out the columns that the database sets](/guides/exclude-columns/).
- [Write JSON, YAML, a diagram or a CREATE script](/guides/other-templates/).
- [Change the built in templates](/guides/custom-templates/), or [write a template of your own](/guides/write-a-template/).
- [The 47 drivers and their tiers](/reference/databases/), [how the SQL differs between databases](/reference/dialects/) and [every flag](/reference/flags/).

## For coding agents

[/llms.txt](/llms.txt) lists every page as Markdown. [/llms-full.txt](/llms-full.txt) holds the whole site in one file. Add `.md` to the address of a page for its Markdown. [/api/databases.json](/api/databases.json) lists every database that dbtpl links. Read [For coding agents](/project/for-agents/).
