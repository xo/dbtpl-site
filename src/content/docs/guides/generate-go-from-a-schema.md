---
title: Generate Go code from a database schema
description: Run dbtpl schema to write a Go type for each table and a function for each index, then set the package name, the initialisms and the tables to include.
sidebar:
  order: 1
---

`dbtpl schema` reads every table, view, enum, procedure, key and index of a schema, and writes Go code for them. It takes the URL of the database and an output folder that exists:

```sh
dbtpl schema <database url> -o <folder>
```

The URL is the URL of [dburl](https://github.com/xo/dburl). Its scheme names the driver, such as `pgx`, `mysql`, `sqlserver` or `moderncsqlite`. Short forms such as `pg` and `my` work too. [The databases reference](/reference/databases/) lists every scheme.

## What dbtpl writes

For the schema of the [quick start](/start/quick-start/), dbtpl writes these files:

<!-- output examples/quickstart -->
```text
author.dbtpl.go
book.dbtpl.go
dbtpl.dbtpl.go
```
<!-- /output -->

| What is in the schema | What dbtpl writes |
| --- | --- |
| a table | a struct with a field for each column, in `<table>.dbtpl.go` |
| a primary key | the methods `Insert`, `Update`, `Save`, `Upsert`, `Delete`, `Exists` and `Deleted` |
| an index | a function `<Type>By<Columns>`. A unique index returns one row, and another index returns a slice |
| a foreign key | a method that reads the row that the key points to |
| an enum | a Go type with a constant for each value |
| a procedure or a function | a Go function that calls it |
| the package | `dbtpl.dbtpl.go`, with the interface `DB`, the errors and the logger |

The SQL of `Insert` and `Upsert` changes with the database. PostgreSQL gets `RETURNING` and `ON CONFLICT`, and SQL Server gets `SCOPE_IDENTITY()` and `MERGE`. A database with no upsert statement gets no `Upsert` method. [The dialects reference](/reference/dialects/) lists each mode.

## Name the package and the initialisms

The package takes the name of the output folder. `--go-pkg` sets another name. dbtpl turns a column name into a Go name, and `--go-initialism` adds a word that it writes in capitals, the way Go writes `ID`:

<!-- include examples/initialism/run.sh -->
```sh
mkdir models
dbtpl schema moderncsqlite:app.db -o models \
  --go-pkg store --go-initialism ISBN
```
<!-- /include -->

<!-- include examples/initialism/models/book.dbtpl.go#decl:BookByISBN -->
```go
// BookByISBN retrieves a row from 'books' as a [Book].
//
// Generated from index 'sqlite_autoindex_books_1'.
func BookByISBN(ctx context.Context, db DB, isbn string) (*Book, error) {
	// query
	const sqlstr = `SELECT ` +
		`book_id, author_id, isbn, title, year ` +
		`FROM books ` +
		`WHERE isbn = $1`
	// run
	logf(sqlstr, isbn)
	b := Book{
		_exists: true,
	}
	if err := db.QueryRowContext(ctx, sqlstr, isbn).Scan(&b.BookID, &b.AuthorID, &b.ISBN, &b.Title, &b.Year); err != nil {
		return nil, logerror(err)
	}
	return &b, nil
}
```
<!-- /include -->

Without `--go-initialism ISBN`, the function is `BookByIsbn`, as in the quick start.

## Choose the tables

- `-s` or `--schema` names the schema to read, when the database has more than one.
- `-i` or `--include` reads only the tables that match a glob, such as `-i 'book*'`.
- `-e` or `--exclude` leaves out a table, or a column as `<table>.<column>`. See [Leave out the columns that the database sets](/guides/exclude-columns/).
- `-j` or `--use-index-names` names an index function after the name of the index in the schema.
- `-k` or `--fk-mode` sets how the method of a foreign key is named: `smart`, `parent`, `field` or `key`.

## Write one file

`-S` or `--single` writes all of the code to one file, such as `-S models.go`.

## Keep it with your code

Put the command in a `go:generate` comment of your package, and keep any custom templates in your repository. Then `go generate` writes the code again after a change to the schema.

[The flags reference](/reference/flags/) lists every flag of `dbtpl schema`.
