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
	// Configuration
	dsn := "user=postgres password=postgres dbname=miniflux2 sslmode=disable host=localhost"
	minConns := 0
	maxConns := 5
	connLifetime := 2 * time.Minute      // 2 minutes
	connMaxIdleTime := 1 * time.Minute   // 1 minute

	fmt.Println("=== Testing SetConnMaxLifetime Behavior ===")
	fmt.Printf("Configuration:\n")
	fmt.Printf("  MinConns: %d\n", minConns)
	fmt.Printf("  MaxConns: %d\n", maxConns)
	fmt.Printf("  ConnMaxLifetime: %v\n", connLifetime)
	fmt.Printf("  ConnMaxIdleTime: %v\n", connMaxIdleTime)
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

	fmt.Println("Initial state:")
	printStats(db)

	// Execute a query to open a connection
	fmt.Println("\n--- Executing query to open connection ---")
	var version string
	if err := db.QueryRow("SELECT version()").Scan(&version); err != nil {
		log.Fatalf("Query failed: %v", err)
	}
	fmt.Printf("PostgreSQL version: %s\n", version[:50]+"...")
	printStats(db)

	// Monitor connection pool
	fmt.Printf("\n=== Monitoring for %v ===\n", connLifetime+30*time.Second)
	fmt.Println("Expected behavior:")
	fmt.Printf("  - After %v: MaxIdleClosed should increase (idle timeout)\n", connMaxIdleTime)
	fmt.Printf("  - After %v: MaxLifetimeClosed should increase (lifetime timeout)\n", connLifetime)
	fmt.Println()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	startTime := time.Now()
	timeout := time.After(connLifetime + 30*time.Second)

	for {
		select {
		case t := <-ticker.C:
			elapsed := t.Sub(startTime)
			fmt.Printf("\n[%s] Elapsed: %v\n", t.Format("15:04:05"), elapsed.Round(time.Second))
			printStats(db)

			// Check for expected behavior
			stats := db.Stats()
			if elapsed > connMaxIdleTime && stats.MaxIdleClosed == 0 {
				fmt.Println("  ⚠️  WARNING: No connections closed by idle timeout yet")
			}
			if elapsed > connLifetime && stats.MaxLifetimeClosed == 0 {
				fmt.Println("  ⚠️  WARNING: No connections closed by lifetime timeout yet")
			}
			if stats.OpenConnections == 0 {
				fmt.Println("  ✓ SUCCESS: All connections closed!")
			}

		case <-timeout:
			fmt.Println("\n=== Test Complete ===")
			finalStats := db.Stats()

			fmt.Println("\nFinal Results:")
			if finalStats.MaxLifetimeClosed > 0 {
				fmt.Printf("  ✓ MaxLifetimeClosed: %d (SetConnMaxLifetime is working)\n", finalStats.MaxLifetimeClosed)
			} else {
				fmt.Printf("  ✗ MaxLifetimeClosed: %d (SetConnMaxLifetime NOT working!)\n", finalStats.MaxLifetimeClosed)
			}

			if finalStats.MaxIdleClosed > 0 {
				fmt.Printf("  ✓ MaxIdleClosed: %d (SetConnMaxIdleTime is working)\n", finalStats.MaxIdleClosed)
			} else {
				fmt.Printf("  ✗ MaxIdleClosed: %d (SetConnMaxIdleTime NOT working!)\n", finalStats.MaxIdleClosed)
			}

			if finalStats.OpenConnections == 0 {
				fmt.Printf("  ✓ OpenConnections: %d (All connections closed)\n", finalStats.OpenConnections)
			} else {
				fmt.Printf("  ✗ OpenConnections: %d (Connections still open!)\n", finalStats.OpenConnections)
			}

			return
		}
	}
}

func printStats(db *sql.DB) {
	stats := db.Stats()
	fmt.Printf("  OpenConnections: %d\n", stats.OpenConnections)
	fmt.Printf("  InUse: %d\n", stats.InUse)
	fmt.Printf("  Idle: %d\n", stats.Idle)
	fmt.Printf("  MaxIdleClosed: %d\n", stats.MaxIdleClosed)
	fmt.Printf("  MaxLifetimeClosed: %d\n", stats.MaxLifetimeClosed)
	fmt.Printf("  MaxIdleTimeClosed: %d\n", stats.MaxIdleTimeClosed)
}
