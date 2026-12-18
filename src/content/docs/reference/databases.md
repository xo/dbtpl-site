---
title: Databases and drivers
description: Every database that dbtpl reaches, with its URL scheme, its dbmeta dialect, its tier, how Insert and Upsert are written, its Go driver and its build tag.
sidebar:
  order: 1
---

dbtpl reaches every database that has a model in [dbmeta](https://dbmeta.xoxo.sh) and a driver that [usql](https://github.com/xo/usql) links. That is 47 drivers. The table below comes from [DATABASES.md](https://github.com/xo/dbtpl/blob/main/docs/DATABASES.md) of dbtpl, which dbtpl writes from its list of drivers. A program copies it to this page, so the two do not drift.

- Scheme is the scheme of the URL, and the build tag of the driver.
- Dialect is the dbmeta dialect of the scheme.
- Tier says how far the generated code was checked. See below.
- Insert and Upsert say how the methods `Insert` and `Upsert` write their SQL. none means that `Insert` does not read a key back, or that the code has no `Upsert` method. See [the dialects reference](/reference/dialects/).
- Build says whether a plain build of dbtpl links the driver.

<!-- generate databases -->
| Database | Scheme | Dialect | Tier | Insert | Upsert | Go driver | Build |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ArangoDB | `arangodb` | `arangodb` | provisional | none | none | `github.com/xo/dbimp/arangodb` | default |
| Amazon Athena | `athena` | `athena` | provisional | none | none | `github.com/xo/dbimp/athena` | default |
| Apache Avatica | `avatica` | `avatica` | provisional | none | `merge` | `github.com/xo/dbimp/avatica` | default |
| Google BigQuery | `bigquery` | `bigquery` | provisional | none | `merge` | `github.com/xo/dbimp/bigquery` | default |
| Apache Cassandra and ScyllaDB | `cassandra` | `cassandra` | provisional | none | none | `github.com/xo/cassandra` | default |
| ClickHouse | `clickhouse` | `clickhouse` | provisional | none | none | `github.com/xo/dbimp/clickhouse` | default |
| CockroachDB | `cockroachdb` | `cockroachdb` | provisional | `returning` | `on-conflict` | `github.com/jackc/pgx/v5/stdlib` | default |
| Azure Cosmos DB | `cosmos` | `cosmos` | provisional | none | none | `github.com/xo/dbimp/cosmos` | default |
| Couchbase | `couchbase` | `couchbase` | provisional | none | none | `github.com/xo/dbimp/couchbase` | default |
| CrateDB | `cratedb` | `cratedb` | provisional | `returning` | `on-conflict` | `github.com/jackc/pgx/v5/stdlib` | default |
| Databend | `databend` | `databend` | provisional | none | none | `github.com/xo/dbimp/databend` | default |
| Databricks | `databricks` | `databricks` | provisional | none | `merge` | `github.com/xo/dbimp/databricks` | default |
| Apache Drill | `drill` | `drill` | provisional | none | none | `github.com/xo/dbimp/drill` | default |
| Apache Druid | `druid` | `druid` | provisional | none | none | `github.com/xo/dbimp/druid` | default |
| DuckDB | `duckdb` | `duckdb` | tested | `returning` | `on-conflict` | `github.com/duckdb/duckdb-go/v2` | default |
| Elasticsearch | `elasticsearch` | `elasticsearch` | provisional | none | none | `github.com/xo/dbimp/elasticsearch` | default |
| Exasol | `exasol` | `exasol` | provisional | none | `merge` | `github.com/xo/dbimp/exasol` | default |
| Firebird | `firebirdsql` | `firebirdsql` | provisional | `returning` | `update-or-insert` | `github.com/nakagami/firebirdsql` | default |
| SAP HANA | `hdb` | `hdb` | provisional | none | `upsert-with-primary-key` | `github.com/SAP/go-hdb/driver` | `-tags hdb` |
| Apache Hive | `hive` | `hive` | provisional | none | none | `github.com/xo/dbimp/hive` | default |
| Apache Impala | `impala` | `impala` | provisional | none | none | `github.com/xo/dbimp/hive` | default |
| InfluxDB 3 | `influxdb` | `influxdb` | provisional | none | none | `github.com/xo/dbimp/influxdb` | default |
| InfluxDB (InfluxQL) | `influxql` | `influxql` | provisional | none | none | `github.com/xo/dbimp/influxdb` | default |
| libSQL | `libsql` | `libsql` | provisional | `last-insert-id` | `on-conflict` | `github.com/xo/dbimp/libsql` | default |
| Alibaba MaxCompute | `maxcompute` | `maxcompute` | provisional | none | none | `github.com/xo/dbimp/maxcompute` | default |
| SingleStore | `memsql` | `memsql` | provisional | `last-insert-id` | `on-duplicate-key` | `github.com/go-sql-driver/mysql` | default |
| SQLite3 | `moderncsqlite` | `sqlite3` | tested | `last-insert-id` | `on-conflict` | `modernc.org/sqlite` | default |
| MySQL and MariaDB | `mysql` | `mysql` | tested | `last-insert-id` | `on-duplicate-key` | `github.com/go-sql-driver/mysql` | default |
| Neo4j | `neo4j` | `neo4j` | provisional | none | none | `github.com/xo/dbimp/neo4j` | default |
| OpenSearch | `opensearch` | `opensearch` | provisional | none | none | `github.com/xo/dbimp/opensearch` | default |
| Oracle Database | `oracle` | `oracle` | tested | `returning-into` | `merge` | `github.com/xo/oracle` | default |
| PostgreSQL | `pgx` | `postgres` | tested | `returning` | `on-conflict` | `github.com/jackc/pgx/v5/stdlib` | default |
| Presto | `presto` | `presto` | provisional | none | none | `github.com/xo/dbimp/trino` | default |
| QuestDB | `questdb` | `questdb` | provisional | none | none | `github.com/jackc/pgx/v5/stdlib` | default |
| Amazon Redshift | `redshift` | `redshift` | provisional | none | `merge` | `github.com/jackc/pgx/v5/stdlib` | default |
| rqlite | `rqlite` | `rqlite` | provisional | `last-insert-id` | `on-conflict` | `github.com/xo/dbimp/rqlite` | default |
| Snowflake | `snowflake` | `snowflake` | provisional | none | `merge` | `github.com/xo/dbimp/snowflake` | default |
| Apache Solr | `solr` | `solr` | provisional | none | none | `github.com/xo/dbimp/solr` | default |
| Google Cloud Spanner | `spanner` | `spanner` | provisional | `then-return` | none | `github.com/xo/dbimp/spanner` | default |
| Microsoft SQL Server | `sqlserver` | `sqlserver` | tested | `scope-identity` | `merge` | `github.com/microsoft/go-mssqldb` | default |
| SurrealDB | `surrealdb` | `surrealdb` | provisional | none | none | `github.com/xo/dbimp/surrealdb` | default |
| Alibaba Tablestore | `tablestore` | `tablestore` | provisional | none | none | `github.com/xo/dbimp/tablestore` | default |
| TiDB | `tidb` | `tidb` | provisional | `last-insert-id` | `on-duplicate-key` | `github.com/go-sql-driver/mysql` | default |
| Trino | `trino` | `trino` | provisional | none | none | `github.com/xo/dbimp/trino` | default |
| Vertica | `vertica` | `vertica` | provisional | none | `merge` | `github.com/vertica/vertica-sql-go` | default |
| Vitess | `vitess` | `vitess` | provisional | `last-insert-id` | `on-duplicate-key` | `github.com/go-sql-driver/mysql` | default |
| YDB | `ydb` | `ydb` | provisional | none | none | `github.com/ydb-platform/ydb-go-sdk/v3` | `-tags ydb` |
<!-- /generate -->

The same table is at [/api/databases.json](/api/databases.json) as JSON.

## The tiers

`tested` means that the booktest example of dbtpl was generated against the database, built and run. These drivers are `tested`:

<!-- generate tested -->
- DuckDB, with the scheme `duckdb`
- SQLite3, with the scheme `moderncsqlite`
- MySQL and MariaDB, with the scheme `mysql`
- Oracle Database, with the scheme `oracle`
- PostgreSQL, with the scheme `pgx`
- Microsoft SQL Server, with the scheme `sqlserver`
<!-- /generate -->

`provisional` means that dbmeta reads the database and dbtpl writes code for it, and nobody ran the generated code against it. Read the code before you use it, and test it against your database.

The examples of this site run against SQLite with the URL `sqlite:app.db`. Every SQLite URL opens the `moderncsqlite` driver, such as `sqlite:app.db`, `sqlite:///abs/path/app.db`, `file:app.db` or the path of the file.

## Build with fewer drivers

<!-- generate section docs/DATABASES.md#Building with fewer drivers -->
Each driver is one file in `internal/drivers`, with a build constraint like
the one `usql` uses:

```go
//go:build (!no_drivers || pgx) && !no_pgx
```

A build links every default driver. `-tags no_duckdb` leaves one out.
`-tags 'no_drivers pgx moderncsqlite'` links only the ones it names. SAP HANA and
YDB are linked only when a build names them, as in `usql`.
<!-- /generate -->
