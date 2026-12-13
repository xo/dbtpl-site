---
title: Leave out the columns that the database sets
description: Use the exclude flag of dbtpl schema to leave columns such as created_at and modified_at out of the generated Go code, so that the database sets their values.
sidebar:
  order: 3
---

A table often has columns that the database sets by itself, such as `created_at` with a default and `modified_at` with a trigger. When the generated code writes those columns, it writes over the values of the database. Leave them out with `-e`, or `--exclude`.

This table has two such columns:

<!-- include examples/exclude-columns/schema.sql -->
```sql
CREATE TABLE users (
  user_id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  modified_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```
<!-- /include -->

`-e` takes `<table>.<column>`, and a glob matches more than one name. `*.created_at` matches the column in every table:

<!-- include examples/exclude-columns/run.sh -->
```sh
mkdir models
dbtpl schema moderncsqlite:app.db -o models \
  -e '*.created_at' -e '*.modified_at'
```
<!-- /include -->

Quote the glob, so that the shell does not expand it. The struct has no field for the two columns:

<!-- include examples/exclude-columns/models/user.dbtpl.go#decl:User -->
```go
// User represents a row from 'users'.
type User struct {
	UserID int    `json:"user_id"` // user_id
	Name   string `json:"name"`    // name
	// xo fields
	_exists, _deleted bool
}
```
<!-- /include -->

So `Insert` writes only the name, and the database sets the two times:

<!-- include examples/exclude-columns/models/user.dbtpl.go#decl:User.Insert -->
```go
// Insert inserts the [User] to the database.
func (u *User) Insert(ctx context.Context, db DB) error {
	switch {
	case u._exists: // already exists
		return logerror(&ErrInsertFailed{ErrAlreadyExists})
	case u._deleted: // deleted
		return logerror(&ErrInsertFailed{ErrMarkedForDeletion})
	}
	// insert (primary key generated and returned by database)
	const sqlstr = `INSERT INTO users (` +
		`name` +
		`) VALUES (` +
		`$1` +
		`)`
	// run
	logf(sqlstr, u.Name)
	res, err := db.ExecContext(ctx, sqlstr, u.Name)
	if err != nil {
		return logerror(err)
	}
	// retrieve id
	id, err := res.LastInsertId()
	if err != nil {
		return logerror(err)
	} // set primary key
	u.UserID = int(id)
	// set exists
	u._exists = true
	return nil
}
```
<!-- /include -->

`-e` with a name and no column, such as `-e audit_log`, leaves out a whole table. `-i`, or `--include`, does the reverse and keeps only the tables that match.
