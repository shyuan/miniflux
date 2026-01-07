// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package database // import "miniflux.app/v2/internal/database"

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPgxConnectionPool creates a new pgx connection pool with the given configuration.
func NewPgxConnectionPool(ctx context.Context, dsn string, minConnections, maxConnections int, connectionLifetime time.Duration) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	config.MaxConns = int32(maxConnections)
	config.MinConns = int32(minConnections)
	config.MaxConnLifetime = connectionLifetime
	config.MaxConnIdleTime = 30 * time.Minute

	return pgxpool.NewWithConfig(ctx, config)
}

// QuoteIdentifier quotes an identifier (column name, table name) for safe use in SQL queries.
// This is a replacement for pq.QuoteIdentifier when using pgx.
func QuoteIdentifier(name string) string {
	return pgx.Identifier{name}.Sanitize()
}
