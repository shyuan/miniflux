# Dynamic Database Connection Pool

## Overview

Miniflux now supports dynamic database connection pool management that allows PostgreSQL connections to drop to 0 during idle periods and automatically establish connections when needed (web requests, RSS synchronization).

## Configuration Options

### New Environment Variables

- **`DATABASE_CONN_MAX_IDLE_TIME`** (default: `15` minutes)
  - Controls how long idle connections are kept before being closed
  - When set to a non-zero value, idle connections will be closed after this duration
  - Set to `0` to keep idle connections indefinitely (not recommended for dynamic pool)

### Updated Defaults

- **`DATABASE_MIN_CONNS`** (default: `0`, was `1`)
  - Minimum number of idle connections to maintain
  - Setting to `0` allows the connection pool to fully drain during idle periods
  - Can be increased if you want to maintain a minimum number of persistent connections

### Existing Options (Unchanged Defaults)

- **`DATABASE_MAX_CONNS`** (default: `20`)
  - Maximum number of open connections to the database

- **`DATABASE_CONNECTION_LIFETIME`** (default: `5` minutes)
  - Maximum lifetime of a connection before it is closed and reopened

## Usage Examples

### Minimal Idle Connections (Recommended for Low Traffic)

```bash
# Connections will close after 15 minutes of inactivity
export DATABASE_MIN_CONNS=0
export DATABASE_CONN_MAX_IDLE_TIME=15
./miniflux
```

### Aggressive Idle Timeout (For Development/Testing)

```bash
# Connections will close after 1 minute of inactivity
export DATABASE_MIN_CONNS=0
export DATABASE_CONN_MAX_IDLE_TIME=1
./miniflux
```

### Traditional Persistent Connections (Legacy Behavior)

```bash
# Keep at least 1 connection alive at all times (similar to old behavior)
export DATABASE_MIN_CONNS=1
export DATABASE_CONN_MAX_IDLE_TIME=0
./miniflux
```

### High Traffic Configuration

```bash
# Maintain 5 idle connections, close extras after 30 minutes
export DATABASE_MIN_CONNS=5
export DATABASE_MAX_CONNS=50
export DATABASE_CONN_MAX_IDLE_TIME=30
./miniflux
```

## Benefits

1. **Reduced Database Load**: PostgreSQL doesn't need to maintain idle connections
2. **Resource Efficiency**: Lower memory usage on both application and database servers
3. **Automatic Management**: No manual intervention needed
4. **On-Demand Connections**: Connections automatically established when:
   - Web UI receives HTTP requests
   - RSS feeds are fetched and synchronized
   - Background tasks need database access
5. **Backward Compatible**: Existing configurations continue to work

## Testing the Connection Pool

A test script is provided to verify the connection pool behavior:

```bash
# Ensure PostgreSQL is running
docker run --rm --name miniflux2-db -p 5432:5432 \
  -e POSTGRES_DB=miniflux2 \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  postgres

# Run the test
go run test_connection_pool.go
```

The test will:
1. Show initial connection state (should be 0 with default settings)
2. Execute queries to open connections
3. Wait for idle timeout
4. Verify connections dropped back to 0
5. Test reconnection capability

## Monitoring

You can monitor connection pool statistics using the `/metrics` endpoint (if enabled):

```bash
# View database connection metrics
curl http://localhost:8080/metrics | grep database
```

Relevant metrics:
- `db_max_open_connections` - Maximum allowed connections
- `db_open_connections` - Current open connections
- `db_in_use` - Connections currently executing queries
- `db_idle` - Connections idle and available
- `db_max_idle_closed_total` - Connections closed due to SetConnMaxIdleTime

## Technical Details

### Go database/sql Package

This feature uses Go's built-in `database/sql` connection pool management:

- `SetMaxOpenConns(n)` - Sets maximum open connections
- `SetMaxIdleConns(n)` - Sets maximum idle connections to keep
- `SetConnMaxLifetime(d)` - Sets maximum connection lifetime
- `SetConnMaxIdleTime(d)` - **NEW**: Sets maximum idle time before closing

### Connection Lifecycle

1. **On Demand**: Connection opened when query is executed
2. **In Use**: Connection marked as in-use during query execution
3. **Idle**: Connection returned to pool after query completes
4. **Idle Timeout**: If idle longer than `DATABASE_CONN_MAX_IDLE_TIME`, connection is closed
5. **Min Connections**: Pool maintains at least `DATABASE_MIN_CONNS` connections
6. **Max Lifetime**: Connections exceeding `DATABASE_CONNECTION_LIFETIME` are closed

## Troubleshooting

### Connections Not Closing

If connections are not closing during idle periods:

1. Check `DATABASE_MIN_CONNS` is set to `0`
2. Verify `DATABASE_CONN_MAX_IDLE_TIME` is set to a reasonable value (not `0`)
3. Ensure no background tasks are keeping connections active
4. Check metrics to confirm connections are actually idle

### Too Many Reconnections

If you see frequent connection churn:

1. Increase `DATABASE_CONN_MAX_IDLE_TIME` to keep connections longer
2. Increase `DATABASE_MIN_CONNS` to maintain a pool of ready connections
3. Consider your application's query patterns and adjust accordingly

### Database Connection Errors

If you see connection errors:

1. Ensure PostgreSQL `max_connections` is sufficient for `DATABASE_MAX_CONNS`
2. Check PostgreSQL logs for connection-related errors
3. Verify network connectivity is stable
4. Consider increasing `DATABASE_CONNECTION_LIFETIME` if seeing frequent timeout errors

## Migration Notes

### Upgrading from Previous Versions

The changes are **backward compatible**. However, the new defaults mean:

- **Old behavior**: Maintained 1 minimum connection at all times
- **New behavior**: Can drop to 0 connections during idle periods

If you want to preserve the old behavior:

```bash
export DATABASE_MIN_CONNS=1
```

### Performance Considerations

- **First request after idle**: May experience slight latency (~10-50ms) to establish connection
- **Subsequent requests**: Normal performance once connection is established
- **High traffic sites**: Consider increasing `DATABASE_MIN_CONNS` to avoid connection overhead

## References

- [Go database/sql documentation](https://pkg.go.dev/database/sql)
- [PostgreSQL Connection Pooling](https://www.postgresql.org/docs/current/runtime-config-connection.html)
- [Miniflux Configuration Options](https://miniflux.app/docs/configuration.html)
