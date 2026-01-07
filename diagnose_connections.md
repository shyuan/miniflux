# 診斷資料庫連線問題

## 問題描述
連線在一小時內持續保持 1 個，沒有降到 0。

## 可能的原因

### 1. Metrics Collector (預設關閉，但需確認)
- **頻率**: 每 60 秒
- **檢查方法**:
```bash
# 查看是否啟用
echo $METRICS_COLLECTOR
# 如果是 1 或 true，則已啟用
```
- **解決方案**:
```bash
export METRICS_COLLECTOR=0
```

### 2. Feed Scheduler (預設開啟)
- **頻率**: 每 60 分鐘 (POLLING_FREQUENCY)
- **檢查方法**: 預設啟用
- **解決方案** (測試用):
```bash
export DISABLE_SCHEDULER_SERVICE=1
```

### 3. Systemd Watchdog (如果在 systemd 下運行)
- **位置**: `internal/cli/daemon.go:64`
- **行為**: 定期執行 `store.Ping()`
- **檢查方法**:
```bash
echo $NOTIFY_SOCKET  # 如果有值，表示在 systemd 下
echo $WATCHDOG_USEC  # Watchdog 間隔
```

### 4. HTTP Server Keep-Alive 或其他持久化連線

## 診斷步驟

### 步驟 1: 最小化配置測試

創建測試配置：
```bash
export DATABASE_URL="your_connection_string"
export DATABASE_MIN_CONNS=0
export DATABASE_CONN_MAX_IDLE_TIME=2  # 2 分鐘，方便測試

# 停用可能的干擾源
export DISABLE_SCHEDULER_SERVICE=1
export METRICS_COLLECTOR=0
export DISABLE_HTTP_SERVICE=1  # 暫時停用 HTTP 服務

./miniflux-linux-amd64
```

在 PostgreSQL 中監控：
```sql
-- 每 30 秒執行一次
SELECT
    now() as check_time,
    count(*) as connection_count,
    array_agg(pid) as pids,
    array_agg(backend_start) as start_times,
    array_agg(state) as states
FROM pg_stat_activity
WHERE datname = 'miniflux2'
  AND pid != pg_backend_pid();
```

**預期結果**: 2 分鐘後連線應該降到 0

### 步驟 2: 查看詳細連線資訊

```sql
-- 查看連線的詳細狀態
SELECT
    pid,
    usename,
    application_name,
    client_addr,
    backend_start,
    state_change,
    state,
    query,
    wait_event_type,
    wait_event
FROM pg_stat_activity
WHERE datname = 'miniflux2'
ORDER BY backend_start;
```

**關鍵欄位**:
- `state`:
  - `idle` = 連線空閒但未關閉
  - `active` = 正在執行查詢
- `query`: 最後執行的查詢
- `state_change`: 最後狀態變更時間

### 步驟 3: 啟用 Go 的連線池統計

修改測試腳本 `test_connection_pool.go`，加入更詳細的統計：

```go
func monitorConnectionPool(db *sql.DB, duration time.Duration) {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()

    timeout := time.After(duration)

    for {
        select {
        case <-ticker.C:
            stats := db.Stats()
            fmt.Printf("[%s] Open: %d, InUse: %d, Idle: %d, WaitCount: %d, MaxIdleClosed: %d\n",
                time.Now().Format("15:04:05"),
                stats.OpenConnections,
                stats.InUse,
                stats.Idle,
                stats.WaitCount,
                stats.MaxIdleClosed,
            )
        case <-timeout:
            return
        }
    }
}
```

### 步驟 4: 檢查是否是 PostgreSQL 端的配置問題

PostgreSQL 也有連線超時設定：

```sql
-- 查看 PostgreSQL 的連線超時設定
SHOW idle_in_transaction_session_timeout;
SHOW tcp_keepalives_idle;
SHOW tcp_keepalives_interval;
```

## 可能的根本原因

### A. Go 的 SetConnMaxIdleTime 實際行為

Go 的文檔說明：
> SetConnMaxIdleTime sets the maximum amount of time a connection may be idle.
> Expired connections may be closed lazily before reuse.

**關鍵字: "lazily"** - 連線不會主動關閉，而是在下次使用前才檢查並關閉！

這意味著：
1. 連線空閒 15 分鐘
2. **不會自動關閉**
3. 只有在下次要使用連線時，才會檢查是否超時並關閉
4. 如果沒有新的資料庫請求，舊連線就會一直保持

### B. 解決方案

**方案 1: 結合 SetConnMaxLifetime (已設定)**

```go
db.SetConnMaxLifetime(5 * time.Minute)  // 已設定
db.SetConnMaxIdleTime(15 * time.Minute) // 已設定
```

連線的總生命週期是 5 分鐘，所以理論上應該在 5 分鐘後關閉。

**方案 2: 創建定期清理 goroutine**

在應用程式中添加一個定期執行的 cleanup：

```go
go func() {
    ticker := time.NewTicker(1 * time.Minute)
    defer ticker.Stop()

    for range ticker {
        db.SetMaxIdleConns(0)  // 強制關閉所有 idle 連線
        time.Sleep(100 * time.Millisecond)
        db.SetMaxIdleConns(originalMinConns)  // 恢復設定
    }
}()
```

但這是 hack 方法，不推薦。

**方案 3: 使用 DATABASE_CONNECTION_LIFETIME**

由於已經設定 `DATABASE_CONNECTION_LIFETIME=5m`，連線應該在 5 分鐘後關閉。

## 測試方案

請嘗試以下配置：

```bash
export DATABASE_MIN_CONNS=0
export DATABASE_MAX_CONNS=5
export DATABASE_CONNECTION_LIFETIME=2  # 2 分鐘
export DATABASE_CONN_MAX_IDLE_TIME=1   # 1 分鐘

# 停用所有背景任務
export DISABLE_SCHEDULER_SERVICE=1
export METRICS_COLLECTOR=0

./miniflux-linux-amd64
```

理論上：
- 連線建立後，2 分鐘後應該因為 CONNECTION_LIFETIME 而關閉
- 即使沒有新請求，連線也應該在 2 分鐘後失效

如果還是沒有關閉，可能是：
1. 有隱藏的 goroutine 在使用連線
2. PostgreSQL 端的問題
3. Go 的 database/sql 實現問題
