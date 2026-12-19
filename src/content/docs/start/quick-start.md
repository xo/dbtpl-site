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

dbtpl writes only to a folder that exists, so make the folder first. Then give dbtpl the URL of the database. The URL `sqlite:app.db` opens the SQLite file `app.db` with the pure Go driver.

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

Each index gives a function. A unique index returns one row. An index that is not unique returns an iterator, an `iter.Seq2` that a `for` loop with `range` reads one row at a time. The index `books_title_idx` covers two columns, so its function takes two arguments:

<!-- include examples/quickstart/models/book.dbtpl.go#decl:BooksByTitleYear -->
```go
// BooksByTitleYear returns an iterator over the rows of 'books' as [Book].
// The iterator holds a connection until the loop ends. To run another query
// for each row, read the rows with [Collect] first.
//
// Generated from index 'books_title_idx'.
func BooksByTitleYear(ctx context.Context, db DB, title string, year int) iter.Seq2[*Book, error] {
	// query
	const sqlstr = `SELECT ` +
		`book_id, author_id, isbn, title, year ` +
		`FROM books ` +
		`WHERE title = $1 AND year = $2`
	// run
	return queryRows(ctx, db, scanBook, sqlstr, title, year)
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
	for _, isbn := range []string{"978-0-00-000001-1", "978-0-00-000002-8"} {
		b := &models.Book{
			AuthorID: a.AuthorID,
			Isbn:     isbn,
			Title:    "Schemas in Practice",
			Year:     2024,
		}
		if err := b.Insert(ctx, db); err != nil {
			log.Fatal(err)
		}
	}

	// The unique index on isbn gives BookByIsbn, which returns one book.
	book, err := models.BookByIsbn(ctx, db, "978-0-00-000001-1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("book %d: %s (%d)\n", book.BookID, book.Title, book.Year)

	if err := printEditions(ctx, db); err != nil {
		log.Fatal(err)
	}
	if err := printAuthors(ctx, db); err != nil {
		log.Fatal(err)
	}
}
```
<!-- /include -->

`printEditions` reads the books of the index `books_title_idx` with a `for` loop. Each pass of the loop gives one row, or an error:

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

The iterator holds its connection until the loop ends. A query inside the loop needs a second connection, and this database has only one. So `printAuthors` reads the rows into a slice with `Collect` first, and then reads the author of each book:

<!-- include examples/quickstart/app/main.go#decl:printAuthors -->
```go
// printAuthors prints the author of each book. The iterator holds its
// connection until the loop ends, and this database has one connection. So
// Collect reads all the rows first, and the loop then runs a query for each
// row.
func printAuthors(ctx context.Context, db models.DB) error {
	books, err := models.Collect(models.BooksByTitleYear(ctx, db, "Schemas in Practice", 2024))
	if err != nil {
		return err
	}
	for _, book := range books {
		// The foreign key gives the method Author.
		author, err := book.Author(ctx, db)
		if err != nil {
			return err
		}
		fmt.Printf("%s by %s\n", book.Isbn, author.Name)
	}
	return nil
}
```
<!-- /include -->

The program prints:

<!-- output examples/quickstart/app -->
```text
book 1: Schemas in Practice (2024)
edition 1: 978-0-00-000001-1
edition 2: 978-0-00-000002-8
978-0-00-000001-1 by Grace Author
978-0-00-000002-8 by Grace Author
```
<!-- /output -->

The program is in the folder `app` of the example. A test runs it against SQLite, so the generated code is known to build and to work.

## Next

- Read how [schema mode](/guides/generate-go-from-a-schema/) names the code, and how to change the names.
- Write a function for a SQL query with [query mode](/guides/generate-go-from-a-query/).
