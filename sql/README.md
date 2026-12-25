## moov-io/base/sql

Package sql wraps `database/sql` and records Prometheus metrics, slow-query logs and OpenTelemetry spans for queries.

### ObserveDB

`ObserveDB(innerDB, logger, id)` returns a `*DB` from this package. `*DB` embeds the `*database/sql.DB` that you pass in. The `id` labels the metrics.

```go
db, err := database.New(ctx, logger, cfg)
if err != nil {
	return err
}

observed, err := sql.ObserveDB(db, logger, "primary")
if err != nil {
	return err
}
```

The wrapper records:

- `sql_queries`: a histogram of query durations in milliseconds, labeled by `operation` and `id`.
- `sql_errors`: a counter of errors, labeled by `id`. `sql.ErrNoRows` is not counted.
- A warning log, `slow query detected`, when a query takes 2 seconds or more. `SetSlowQueryThreshold` changes this limit.
- An OpenTelemetry span named `sql <operation>` for `ExecContext`, `QueryContext`, `QueryRowContext`, the three `*Retryable` methods and `BeginTx` on `*DB`, for the `Context` methods on prepared statements, and for the queries on a `*Tx`. `PrepareContext` on `*DB` does not start a span. `PrepareContext` on `*Tx` does start a span.

Queries that run directly on a `*Tx` start a span and count errors, but they are not recorded one by one in `sql_queries` and do not log `slow query detected`. Calls on a statement that `Tx.PrepareContext` prepared are recorded one by one, like other prepared statements. For a transaction, `sql_queries` and the slow-query check measure the whole transaction, with the operation `tx`. If the whole transaction is slow, the `slow query detected` warning includes the query count and the first seven queries.

`ObserveDB` also starts `MonitorSQLDriver`, which calls `MeasureStats` every 60 seconds.

The wrapper has the usual `Exec`, `Query`, `QueryRow`, `Prepare`, `Begin` and `BeginTx` methods, and `Context` versions of the query methods. `ExecContextRetryable`, `QueryContextRetryable` and `QueryRowContextRetryable` retry with [`ratex.RetryParams`](../ratex/ratelimit.go).

### MeasureStats

`MeasureStats(db, id)` reads `db.Stats()` and sets these gauges:

- `sql_connections`, labeled by `state` (`idle`, `inuse`, `open`) and `id`.
- `sql_connections_counters`, labeled by `counter` (`wait_count`, `wait_ms`, `max_idle_closed`, `max_idle_time_closed`, `max_lifetime_closed`) and `id`.

`MonitorSQLDriver(db, id)` calls `MeasureStats` every 60 seconds until the returned cancel function is called.

For PostgreSQL connections from [`database.New`](../database/database.go), `db.Stats()` does not show the pgx pool. Use [`database.PoolDBStats`](../database/postgres.go) to get the pool statistics.
