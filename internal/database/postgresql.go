// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package database // import "miniflux.app/v2/internal/database"

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewConnectionPool configures the database connection pool.
func NewConnectionPool(ctx context.Context, dsn string, minConnections, maxConnections int32, connectionLifetime time.Duration) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	config.MaxConns = maxConnections
	config.MinConns = minConnections
	config.MaxConnLifetime = connectionLifetime

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	return pool, nil
}
