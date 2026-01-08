// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package storage // import "miniflux.app/v2/internal/storage"

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Storage handles all operations related to the database.
type Storage struct {
	db *pgxpool.Pool
}

// NewStorage returns a new Storage.
func NewStorage(db *pgxpool.Pool) *Storage {
	return &Storage{db}
}

// DatabaseVersion returns the version of the database which is in use.
func (s *Storage) DatabaseVersion(ctx context.Context) string {
	var dbVersion string
	err := s.db.QueryRow(ctx, `SELECT current_setting('server_version')`).Scan(&dbVersion)
	if err != nil {
		return err.Error()
	}

	return dbVersion
}

// Ping checks if the database connection works.
func (s *Storage) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.db.Ping(ctx)
}

// PoolStats represents database connection pool statistics.
// This provides compatibility with metrics that previously used sql.DBStats.
type PoolStats struct {
	OpenConnections     int32
	InUse               int32
	Idle                int32
	WaitCount           int64
	MaxIdleClosed       int64
	MaxIdleTimeClosed   int64
	MaxLifetimeClosed   int64
}

// DBStats returns database connection pool statistics.
func (s *Storage) DBStats() PoolStats {
	stat := s.db.Stat()
	return PoolStats{
		OpenConnections:     stat.TotalConns(),
		InUse:               stat.AcquiredConns(),
		Idle:                stat.IdleConns(),
		WaitCount:           stat.EmptyAcquireCount(),
		MaxIdleClosed:       0, // Not available in pgxpool
		MaxIdleTimeClosed:   0, // Not available in pgxpool
		MaxLifetimeClosed:   0, // Not available in pgxpool
	}
}

// DBSize returns how much size the database is using in a pretty way.
func (s *Storage) DBSize(ctx context.Context) (string, error) {
	var size string

	err := s.db.QueryRow(ctx, "SELECT pg_size_pretty(pg_database_size(current_database()))").Scan(&size)
	if err != nil {
		return "", err
	}

	return size, nil
}

// Close closes the database connection pool.
func (s *Storage) Close() {
	s.db.Close()
}
