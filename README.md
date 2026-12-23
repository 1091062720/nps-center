# NPS Center · 多节点主控与自动化部署后台

独立、轻量、单二进制的 NPS 多节点集中运维与监控控制台（Go 1.24 + Vue 3 + Tailwind CSS + ECharts + SQLite）。

## 核心特性

1. **SSH 一键快速安装 NPS 服务端**
   - 填写服务器 IP + SSH 密码/私钥，自动探测系统与端口冲突、安装 Docker、生成 `conf/nps.conf` 与 `docker-compose.yml`（固定 `network_mode: host` + 日志轮转 `50m×3`）、拉取镜像启动并自动健康校验纳管。
   - 实时步骤进度条 + 深色终端 SSE 日志流，部署完成后高亮输出管理地址、账密与 `auth_key`。
2. **多节点统一监控大盘**
   - 定时并发采集所有 NPS 节点状态、版本、CPU/内存/负载、带宽、活跃连接数与今日/本周/本月流量。
   - 支持按节点 IP 强制解析探测业务入口 HTTPS/HTTP 状态码与 TTFB 延迟。
   - 卡片矩阵（带实时带宽 Sparkline）+ 紧凑表格视图 + 多节点趋势对比图表 + 暗黑/浅色主题切换。
3. **跨节点客户端视图与统一更新中心**
   - 一屏查看所有 NPS 节点下的 NPC 客户端连接数、版本与流量，支持单节点升级、重启、查看实时容器日志以及全网灰度滚动升级。
4. **安全与运维保障**
   - 节点 `auth_key` 与 SSH 凭据采用 AES-256-GCM 加密存储；支持“用后即焚”不保存 SSH 密码。
   - 支持资源与入口 TTFB 阈值告警及 Webhook 通知（钉钉/企微/飞书）。

## 快速启动

```yaml
services:
  nps-center:
    image: ghcr.nju.edu.cn/1091062720/nps-center:latest
    container_name: nps-center
    restart: unless-stopped
    ports:
      - "9080:9080"
    environment:
      - TZ=Asia/Shanghai
      - NPS_CENTER_ADMIN_USER=admin
      - NPS_CENTER_ADMIN_PASS=your-strong-password
    volumes:
      - ./data:/data
```

启动后访问 `http://<server-ip>:9080`。
