// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	// NeonDB connection string
	dsn := "postgresql://neondb_owner:npg_OlTbm9G7eSaB@ep-small-water-a1pnlltw-pooler.ap-southeast-1.aws.neon.tech/miniflux?sslmode=require"

	// Test with Miniflux configuration
	minConns := 0
	maxConns := 20
	connLifetime := 5 * time.Minute
	connMaxIdleTime := 15 * time.Minute

	fmt.Println("=== Testing Dynamic Connection Pool with NeonDB ===")
	fmt.Printf("Database: NeonDB (Serverless PostgreSQL)\n")
	fmt.Printf("Configuration:\n")
	fmt.Printf("  DATABASE_MIN_CONNS: %d\n", minConns)
	fmt.Printf("  DATABASE_MAX_CONNS: %d\n", maxConns)
	fmt.Printf("  DATABASE_CONNECTION_LIFETIME: %v\n", connLifetime)
	fmt.Printf("  DATABASE_CONN_MAX_IDLE_TIME: %v\n", connMaxIdleTime)
	fmt.Println()

	// Open database
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Configure connection pool
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(minConns)
	db.SetConnMaxLifetime(connLifetime)
	db.SetConnMaxIdleTime(connMaxIdleTime)

	fmt.Println("Initial state (should be 0 connections):")
	printStats(db)

	// Test connection
	fmt.Println("\n--- Testing connection to NeonDB ---")
	var version string
	if err := db.QueryRow("SELECT version()").Scan(&version); err != nil {
		log.Fatalf("Query failed: %v", err)
	}
	fmt.Printf("PostgreSQL version: %s\n", version[:80]+"...")
	printStats(db)

	// Simulate Miniflux startup queries
	fmt.Println("\n--- Simulating Miniflux startup queries ---")

	// Ping
	if err := db.Ping(); err != nil {
		log.Fatalf("Ping failed: %v", err)
	}
	fmt.Println("After Ping():")
	printStats(db)

	// Schema version check
	var schemaVersion int
	db.QueryRow("SELECT 1 as version").Scan(&schemaVersion)
	fmt.Println("\nAfter schema check:")
	printStats(db)

	// Query current connections in NeonDB
	fmt.Println("\n--- Querying NeonDB connection stats ---")
	var connCount int
	err = db.QueryRow(`
		SELECT count(*)
		FROM pg_stat_activity
		WHERE datname = current_database()
		  AND pid != pg_backend_pid()
	`).Scan(&connCount)
	if err != nil {
		fmt.Printf("Warning: Could not query pg_stat_activity: %v\n", err)
	} else {
		fmt.Printf("Active connections in NeonDB: %d\n", connCount)
	}
	printStats(db)

	// Monitor connection pool behavior
	fmt.Printf("\n=== Monitoring for 3 minutes ===\n")
	fmt.Println("Expected behavior with NeonDB:")
	fmt.Println("  - MinConns=0: Connections should close after queries complete")
	fmt.Println("  - NeonDB is serverless, so it may have different behavior")
	fmt.Println("  - Let's observe...\n")

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	startTime := time.Now()
	timeout := time.After(3 * time.Minute)

	for {
		select {
		case t := <-ticker.C:
			elapsed := t.Sub(startTime)
			fmt.Printf("\n[%s] Elapsed: %v\n", t.Format("15:04:05"), elapsed.Round(time.Second))

			// Check connection pool stats
			printStats(db)

			// Query NeonDB for active connections
			var neonConnCount int
			err := db.QueryRow(`
				SELECT count(*)
				FROM pg_stat_activity
				WHERE datname = current_database()
				  AND pid != pg_backend_pid()
			`).Scan(&neonConnCount)

			if err != nil {
				fmt.Printf("  Warning: Could not query NeonDB connections: %v\n", err)
			} else {
				fmt.Printf("  NeonDB active connections: %d\n", neonConnCount)
			}

			stats := db.Stats()
			if stats.OpenConnections == 0 {
				fmt.Println("  ✓ Local connection pool: All connections closed!")
			} else {
				fmt.Printf("  ⚠️  Local connection pool: %d connection(s) still open\n", stats.OpenConnections)
			}

		case <-timeout:
			fmt.Println("\n=== Test Complete ===\n")
			finalStats := db.Stats()

			fmt.Println("Final Results:")
			fmt.Printf("  OpenConnections: %d\n", finalStats.OpenConnections)
			fmt.Printf("  InUse: %d\n", finalStats.InUse)
			fmt.Printf("  Idle: %d\n", finalStats.Idle)
			fmt.Printf("  MaxIdleClosed: %d\n", finalStats.MaxIdleClosed)
			fmt.Printf("  MaxLifetimeClosed: %d\n", finalStats.MaxLifetimeClosed)
			fmt.Printf("  MaxIdleTimeClosed: %d\n", finalStats.MaxIdleTimeClosed)

			fmt.Println("\nAnalysis:")
			if finalStats.OpenConnections == 0 {
				fmt.Println("  ✓ SUCCESS: Dynamic connection pool is working with NeonDB!")
				fmt.Println("    Connections successfully drop to 0 when idle.")
			} else {
				fmt.Printf("  ⚠️  NOTICE: %d connection(s) still open\n", finalStats.OpenConnections)
				fmt.Println("\n  Possible reasons:")
				fmt.Println("    1. NeonDB pooler maintains connections")
				fmt.Println("    2. Network latency affects connection cleanup")
				fmt.Println("    3. NeonDB's serverless architecture may hold connections")
			}

			if finalStats.MaxIdleClosed > 0 {
				fmt.Printf("\n  ✓ MaxIdleClosed: %d - Idle timeout mechanism is working\n", finalStats.MaxIdleClosed)
			}

			if finalStats.MaxLifetimeClosed > 0 {
				fmt.Printf("  ✓ MaxLifetimeClosed: %d - Lifetime timeout mechanism is working\n", finalStats.MaxLifetimeClosed)
			}

			// Final check on NeonDB side
			fmt.Println("\n--- Final NeonDB connection check ---")
			var finalNeonCount int
			err := db.QueryRow(`
				SELECT count(*)
				FROM pg_stat_activity
				WHERE datname = current_database()
				  AND pid != pg_backend_pid()
			`).Scan(&finalNeonCount)

			if err != nil {
				fmt.Printf("Could not query final NeonDB connections: %v\n", err)
			} else {
				fmt.Printf("NeonDB active connections at end: %d\n", finalNeonCount)
			}

			return
		}
	}
}

func printStats(db *sql.DB) {
	stats := db.Stats()
	fmt.Printf("  App Connection Pool - Open: %d, InUse: %d, Idle: %d\n",
		stats.OpenConnections, stats.InUse, stats.Idle)
	fmt.Printf("  Closed - MaxIdle: %d, MaxLifetime: %d, MaxIdleTime: %d\n",
		stats.MaxIdleClosed, stats.MaxLifetimeClosed, stats.MaxIdleTimeClosed)
}
