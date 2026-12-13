---
title: Quick start
description: Make a SQLite database, run dbtpl schema against it, and read the Go package that it writes, with one type for each table and one function for each index.
sidebar:
  order: 2
---

This page makes a small SQLite database, runs dbtpl against it, and reads the code that dbtpl writes. You need dbtpl ([install it](/start/install/)), Go, and the `sqlite3` command.

## Make the database

Save this schema as `schema.sql`. It has two tables, a foreign key, a unique column and an index.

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

Make the database file `app.db` from it:

```sh
sqlite3 app.db < schema.sql
```

## Run dbtpl

dbtpl writes only to a folder that exists, so make the folder first. Then give dbtpl the URL of the database. The scheme `moderncsqlite` opens a SQLite file with the pure Go driver.

<!-- include examples/quickstart/run.sh -->
```sh
mkdir models
dbtpl schema moderncsqlite:app.db -o models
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

dbtpl wrote one file for each table and one file for the package, `dbtpl.dbtpl.go`. The package file holds the interface `DB`, the error types and the logger. Every function that dbtpl writes takes a `DB`, which a `*sql.DB` and a `*sql.Tx` both satisfy.

<!-- include examples/quickstart/models/dbtpl.dbtpl.go#decl:DB -->
```go
// DB is the common interface for database operations that can be used with
// types from schema 'main'.
//
// This works with both [database/sql.DB] and [database/sql.Tx].
type DB interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}
```
<!-- /include -->

## Read the code

The file of a table holds a struct with one field for each column. The tag `json` holds the name of the column.

<!-- include examples/quickstart/models/author.dbtpl.go#decl:Author -->
```go
// Author represents a row from 'authors'.
type Author struct {
	AuthorID int    `json:"author_id"` // author_id
	Name     string `json:"name"`      // name
	// xo fields
	_exists, _deleted bool
}
```
<!-- /include -->

A table with a primary key gets the methods `Insert`, `Update`, `Save`, `Upsert` and `Delete`. The primary key of `authors` is made by the database, so `Insert` reads the new key back:

<!-- include examples/quickstart/models/author.dbtpl.go#decl:Author.Insert -->
```go
// Insert inserts the [Author] to the database.
func (a *Author) Insert(ctx context.Context, db DB) error {
	switch {
	case a._exists: // already exists
		return logerror(&ErrInsertFailed{ErrAlreadyExists})
	case a._deleted: // deleted
		return logerror(&ErrInsertFailed{ErrMarkedForDeletion})
	}
	// insert (primary key generated and returned by database)
	const sqlstr = `INSERT INTO authors (` +
		`name` +
		`) VALUES (` +
		`$1` +
		`)`
	// run
	logf(sqlstr, a.Name)
	res, err := db.ExecContext(ctx, sqlstr, a.Name)
	if err != nil {
		return logerror(err)
	}
	// retrieve id
	id, err := res.LastInsertId()
	if err != nil {
		return logerror(err)
	} // set primary key
	a.AuthorID = int(id)
	// set exists
	a._exists = true
	return nil
}
```
<!-- /include -->

Each index gives a function. A unique index returns one row, and an index that is not unique returns a slice. The index `books_title_idx` covers two columns, so its function takes two arguments:

<!-- include examples/quickstart/models/book.dbtpl.go#decl:BooksByTitleYear -->
```go
// BooksByTitleYear retrieves a row from 'books' as a [Book].
//
// Generated from index 'books_title_idx'.
func BooksByTitleYear(ctx context.Context, db DB, title string, year int) ([]*Book, error) {
	// query
	const sqlstr = `SELECT ` +
		`book_id, author_id, isbn, title, year ` +
		`FROM books ` +
		`WHERE title = $1 AND year = $2`
	// run
	logf(sqlstr, title, year)
	rows, err := db.QueryContext(ctx, sqlstr, title, year)
	if err != nil {
		return nil, logerror(err)
	}
	defer rows.Close()
	// process
	var res []*Book
	for rows.Next() {
		b := Book{
			_exists: true,
		}
		// scan
		if err := rows.Scan(&b.BookID, &b.AuthorID, &b.Isbn, &b.Title, &b.Year); err != nil {
			return nil, logerror(err)
		}
		res = append(res, &b)
	}
	if err := rows.Err(); err != nil {
		return nil, logerror(err)
	}
	return res, nil
}
```
<!-- /include -->

Each foreign key gives a method that reads the row it points to:

<!-- include examples/quickstart/models/book.dbtpl.go#decl:Book.Author -->
```go
// Author returns the [Author] associated with the [Book]'s (AuthorID).
//
// Generated from foreign key 'fk_books_0'.
func (b *Book) Author(ctx context.Context, db DB) (*Author, error) {
	return AuthorByAuthorID(ctx, db, b.AuthorID)
}
```
<!-- /include -->

## Use the package

The generated code imports no database driver. Your program imports one, opens the database and passes it to the functions of the package. This program uses the package that dbtpl wrote above:

<!-- include examples/quickstart/app/main.go#decl:main -->
```go
func main() {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // an in-memory database belongs to one connection
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, string(schema)); err != nil {
		log.Fatal(err)
	}

	// Insert sets the key that the database made.
	a := &models.Author{Name: "Grace Author"}
	if err := a.Insert(ctx, db); err != nil {
		log.Fatal(err)
	}
	b := &models.Book{
		AuthorID: a.AuthorID,
		Isbn:     "978-0-00-000001-1",
		Title:    "Schemas in Practice",
		Year:     2024,
	}
	if err := b.Insert(ctx, db); err != nil {
		log.Fatal(err)
	}

	// The unique index on isbn gives BookByIsbn, and the foreign key gives
	// the method Author.
	book, err := models.BookByIsbn(ctx, db, "978-0-00-000001-1")
	if err != nil {
		log.Fatal(err)
	}
	author, err := book.Author(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("book %d: %s (%d) by %s\n", book.BookID, book.Title, book.Year, author.Name)
}
```
<!-- /include -->

<!-- output examples/quickstart/app -->
```text
book 1: Schemas in Practice (2024) by Grace Author
```
<!-- /output -->

The program is in the folder `app` of the example. A test runs it against SQLite, so the generated code is known to build and to work.

## Next

- Read how [schema mode](/guides/generate-go-from-a-schema/) names the code, and how to change the names.
- Write a function for a SQL query with [query mode](/guides/generate-go-from-a-query/).
