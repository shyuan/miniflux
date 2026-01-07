// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package main

import (
	"fmt"
	"log"
	"time"

	"miniflux.app/v2/internal/config"
	"miniflux.app/v2/internal/database"
)

func main() {
	// Load config
	if err := config.Load(); err != nil {
		log.Fatal(err)
	}

	// Print connection pool configuration
	fmt.Println("=== Database Connection Pool Configuration ===")
	fmt.Printf("DATABASE_URL: %s\n", maskPassword(config.Opts.DatabaseURL()))
	fmt.Printf("DATABASE_MIN_CONNS: %d\n", config.Opts.DatabaseMinConns())
	fmt.Printf("DATABASE_MAX_CONNS: %d\n", config.Opts.DatabaseMaxConns())
	fmt.Printf("DATABASE_CONNECTION_LIFETIME: %v\n", config.Opts.DatabaseConnectionLifetime())
	fmt.Printf("DATABASE_CONN_MAX_IDLE_TIME: %v\n", config.Opts.DatabaseConnMaxIdleTime())
	fmt.Println()

	// Create connection pool
	db, err := database.NewConnectionPool(
		config.Opts.DatabaseURL(),
		config.Opts.DatabaseMinConns(),
		config.Opts.DatabaseMaxConns(),
		config.Opts.DatabaseConnectionLifetime(),
		config.Opts.DatabaseConnMaxIdleTime(),
	)
	if err != nil {
		log.Fatalf("Failed to create connection pool: %v", err)
	}
	defer db.Close()

	fmt.Println("=== Initial Connection Pool Stats ===")
	printStats(db)

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Ping failed: %v", err)
	}
	fmt.Println("\n--- After Ping ---")
	printStats(db)

	// Monitor for a while
	fmt.Printf("\n=== Monitoring connection pool for %v ===\n", config.Opts.DatabaseConnectionLifetime()+time.Minute)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	timeout := time.After(config.Opts.DatabaseConnectionLifetime() + time.Minute)

	for {
		select {
		case t := <-ticker.C:
			fmt.Printf("\n[%s]\n", t.Format("15:04:05"))
			printStats(db)
		case <-timeout:
			fmt.Println("\n=== Monitoring Complete ===")
			return
		}
	}
}

func printStats(db interface{ Stats() interface{
	OpenConnections int
	InUse int
	Idle int
	WaitCount int64
	MaxIdleClosed int64
	MaxLifetimeClosed int64
} }) {
	stats := db.Stats()
	fmt.Printf("  OpenConnections: %d\n", stats.OpenConnections)
	fmt.Printf("  InUse: %d\n", stats.InUse)
	fmt.Printf("  Idle: %d\n", stats.Idle)
	fmt.Printf("  WaitCount: %d\n", stats.WaitCount)
	fmt.Printf("  MaxIdleClosed: %d (connections closed due to SetConnMaxIdleTime)\n", stats.MaxIdleClosed)
	fmt.Printf("  MaxLifetimeClosed: %d (connections closed due to SetConnMaxLifetime)\n", stats.MaxLifetimeClosed)
}

func maskPassword(dsn string) string {
	// Simple masking for display
	return "***masked***"
}
