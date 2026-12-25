## moov-io/base/database

Package database opens MySQL, PostgreSQL (including AlloyDB) and Spanner connections, and runs schema migrations.

- [`New`](database.go) opens a connection and returns a `*sql.DB`. For MySQL and PostgreSQL, `New` checks the connection before it returns. For Spanner, `New` does not contact the database.
- [`RunMigrations`](migrator.go) and `RunMigrationsContext` apply migrations.
- [`NewAndMigrate`](database.go) runs the migrations and then opens a connection.

If `DatabaseConfig` has no `MySQL`, `Spanner` or `Postgres` value, `New` returns `ErrMissingConfig`. If more than one is set, `New` uses `MySQL` first, then `Spanner`, then `Postgres`.

## Configuration

Services such as [achgateway](https://github.com/moov-io/achgateway/blob/master/configs/config.default.yml) and [watchman](https://github.com/moov-io/watchman/blob/master/configs/config.default.yml) load `database.DatabaseConfig` from YAML. The YAML keys are the Go field names:

```yaml
Database:
  DatabaseName: "achgateway"
  MySQL:
    Address: "tcp(localhost:3306)"
    User: "achgateway"
    Password: "achgateway"
```

```yaml
Database:
  Postgres:
    Address: "127.0.0.1:5432"
    User: "watchman"
    Password: "watchman"
  DatabaseName: "watchman"
```

```yaml
Database:
  DatabaseName: "example"
  Spanner:
    Project: "my-project"
    Instance: "my-instance"
```

Set one of `MySQL`, `Postgres` or `Spanner`. `DatabaseName` is the database name for all three.

### MySQL

`MySQLConfig.Address` is put into the MySQL DSN without changes. Write it in the `go-sql-driver/mysql` form `tcp(host:port)`, for example `tcp(127.0.0.1:3306)`. A `unix(/path/to/socket)` address also works. A bare `host:port` value, such as `127.0.0.1:3306`, is not valid for MySQL.

The DSN always sets `parseTime=true`, `charset=utf8mb4`, `multiStatements=true`, `sql_mode` to `"ALLOW_INVALID_DATES,STRICT_ALL_TABLES"` and a `timeout`. The `timeout` is `30s` unless `MYSQL_TIMEOUT` is set.

`New` sets the maximum number of open MySQL connections to 16, unless `MYSQL_MAX_CONNECTIONS` is set to a positive number. Then it applies `MySQL.Connections`: `MaxOpen`, `MaxIdle`, `MaxIdleTime` and `MaxLifetime` are applied only when they are greater than zero.

Set `UseTLS: true` to use TLS. If `InsecureSkipVerify`, `TLSCAFile` or `VerifyCAFile` is also set, the connection uses a custom TLS configuration. `TLSClientCerts` and the `VerifyCAFile` check are used only when `TLSCAFile` is set.

### PostgreSQL

`PostgresConfig.Address` is `host:port`, for example `127.0.0.1:5432`.

For PostgreSQL connections that do not use AlloyDB, TLS is controlled by `Postgres.TLS`:

- If `Postgres.TLS` is not set, this package does not set `sslmode`. The pgx driver then uses its default, `prefer`.
- If `Postgres.TLS` is set and `TLS.Mode` is empty, the connection uses `sslmode=verify-full`.
- If `TLS.Mode` is set, the connection uses that value as `sslmode`.
- `TLS.CACertFile`, `TLS.ClientCertFile` and `TLS.ClientKeyFile` set `sslrootcert`, `sslcert` and `sslkey`.

For local tests without TLS, set `TLS` with `Mode: "disable"`.

```yaml
Database:
  DatabaseName: "example"
  Postgres:
    Address: "127.0.0.1:5432"
    User: "moov"
    Password: "moov"
    TLS:
      Mode: "disable"
```

PostgreSQL connections use a pgx pool. Pool values that are zero use the defaults from `DefaultPostgresConnectionsConfig`: `MaxOpen` 25, `MaxLifetime` 5 minutes and `MaxIdleTime` 2 minutes. `MinIdle` defaults to 2 when it is not set. An explicit `MinIdle` of 0 turns minimum idle connections off. `Connections.MaxIdle` is ignored for PostgreSQL. `MinIdle` and `ConnectTimeout` apply only to PostgreSQL. See the comments on [`PostgresConfig`](model_config.go) and [`ConnectionsConfig`](model_config.go).

To connect to AlloyDB, set `Postgres.Alloy` with `InstanceURI`, and optionally `UseIAM` and `UsePSC`. For AlloyDB, `Postgres.TLS` is not used. The connection string sets `sslmode=disable`, and the AlloyDB dialer handles TLS.

### Spanner

`SpannerConfig` has `Project` and `Instance`. The connection path is `projects/<project>/instances/<instance>/databases/<DatabaseName>`.

This package does not create Spanner instances or databases. To use the Spanner emulator:

1. Start the emulator. The [docker-compose.yml](../docker-compose.yml) file in this repository starts it on ports 9010 and 9020.
2. Set `SPANNER_EMULATOR_HOST=localhost:9010`. In tests, `testdb.SetSpannerEmulator(nil)` sets this value.
3. Create the instance and the database before you use them. `testdb.NewSpannerDatabase` creates both for tests.

## Migrations

`RunMigrations` uses [golang-migrate](https://github.com/golang-migrate/migrate). Migration file names use the form `{version}_{title}.up{.db}.sql`.

When `RunMigrations` reads the `migrations` directory from the module root, it selects files by database:

- MySQL uses files that end in `.up.sql` or `.down.sql`, and files that end in `.up.mysql.sql` or `.down.mysql.sql`.
- PostgreSQL uses only files that end in `.postgres.sql`.
- Spanner uses only files that end in `.spanner.sql`.

By default, `RunMigrations` reads the files from the `migrations` directory in the root of the Go module. It finds this root with `go env GOMOD`, from the working directory at the time of the first lookup. If the process starts in the module root, this is `./migrations`. If the process starts in a subdirectory of the module, the files still come from the module root, not from `./migrations` in the subdirectory. The `go` command must be available for this lookup.

To read migrations from an embedded file system instead, pass `WithEmbeddedMigrations`. The file system must contain a `migrations` directory. This option does not select files by database, so the `migrations` directory must contain only the files for the target database. The root package embeds example files in `base.MySQLMigrations`, `base.PostgresMigrations` and `base.SpannerMigrations`.

```go
db, err := database.NewAndMigrate(ctx, logger, cfg, database.WithEmbeddedMigrations(base.PostgresMigrations))
```

`WithTimeout` sets the migration lock timeout.

## Test helpers

The [`database/testdb`](testdb) package creates databases for tests:

| Function | Description |
|----------|-------------|
| `NewMySQLDatabase(t, cfg)` | Creates the MySQL database named `cfg.DatabaseName`. Drops it when the test ends. |
| `NewPostgresDatabase(t, cfg)` | Creates the PostgreSQL database named `cfg.DatabaseName`. Drops it when the test ends. |
| `NewPostgresDatabaseFromTemplate(tb, logger, cfg, migrations)` | Creates a PostgreSQL database by copying a template that already has the migrations applied. The template is built one time for each unique set of `.up.postgres.sql` files. Returns a config with a new `DatabaseName` and a function that drops the database. |
| `SetSpannerEmulator(hostOverride)` | Sets `SPANNER_EMULATOR_HOST` to `localhost:9010`, or to `hostOverride` when it is not nil. |
| `NewSpannerDatabase(databaseName, spannerCfg)` | Creates the Spanner instance and database if they do not exist. If `spannerCfg` is nil, it uses a random project name and the instance `test`. |
| `NewSpannerDatabaseFromMigrations(tb, logger, cfg, migrations)` | Creates a Spanner database and applies all `.up.spanner.sql` files in one DDL update. Returns the config and a function that drops the database. If a migration file cannot be parsed, or the batched DDL update fails, it creates an empty database and the caller runs the migrations. |
| `CreateSpannerDatabaseFromMigrations(logger, cfg, migrations)` | The same as `NewSpannerDatabaseFromMigrations`, but returns an error instead of calling `tb.Fatal`. |

The `migrations` argument of the template and Spanner helpers is an `fs.FS` with a `migrations` directory.

To start MySQL, PostgreSQL and the Spanner emulator for the tests in this repository, run `make setup`. See [Testing](../README.md#testing) in the root README.
