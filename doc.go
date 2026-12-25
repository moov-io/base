// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

// Package base implements core libraries used in multiple Moov projects.
//
// The root package provides random IDs ([ID]), error helpers ([ErrorList], [Has]
// and [Match]) and Federal Reserve banking-day calculations ([Time]). It also
// embeds the default configuration file ([ConfigDefaults]) and example migration
// files ([MySQLMigrations], [PostgresMigrations] and [SpannerMigrations]).
//
// Subpackages provide more libraries, for example configuration, logging,
// database connections and migrations, an admin HTTP server and OpenTelemetry
// setup. Refer to each project's documentation for more details.
package base
