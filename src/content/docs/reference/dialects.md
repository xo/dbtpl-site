---
title: Dialects, insert modes and upsert modes
description: How the SQL that dbtpl writes changes between databases. A dialect profile sets the family, the insert mode, the upsert mode and the tier of each database.
sidebar:
  order: 2
---

dbmeta says what a database holds. It does not say how to write an INSERT or an upsert for it. dbtpl keeps that in a profile for each dialect, and the templates ask the profile. The text of this page comes from [DIALECTS.md](https://github.com/xo/dbtpl/blob/main/docs/DIALECTS.md) of dbtpl. A program copies it here.

## The families

<!-- generate section docs/DIALECTS.md#The families -->
A family is a group of databases whose SQL and Go types the generator writes
the same way.

- `postgres`: PostgreSQL, CockroachDB, CrateDB, Redshift and QuestDB.
- `mysql`: MySQL, MariaDB, TiDB, Vitess and SingleStore.
- `sqlite3`: SQLite3, libSQL and rqlite.
- `sqlserver`: Microsoft SQL Server.
- `oracle`: Oracle Database.
- `generic`: every other database. The generator writes standard SQL and maps
  a type by its standard name, in `loader.GenericGoType`.

A product that speaks the protocol of another keeps its own profile, because
its SQL differs. Redshift speaks the PostgreSQL protocol and has no
`ON CONFLICT`, so its upsert is a `MERGE`.
<!-- /generate -->

## The insert modes

<!-- generate section docs/DIALECTS.md#The insert modes -->
| Mode | Statement |
| --- | --- |
| `returning` | `INSERT ... RETURNING key`, and the row is scanned. |
| `then-return` | `INSERT ... THEN RETURN key`, the GoogleSQL form of Spanner. |
| `last-insert-id` | `INSERT`, then `sql.Result.LastInsertId`. |
| `scope-identity` | `INSERT`, then `SELECT SCOPE_IDENTITY()`. |
| `returning-into` | `INSERT ... RETURNING key INTO :n`, with an output parameter. |
| none | `INSERT`, and no key is read back. |

With none, `Insert` still writes the row. When the database makes the key,
`Insert` reads the key again by a unique index of the table. When the table
has no such index, the key field of the struct stays zero (D022).
<!-- /generate -->

## The upsert modes

<!-- generate section docs/DIALECTS.md#The upsert modes -->
| Mode | Statement |
| --- | --- |
| `on-conflict` | `INSERT ... ON CONFLICT (key) DO UPDATE SET ...` |
| `on-duplicate-key` | `INSERT ... ON DUPLICATE KEY UPDATE ...` |
| `merge` | `MERGE INTO t USING (...) AS s ON ... WHEN MATCHED ... WHEN NOT MATCHED ...` |
| `update-or-insert` | `UPDATE OR INSERT INTO t (...) VALUES (...) MATCHING (key)`, on Firebird |
| `upsert-with-primary-key` | `UPSERT t (...) VALUES (...) WITH PRIMARY KEY`, on SAP HANA |
| none | No `Upsert` method is generated. |

A product that cannot upsert has no `Upsert` method, so that a program that
calls one does not build. A method that fails at run time was the other
choice, and it hides the gap until the program runs.
<!-- /generate -->

## The tiers

<!-- generate section docs/DIALECTS.md#The tiers -->
- `tested`: the booktest example in `_examples` was generated against the
  database, built and run. The first five were run again after the move to
  dbmeta (D010). DuckDB joined them when booktest moved to the fixture of
  dbmeta (D021). MariaDB uses the profile of MySQL.
- `provisional`: dbmeta reads the database and the profile says how to write
  its SQL, and nobody ran the booktest example against it.

A profile moves to `tested` when the booktest example runs against the
database and the result is recorded in a decision.
<!-- /generate -->

[The databases reference](/reference/databases/) gives the mode and the tier of each database.

## In a custom template

A template does not test the name of a database to choose its SQL. It calls `family`, `insert` and `upsert`, which read the profile. `driver` still matches the name of the dialect, so an old custom template that tests `driver "postgres"` works as before.
