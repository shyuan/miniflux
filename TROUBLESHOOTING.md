# 動態連線池故障排除指南

## 測試結果總結

我們的測試證明：
- ✅ `SetConnMaxIdleTime` 正常工作
- ✅ 當 `DATABASE_MIN_CONNS=0` 時，連線會在查詢完成後立即關閉
- ✅ 連線池能夠降到 0

## 如果您的連線沒有關閉，請按以下步驟排查

### 步驟 1: 確認使用正確的二進制檔

```bash
# 檢查二進制檔的編譯時間
ls -lh miniflux-linux-amd64

# 確認使用的是包含修改的版本
# 應該在 2025-10-23 之後編譯
```

**解決方案：使用新編譯的 `miniflux-linux-amd64-v2`**

### 步驟 2: 驗證環境變數

在啟動 Miniflux 時，添加調試輸出：

```bash
# 確認設定的環境變數
echo "DATABASE_MIN_CONNS=$DATABASE_MIN_CONNS"
echo "DATABASE_CONN_MAX_IDLE_TIME=$DATABASE_CONN_MAX_IDLE_TIME"

# 如果沒有輸出，表示環境變數未設定
export DATABASE_MIN_CONNS=0
export DATABASE_CONN_MAX_IDLE_TIME=15

./miniflux-linux-amd64
```

### 步驟 3: 檢查是否有持續的資料庫活動

在 PostgreSQL 中執行：

```sql
-- 查看當前所有來自 Miniflux 的連線及其狀態
SELECT
    pid,
    backend_start,
    state_change,
    state,
    query,
    now() - state_change as idle_time
FROM pg_stat_activity
WHERE datname = 'miniflux2'
ORDER BY state_change DESC;
```

**關鍵指標：**
- `state = 'idle'` - 連線空閒
- `state = 'active'` - 連線正在執行查詢
- `idle_time` - 連線空閒了多久

如果 `state = 'active'` 或 `idle_time` 很短（幾秒），表示有東西在持續查詢資料庫。

### 步驟 4: 停用可能的干擾源

```bash
# 停用所有可能持續查詢資料庫的服務
export DATABASE_MIN_CONNS=0
export DATABASE_CONN_MAX_IDLE_TIME=2  # 2 分鐘測試

# 停用排程器
export DISABLE_SCHEDULER_SERVICE=1

# 停用 metrics collector
export METRICS_COLLECTOR=0

# 停用 HTTP 服務（只測試資料庫）
export DISABLE_HTTP_SERVICE=1

./miniflux-linux-amd64
```

**預期結果：**
- 2 分鐘後，PostgreSQL 中應該看不到來自 Miniflux 的連線
- 如果還有連線，說明有其他東西在持有連線

### 步驟 5: 使用測試腳本驗證

```bash
# 在 Miniflux 目錄下執行
go run test_with_queries.go
```

這個腳本會：
1. 模擬 Miniflux 的連線池配置
2. 執行幾個查詢
3. 監控連線是否關閉

**如果測試腳本能降到 0，但 Miniflux 不能**，說明 Miniflux 內部有東西在持有連線。

## 常見問題

### Q1: 連線在啟動後立即建立，但從未關閉

**可能原因：**
- `DATABASE_MIN_CONNS` 沒有設為 0
- 使用了舊版二進制檔

**解決方案：**
```bash
export DATABASE_MIN_CONNS=0  # 明確設定
./miniflux-linux-amd64-v2     # 使用新編譯的版本
```

### Q2: 連線在 Web 登入後保持開啟

**這是正常的！**
- Web session 可能持有連線
- HTTP 連線池可能復用資料庫連線

**驗證方法：**
- 登入後不要操作，等待 `DATABASE_CONN_MAX_IDLE_TIME` 時間
- 在 PostgreSQL 中查看連線狀態
- 如果 `state = 'idle'` 且 `idle_time` 超過設定值但連線仍存在，才是問題

### Q3: 每小時都有連線活動

**這是正常的！**
- `POLLING_FREQUENCY=60m` 預設每小時同步 RSS
- 這會重新建立連線
- 連線在同步完成後會關閉（如果沒有其他活動）

**這不是bug，而是按需建立連線的預期行為。**

### Q4: Metrics Collector 每 60 秒查詢一次

**檢查：**
```bash
echo $METRICS_COLLECTOR
```

如果輸出是 `1` 或 `true`：
```bash
export METRICS_COLLECTOR=0
```

## 如何確認動態連線池正在工作

### 方法 1: 監控 PostgreSQL 連線 PID

```sql
-- 記錄初始連線 PID
SELECT pid, backend_start FROM pg_stat_activity WHERE datname = 'miniflux2';
-- 結果: pid=12345, backend_start=2025-10-23 10:00:00

-- 等待 15 分鐘（DATABASE_CONN_MAX_IDLE_TIME）

-- 再次查詢
SELECT pid, backend_start FROM pg_stat_activity WHERE datname = 'miniflux2';
-- 如果沒有結果 = 連線已關閉 ✓
-- 如果有結果但 pid 不同 = 舊連線關閉，新連線建立 ✓
-- 如果 pid 相同 = 連線沒有關閉 ✗
```

### 方法 2: 監控連線生命週期

```sql
-- 持續監控（每 30 秒執行一次）
SELECT
    now() as check_time,
    count(*) as conn_count,
    array_agg(pid) as pids,
    max(now() - backend_start) as oldest_conn_age
FROM pg_stat_activity
WHERE datname = 'miniflux2';
```

**預期行為：**
- 有活動時：`conn_count` > 0
- 空閒 15 分鐘後：`conn_count` = 0
- 下次活動時：`pids` 會是新的值（表示重新建立連線）

### 方法 3: 查看 Miniflux 日誌

添加調試級別日誌：

```bash
export LOG_LEVEL=debug
./miniflux-linux-amd64
```

觀察是否有頻繁的資料庫查詢。

## 最終驗證腳本

將以下腳本保存為 `verify_dynamic_pool.sh`：

```bash
#!/bin/bash

echo "=== Dynamic Connection Pool Verification ==="
echo ""
echo "Step 1: Check environment variables"
echo "DATABASE_MIN_CONNS=$DATABASE_MIN_CONNS (should be 0)"
echo "DATABASE_CONN_MAX_IDLE_TIME=$DATABASE_CONN_MAX_IDLE_TIME (e.g., 15)"
echo ""

echo "Step 2: Check PostgreSQL connections"
docker exec -it your-postgres-container psql -U postgres -d miniflux2 -c "
SELECT
    count(*) as connection_count,
    array_agg(pid) as pids,
    array_agg(state) as states
FROM pg_stat_activity
WHERE datname = 'miniflux2';
"

echo ""
echo "Step 3: Wait for idle timeout..."
echo "Waiting 2 minutes (adjust based on your DATABASE_CONN_MAX_IDLE_TIME)..."
sleep 120

echo ""
echo "Step 4: Check connections again"
docker exec -it your-postgres-container psql -U postgres -d miniflux2 -c "
SELECT
    count(*) as connection_count,
    array_agg(pid) as pids,
    array_agg(state) as states
FROM pg_stat_activity
WHERE datname = 'miniflux2';
"

echo ""
echo "If connection_count is 0, dynamic pool is working! ✓"
echo "If connection_count is still > 0, check troubleshooting steps above. ✗"
```

## 預期的正常行為

✅ **正確的動態連線池行為：**
1. 啟動時：0 個連線
2. 首次查詢：建立 1 個連線
3. 查詢完成：連線進入 idle 狀態
4. 沒有最小連線要求時：連線被立即標記為可關閉
5. 空閒後：連線關閉，降到 0
6. 下次查詢：重新建立連線

✅ **這是feature，不是bug：**
- 連線數會在 0 和幾個之間波動
- 每次背景任務（RSS 同步、清理等）會觸發連線建立
- 任務完成後，連線會逐漸關閉

## 如果以上都無法解決

請收集以下資訊：

1. **Go 版本：** `go version`
2. **PostgreSQL 版本和連線資訊：**
   ```sql
   SELECT version();
   SELECT * FROM pg_stat_activity WHERE datname = 'miniflux2';
   ```
3. **環境變數：**
   ```bash
   env | grep DATABASE
   env | grep -E "METRICS|POLLING|SCHEDULER"
   ```
4. **測試腳本輸出：**
   ```bash
   go run test_with_queries.go > test_output.txt 2>&1
   ```
5. **Miniflux 日誌（DEBUG 級別）**

有了這些資訊，可以進一步診斷問題。
