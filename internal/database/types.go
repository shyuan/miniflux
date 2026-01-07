// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package database // import "miniflux.app/v2/internal/database"

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB is an interface that abstracts database operations.
// This interface is compatible with both *pgxpool.Pool and *pgx.Conn.
type DB interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Tx is an alias for pgx.Tx for convenience.
type Tx = pgx.Tx

// Row is an alias for pgx.Row for convenience.
type Row = pgx.Row

// Rows is an alias for pgx.Rows for convenience.
type Rows = pgx.Rows

// Pool is an alias for pgxpool.Pool for convenience.
type Pool = pgxpool.Pool

// CommandTag is an alias for pgconn.CommandTag for convenience.
type CommandTag = pgconn.CommandTag
