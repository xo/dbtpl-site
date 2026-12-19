// Command app uses the package that dbtpl wrote for the quick start. It makes
// the database in memory from schema.sql, which it reads from the folder it
// runs in, adds two books and reads them back.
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
