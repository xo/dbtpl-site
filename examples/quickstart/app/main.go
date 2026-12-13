// Command app uses the package that dbtpl wrote for the quick start. It makes
// the database in memory from schema.sql, which it reads from the folder it
// runs in, adds a book and reads it back.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"

	"github.com/xo/dbtpl-site/examples/quickstart/models"
)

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
