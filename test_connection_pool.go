// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package main

import (
	"fmt"
	"log"
	"time"

	"miniflux.app/v2/internal/database"
)

func main() {
	// Configure connection pool with idle timeout
	dsn := "user=postgres password=postgres dbname=miniflux2 sslmode=disable host=localhost"
	minConns := 0
	maxConns := 5
	connLifetime := 5 * time.Minute
	connMaxIdleTime := 30 * time.Second // Short idle time for testing

	db, err := database.NewConnectionPool(dsn, minConns, maxConns, connLifetime, connMaxIdleTime)
	if err != nil {
		log.Fatalf("Failed to create connection pool: %v", err)
	}
	defer db.Close()

	fmt.Println("=== Testing Database Connection Pool ===")
	fmt.Printf("Min Connections: %d\n", minConns)
	fmt.Printf("Max Connections: %d\n", maxConns)
	fmt.Printf("Connection Max Idle Time: %v\n", connMaxIdleTime)
	fmt.Println()

	// Initial state
	stats := db.Stats()
	fmt.Printf("Initial - Open Connections: %d, Idle: %d, InUse: %d\n",
		stats.OpenConnections, stats.Idle, stats.InUse)

	// Make some queries to open connections
	fmt.Println("\n--- Making 3 queries ---")
	for i := 0; i < 3; i++ {
		if err := db.Ping(); err != nil {
			log.Printf("Ping failed: %v", err)
		}
	}

	stats = db.Stats()
	fmt.Printf("After queries - Open Connections: %d, Idle: %d, InUse: %d\n",
		stats.OpenConnections, stats.Idle, stats.InUse)

	// Wait for idle timeout
	fmt.Printf("\n--- Waiting %v for connections to idle out ---\n", connMaxIdleTime+5*time.Second)
	time.Sleep(connMaxIdleTime + 5*time.Second)

	stats = db.Stats()
	fmt.Printf("After idle timeout - Open Connections: %d, Idle: %d, InUse: %d\n",
		stats.OpenConnections, stats.Idle, stats.InUse)

	if stats.OpenConnections == 0 {
		fmt.Println("\n✓ SUCCESS: All connections were closed after idle timeout!")
	} else {
		fmt.Printf("\n✗ WARNING: %d connections still open after idle timeout\n", stats.OpenConnections)
	}

	// Make another query to verify connections can be re-established
	fmt.Println("\n--- Making another query to test reconnection ---")
	if err := db.Ping(); err != nil {
		log.Printf("Ping failed: %v", err)
	}

	stats = db.Stats()
	fmt.Printf("After reconnection - Open Connections: %d, Idle: %d, InUse: %d\n",
		stats.OpenConnections, stats.Idle, stats.InUse)

	fmt.Println("\n=== Test Complete ===")
}
