# Miniflux 優化配置 - 減少資料庫連線時間

## 🎯 目標

保持 Feed 同步功能，但最小化資料庫連線時間和頻率。

## 📋 推薦配置

### 基礎配置（適合大多數使用者）

```bash
# === 資料庫連線池配置 ===
export DATABASE_URL="your_neondb_connection_string"
export DATABASE_MIN_CONNS=0              # 允許連線降到 0
export DATABASE_MAX_CONNS=10             # 降低最大連線數（預設 20）
export DATABASE_CONNECTION_LIFETIME=3    # 3 分鐘（預設 5 分鐘）
export DATABASE_CONN_MAX_IDLE_TIME=10    # 10 分鐘（預設 15 分鐘）

# === Feed 同步配置 ===
export POLLING_FREQUENCY=180             # 每 3 小時同步一次（預設 60 分鐘）
export BATCH_SIZE=25                     # 每次同步 25 個 feeds（預設 100）
export POLLING_PARSING_ERROR_LIMIT=5     # 錯誤限制（預設 3）

# === 清理任務配置 ===
export CLEANUP_FREQUENCY=24              # 每天清理一次（預設 24 小時）
export CLEANUP_ARCHIVE_READ_DAYS=60      # 60 天後刪除已讀文章（預設 60）
export CLEANUP_ARCHIVE_UNREAD_DAYS=180   # 180 天後刪除未讀文章（預設 180）
export CLEANUP_REMOVE_SESSIONS_DAYS=30   # 30 天後刪除 sessions（預設 30）

# === 停用非必要服務 ===
export METRICS_COLLECTOR=0               # 停用 metrics 收集（每 60 秒查詢一次）
export DISABLE_SCHEDULER_SERVICE=0       # 保持啟用以同步 feeds

# === Worker 配置 ===
export WORKER_POOL_SIZE=5                # Worker 數量（預設 5）
export POLLING_SCHEDULER=entry_frequency # 使用智能排程（預設）

# === HTTP 配置 ===
export HTTP_CLIENT_TIMEOUT=20            # HTTP 請求超時（秒，預設 20）
export HTTP_SERVER_TIMEOUT=30            # HTTP 伺服器超時（秒，預設 30）

# === 日誌配置 ===
export LOG_LEVEL=info                    # 日誌級別（預設 info）
```

### 極簡配置（最少連線時間）

如果您的 feeds 更新不頻繁，可以用這個配置：

```bash
# === 資料庫連線池配置 ===
export DATABASE_MIN_CONNS=0
export DATABASE_MAX_CONNS=5              # 更少的連線
export DATABASE_CONNECTION_LIFETIME=2    # 2 分鐘
export DATABASE_CONN_MAX_IDLE_TIME=5     # 5 分鐘

# === Feed 同步配置 ===
export POLLING_FREQUENCY=360             # 每 6 小時同步一次
export BATCH_SIZE=10                     # 每次只處理 10 個 feeds
export SCHEDULER_ENTRY_FREQUENCY_MIN_INTERVAL=30  # 最小間隔 30 分鐘
export SCHEDULER_ENTRY_FREQUENCY_MAX_INTERVAL=360 # 最大間隔 6 小時

# === 清理任務配置 ===
export CLEANUP_FREQUENCY=48              # 每 2 天清理一次

# === 停用非必要服務 ===
export METRICS_COLLECTOR=0
```

### 積極同步配置（保持更新但減少連線）

如果您想保持 feeds 較新，但仍要減少資料庫連線：

```bash
# === 資料庫連線池配置 ===
export DATABASE_MIN_CONNS=0
export DATABASE_MAX_CONNS=15
export DATABASE_CONNECTION_LIFETIME=3
export DATABASE_CONN_MAX_IDLE_TIME=10

# === Feed 同步配置 ===
export POLLING_FREQUENCY=120             # 每 2 小時同步一次
export BATCH_SIZE=50                     # 每次 50 個 feeds
export POLLING_SCHEDULER=entry_frequency # 智能排程

# === 使用智能排程 ===
# 根據 feed 更新頻率動態調整檢查間隔
export SCHEDULER_ENTRY_FREQUENCY_FACTOR=1
export SCHEDULER_ENTRY_FREQUENCY_MIN_INTERVAL=15  # 最頻繁 15 分鐘
export SCHEDULER_ENTRY_FREQUENCY_MAX_INTERVAL=120 # 最慢 2 小時

# === 清理任務配置 ===
export CLEANUP_FREQUENCY=24

# === 停用非必要服務 ===
export METRICS_COLLECTOR=0
```

## 📊 配置效果對比

### 預設配置
```
POLLING_FREQUENCY=60 分鐘
METRICS_COLLECTOR=0（通常不啟用）
CLEANUP_FREQUENCY=24 小時

資料庫連線活動：
- 每小時：Feed 同步（約 2-5 分鐘連線時間）
- 每天：清理任務（約 1-2 分鐘連線時間）
- Web 訪問時：依使用量

每天總連線時間：約 50-120 分鐘
每天活動次數：24 次 + Web 訪問
```

### 基礎優化配置（推薦）
```
POLLING_FREQUENCY=180 分鐘
BATCH_SIZE=25
CLEANUP_FREQUENCY=24 小時

資料庫連線活動：
- 每 3 小時：Feed 同步（約 1-3 分鐘連線時間）
- 每天：清理任務（約 1-2 分鐘連線時間）
- Web 訪問時：依使用量

每天總連線時間：約 10-25 分鐘
每天活動次數：8 次 + Web 訪問

節省：約 60-80% 連線時間
```

### 極簡配置
```
POLLING_FREQUENCY=360 分鐘
BATCH_SIZE=10
CLEANUP_FREQUENCY=48 小時

資料庫連線活動：
- 每 6 小時：Feed 同步（約 1-2 分鐘連線時間）
- 每 2 天：清理任務（約 1-2 分鐘連線時間）
- Web 訪問時：依使用量

每天總連線時間：約 4-8 分鐘
每天活動次數：4 次 + Web 訪問

節省：約 90% 連線時間
```

## 🎓 配置說明

### POLLING_FREQUENCY（同步頻率）

**作用：** 控制多久檢查一次所有 feeds

```bash
# 值越大 = 同步越不頻繁 = 資料庫連線越少
60   # 每小時（預設）- 適合新聞類
120  # 每 2 小時 - 平衡選擇
180  # 每 3 小時 - 推薦
240  # 每 4 小時
360  # 每 6 小時 - 適合博客類
720  # 每 12 小時 - 極簡
```

**建議：**
- 新聞類 feeds 較多：120-180 分鐘
- 博客類 feeds 較多：240-360 分鐘
- 混合類型：180 分鐘

### BATCH_SIZE（批次大小）

**作用：** 每次同步處理多少個 feeds

```bash
# 值越小 = 每次處理時間越短 = 單次連線時間越短
100  # 預設 - 快速處理所有 feeds
50   # 中等
25   # 推薦 - 平衡處理速度和連線時間
10   # 極簡 - 最短單次連線時間
```

**建議：**
- Feeds 數量 < 50：BATCH_SIZE=10-25
- Feeds 數量 50-200：BATCH_SIZE=25-50
- Feeds 數量 > 200：BATCH_SIZE=50-100

### POLLING_SCHEDULER（排程策略）

**作用：** 決定如何選擇要同步的 feeds

```bash
# entry_frequency（預設）- 智能排程
# 根據 feed 的更新頻率動態調整檢查間隔
# 更新頻繁的 feed → 檢查更頻繁
# 更新緩慢的 feed → 檢查更不頻繁
export POLLING_SCHEDULER=entry_frequency

# round_robin - 輪流排程
# 所有 feeds 按順序輪流檢查
export POLLING_SCHEDULER=round_robin
```

**建議：** 使用 `entry_frequency`（智能排程）可以自動優化

### DATABASE_CONN_MAX_IDLE_TIME（連線空閒超時）

**作用：** 連線空閒多久後關閉

```bash
# 值越小 = 連線關閉越快
5    # 5 分鐘 - 積極關閉
10   # 10 分鐘 - 推薦
15   # 15 分鐘 - 預設
30   # 30 分鐘 - 較寬鬆
```

**建議：** 10 分鐘是個好的平衡點

### METRICS_COLLECTOR（指標收集）

**作用：** 收集資料庫統計資料供 Prometheus 使用

```bash
export METRICS_COLLECTOR=0  # 停用（推薦）
export METRICS_COLLECTOR=1  # 啟用（每 60 秒查詢一次資料庫）
```

**重要：** 如果不使用 Prometheus 監控，務必設為 0！
這會每分鐘查詢資料庫，阻止連線關閉。

## 🔧 完整啟動腳本範例

### 基礎優化版

```bash
#!/bin/bash

# === Miniflux 優化配置 - 減少資料庫連線 ===

# 資料庫連線
export DATABASE_URL="postgresql://user:pass@host/miniflux?sslmode=require"
export DATABASE_MIN_CONNS=0
export DATABASE_MAX_CONNS=10
export DATABASE_CONNECTION_LIFETIME=3
export DATABASE_CONN_MAX_IDLE_TIME=10

# Feed 同步（每 3 小時）
export POLLING_FREQUENCY=180
export BATCH_SIZE=25
export POLLING_SCHEDULER=entry_frequency

# 清理任務（每天一次）
export CLEANUP_FREQUENCY=24
export CLEANUP_ARCHIVE_READ_DAYS=60
export CLEANUP_ARCHIVE_UNREAD_DAYS=180

# 停用非必要服務
export METRICS_COLLECTOR=0

# Worker 設定
export WORKER_POOL_SIZE=5

# HTTP 超時
export HTTP_CLIENT_TIMEOUT=20
export HTTP_SERVER_TIMEOUT=30

# 日誌
export LOG_LEVEL=info

# 啟動 Miniflux
./miniflux
```

### Docker Compose 範例

```yaml
version: '3.8'

services:
  miniflux:
    image: miniflux/miniflux:latest
    ports:
      - "8080:8080"
    environment:
      # 資料庫連線
      - DATABASE_URL=postgresql://user:pass@host/miniflux?sslmode=require
      - DATABASE_MIN_CONNS=0
      - DATABASE_MAX_CONNS=10
      - DATABASE_CONNECTION_LIFETIME=3
      - DATABASE_CONN_MAX_IDLE_TIME=10

      # Feed 同步優化
      - POLLING_FREQUENCY=180
      - BATCH_SIZE=25
      - POLLING_SCHEDULER=entry_frequency

      # 清理任務
      - CLEANUP_FREQUENCY=24

      # 停用非必要服務
      - METRICS_COLLECTOR=0

      # 基本設定
      - RUN_MIGRATIONS=1
      - CREATE_ADMIN=1
      - ADMIN_USERNAME=admin
      - ADMIN_PASSWORD=changeme
    restart: unless-stopped
```

## 📈 監控與調整

### 監控連線行為

使用我們提供的測試腳本：

```bash
# 監控應用程式端連線池
go run test_with_queries.go

# 測試 NeonDB 連線
go run test_neondb.go
```

### 查看 Feed 同步狀態

```bash
# 查看日誌
docker logs -f miniflux

# 或查看資料庫
psql $DATABASE_URL -c "
SELECT
    COUNT(*) as total_feeds,
    COUNT(*) FILTER (WHERE checked_at > NOW() - INTERVAL '3 hours') as synced_recently
FROM feeds;
"
```

### 調整建議

根據實際使用情況調整：

1. **如果 Feeds 更新太慢**
   - 減少 `POLLING_FREQUENCY`（例如從 180 改為 120）
   - 增加 `BATCH_SIZE`

2. **如果想進一步減少連線**
   - 增加 `POLLING_FREQUENCY`（例如從 180 改為 360）
   - 減少 `BATCH_SIZE`
   - 減少 `DATABASE_CONN_MAX_IDLE_TIME`

3. **如果有特定 Feeds 需要頻繁更新**
   - 使用 `POLLING_SCHEDULER=entry_frequency`
   - 調整 `SCHEDULER_ENTRY_FREQUENCY_MIN_INTERVAL`

## 🎯 特殊場景配置

### 場景 1: 只在工作時間使用

如果您只在特定時間閱讀，可以使用 cron 啟動/停止：

```bash
# crontab -e

# 工作日 8:00 啟動
0 8 * * 1-5 /path/to/start_miniflux.sh

# 工作日 18:00 停止
0 18 * * 1-5 /path/to/stop_miniflux.sh
```

### 場景 2: 使用外部 CRON 觸發同步

完全停用內建排程器，使用外部 cron：

```bash
# Miniflux 配置
export DISABLE_SCHEDULER_SERVICE=1

# Cron 設定（每 3 小時觸發一次）
0 */3 * * * /path/to/miniflux -refresh-feeds

# 或使用 API
0 */3 * * * curl -X POST http://localhost:8080/v1/feeds/refresh \
  -H "X-Auth-Token: your_api_token"
```

### 場景 3: NeonDB Free Tier 優化

NeonDB Free Tier 有使用限制，極簡配置：

```bash
export DATABASE_MIN_CONNS=0
export DATABASE_MAX_CONNS=3              # 最少連線數
export DATABASE_CONNECTION_LIFETIME=2
export DATABASE_CONN_MAX_IDLE_TIME=5
export POLLING_FREQUENCY=480             # 每 8 小時
export BATCH_SIZE=5                      # 小批次
export CLEANUP_FREQUENCY=72              # 每 3 天
export METRICS_COLLECTOR=0
```

## 📝 配置檢查清單

在應用配置後，檢查以下項目：

- [ ] `DATABASE_MIN_CONNS=0` 已設定
- [ ] `METRICS_COLLECTOR=0` 已停用（如果不使用 Prometheus）
- [ ] `POLLING_FREQUENCY` 根據需求調整（建議 180-360）
- [ ] `BATCH_SIZE` 根據 feeds 數量調整
- [ ] `DATABASE_CONN_MAX_IDLE_TIME` 設定合理值（建議 5-10）
- [ ] 測試 feeds 同步正常工作
- [ ] 監控資料庫連線行為（使用 `test_neondb.go`）
- [ ] 檢查日誌確認無錯誤

## 🔗 相關文檔

- [DYNAMIC_CONNECTION_POOL.md](./DYNAMIC_CONNECTION_POOL.md) - 動態連線池詳細說明
- [NEONDB_FINDINGS.md](./NEONDB_FINDINGS.md) - NeonDB 測試結果
- [TROUBLESHOOTING.md](./TROUBLESHOOTING.md) - 故障排除指南
- [Miniflux 官方配置文檔](https://miniflux.app/docs/configuration.html)

## 💡 總結

**推薦的平衡配置：**

```bash
DATABASE_MIN_CONNS=0
DATABASE_CONN_MAX_IDLE_TIME=10
POLLING_FREQUENCY=180
BATCH_SIZE=25
METRICS_COLLECTOR=0
```

這個配置可以：
- ✅ 保持 Feeds 每 3 小時更新
- ✅ 減少約 60-80% 的資料庫連線時間
- ✅ 降低 NeonDB 使用量
- ✅ 維持良好的使用體驗

根據您的實際需求進行微調！
