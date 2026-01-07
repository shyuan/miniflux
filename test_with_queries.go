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
	// Configuration - similar to Miniflux defaults but shorter for testing
	dsn := "user=postgres password=postgres dbname=miniflux2 sslmode=disable host=localhost"
	minConns := 0
	maxConns := 20
	connLifetime := 5 * time.Minute
	connMaxIdleTime := 15 * time.Minute

	fmt.Println("=== Testing with Miniflux-like Configuration ===")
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

	// Simulate application startup - run a few queries like Miniflux does
	fmt.Println("\n--- Simulating Miniflux startup queries ---")

	// Ping (like store.Ping())
	if err := db.Ping(); err != nil {
		log.Fatalf("Ping failed: %v", err)
	}
	fmt.Println("After Ping():")
	printStats(db)

	// Schema version check (like database.IsSchemaUpToDate())
	var version int
	db.QueryRow("SELECT 1 as version").Scan(&version)
	fmt.Println("\nAfter schema check:")
	printStats(db)

	// One more query
	var count int
	db.QueryRow("SELECT count(*) FROM pg_database").Scan(&count)
	fmt.Println("\nAfter count query:")
	printStats(db)

	// Now monitor - connections should close after IdleTime
	fmt.Printf("\n=== Monitoring connection pool ===\n")
	fmt.Println("Observation: If MinConns=0, connections should close immediately or very soon")
	fmt.Println("Let's watch for 2 minutes...\n")

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	startTime := time.Now()
	timeout := time.After(2 * time.Minute)

	for {
		select {
		case t := <-ticker.C:
			elapsed := t.Sub(startTime)
			fmt.Printf("[%s] Elapsed: %v\n", t.Format("15:04:05"), elapsed.Round(time.Second))
			printStats(db)

			stats := db.Stats()
			if stats.OpenConnections == 0 {
				fmt.Println("  ✓ Connections dropped to 0!")
			} else {
				fmt.Printf("  ⚠️  Still have %d open connection(s)\n", stats.OpenConnections)
			}
			fmt.Println()

		case <-timeout:
			fmt.Println("=== Test Complete ===\n")
			finalStats := db.Stats()

			fmt.Println("Final Results:")
			fmt.Printf("  OpenConnections: %d\n", finalStats.OpenConnections)
			fmt.Printf("  MaxIdleClosed: %d\n", finalStats.MaxIdleClosed)
			fmt.Printf("  MaxLifetimeClosed: %d\n", finalStats.MaxLifetimeClosed)
			fmt.Printf("  MaxIdleTimeClosed: %d\n", finalStats.MaxIdleTimeClosed)

			if finalStats.OpenConnections == 0 {
				fmt.Println("\n✓ SUCCESS: Dynamic connection pool is working!")
				fmt.Println("  Connections drop to 0 when idle.")
			} else {
				fmt.Printf("\n✗ PROBLEM: %d connection(s) still open after 2 minutes\n", finalStats.OpenConnections)
				fmt.Println("  This suggests something is holding the connection.")
			}

			return
		}
	}
}

func printStats(db *sql.DB) {
	stats := db.Stats()
	fmt.Printf("  OpenConnections: %d, InUse: %d, Idle: %d\n",
		stats.OpenConnections, stats.InUse, stats.Idle)
	fmt.Printf("  MaxIdleClosed: %d, MaxLifetimeClosed: %d, MaxIdleTimeClosed: %d\n",
		stats.MaxIdleClosed, stats.MaxLifetimeClosed, stats.MaxIdleTimeClosed)
}
