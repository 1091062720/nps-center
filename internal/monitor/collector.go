package monitor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"nps-center/internal/model"
	"nps-center/internal/npsclient"
	"nps-center/internal/store"
)

type Collector struct {
	st     *store.Store
	client *npsclient.Client

	mu           sync.RWMutex
	clientsCache map[int64][]model.RemoteClient
	lastOnline   map[int64]bool
	lastAlertAt  map[string]time.Time
	triggerCh    chan struct{}
}

func New(st *store.Store, client *npsclient.Client) *Collector {
	return &Collector{
		st:           st,
		client:       client,
		clientsCache: make(map[int64][]model.RemoteClient),
		lastOnline:   make(map[int64]bool),
		lastAlertAt:  make(map[string]time.Time),
		triggerCh:    make(chan struct{}, 1),
	}
}

func (c *Collector) Start(ctx context.Context) {
	// Seed lastOnline from persisted DB state
	if nodes, err := c.st.ListNodes(); err == nil {
		c.mu.Lock()
		for _, n := range nodes {
			c.lastOnline[n.ID] = n.Online
		}
		c.mu.Unlock()
	}

	go func() {
		c.PollAll(ctx)
		pruneTicker := time.NewTicker(6 * time.Hour)
		defer pruneTicker.Stop()

		for {
			interval := time.Duration(c.st.GetSettings().PollIntervalSec) * time.Second
			if interval < 5*time.Second {
				interval = 15 * time.Second
			}
			timer := time.NewTimer(interval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-c.triggerCh:
				timer.Stop()
				c.PollAll(ctx)
			case <-timer.C:
				c.PollAll(ctx)
			case <-pruneTicker.C:
				days := c.st.GetSettings().RetentionDays
				if days < 7 {
					days = 40
				}
				_ = c.st.PruneOldSamples(time.Now().AddDate(0, 0, -days).Unix())
			}
		}
	}()
}

func (c *Collector) TriggerNow() {
	select {
	case c.triggerCh <- struct{}{}:
	default:
	}
}

func (c *Collector) PollAll(ctx context.Context) {
	nodes, err := c.st.ListNodes()
	if err != nil || len(nodes) == 0 {
		return
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, n := range nodes {
		wg.Add(1)
		sem <- struct{}{}
		go func(node *model.Node) {
			defer wg.Done()
			defer func() { <-sem }()
			c.PollNode(ctx, node)
		}(n)
	}
	wg.Wait()
}

func (c *Collector) PollNodeByID(ctx context.Context, nodeID int64) (*model.Node, error) {
	n, err := c.st.GetNode(nodeID)
	if err != nil {
		return nil, err
	}
	c.PollNode(ctx, n)
	return c.st.GetNode(nodeID)
}

func (c *Collector) PollNode(ctx context.Context, n *model.Node) {
	pctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	now := time.Now().Unix()
	cfg := c.st.GetSettings()

	// 1. CheckUpdate (validates connectivity + gets version & latency)
	cu, lat, err := c.client.CheckUpdate(pctx, n, false)
	if err != nil {
		n.Online = false
		n.LastError = err.Error()
		n.APILatencyMs = lat
		c.handleTransition(n, false, err.Error(), cfg)
	} else {
		n.Online = true
		n.LastError = ""
		n.APILatencyMs = lat
		n.LastSeenAt = now
		if cu.CurrentVersion != "" {
			n.Version = cu.CurrentVersion
		}
		if cu.LatestVersion != "" {
			n.LatestVersion = cu.LatestVersion
			n.HasUpdate = cu.HasUpdate
		}
		c.handleTransition(n, true, "", cfg)

		// 2. Metrics (today summary + current live values)
		if m, merr := c.client.GetMetrics(pctx, n, "today"); merr == nil && m.Status == 1 {
			n.CPU = m.Current.CPU
			n.Mem = m.Current.Mem
			n.Swap = m.Current.Swap
			n.Load1 = m.Current.Load1
			n.Load5 = m.Current.Load5
			n.Load15 = m.Current.Load15
			n.TCP = int64(math.Round(m.Current.TCP))
			n.UDP = int64(math.Round(m.Current.UDP))
			n.IOSend = m.Current.IOSend
			n.IORecv = m.Current.IORecv
			n.TodayTrafficIn = m.Summary.TrafficIn
			n.TodayTrafficOut = m.Summary.TrafficOut
		}

		// 3. Clients list
		if clients, cerr := c.client.ListClients(pctx, n); cerr == nil {
			var onlineCnt int
			var activeConns int64
			var flowIn, flowOut int64
			for i := range clients {
				cl := &clients[i]
				if cl.IsConnect {
					onlineCnt++
				}
				activeConns += int64(cl.NowConn)
				flowIn += cl.InletFlow
				flowOut += cl.ExportFlow
				if n.LatestVersion != "" && cl.Version != "" {
					lv := strings.TrimPrefix(strings.TrimPrefix(n.LatestVersion, "custom-v"), "v")
					cv := strings.TrimPrefix(strings.TrimPrefix(cl.Version, "custom-v"), "v")
					cl.Outdated = lv != "" && cv != "" && lv != cv
				}
			}
			n.ClientsTotal = len(clients)
			n.ClientsOnline = onlineCnt
			n.ActiveConns = activeConns
			n.TotalFlowIn = flowIn
			n.TotalFlowOut = flowOut

			c.mu.Lock()
			c.clientsCache[n.ID] = clients
			c.mu.Unlock()
		}
	}

	// 4. Entry HTTP/HTTPS probe if configured
	if strings.TrimSpace(n.ProbeURL) != "" {
		code, ttfb, perr := c.client.ProbeEntry(pctx, n)
		n.ProbeStatus = code
		n.ProbeTTFBMs = ttfb
		if perr != nil {
			n.ProbeError = perr.Error()
			c.maybeAlert(n, "probe_err", "error",
				fmt.Sprintf("入口探测失败: %s", n.Name),
				fmt.Sprintf("%s -> %s 错误: %v", n.ProbeURL, n.Host, perr), cfg)
		} else {
			n.ProbeError = ""
			if code >= 500 || code == 0 {
				c.maybeAlert(n, "probe_5xx", "error",
					fmt.Sprintf("入口返回异常 HTTP %d: %s", code, n.Name),
					fmt.Sprintf("%s (%s) HTTP=%d TTFB=%dms", n.ProbeURL, n.Host, code, ttfb), cfg)
			} else if cfg.TTFBAlertMs > 0 && ttfb > cfg.TTFBAlertMs {
				c.maybeAlert(n, "probe_slow", "warning",
					fmt.Sprintf("入口延迟过高 (%dms): %s", ttfb, n.Name),
					fmt.Sprintf("%s (%s) HTTP=%d TTFB=%dms 超过阈值 %dms", n.ProbeURL, n.Host, code, ttfb, cfg.TTFBAlertMs), cfg)
			}
		}
	}

	// 5. Resource threshold alerts
	if n.Online {
		if cfg.CPUAlertThreshold > 0 && n.CPU >= cfg.CPUAlertThreshold {
			c.maybeAlert(n, "cpu_high", "warning",
				fmt.Sprintf("CPU 使用率过高 (%.1f%%): %s", n.CPU, n.Name),
				fmt.Sprintf("节点 %s (%s) CPU %.1f%% >= %.0f%%", n.Name, n.Host, n.CPU, cfg.CPUAlertThreshold), cfg)
		}
		if cfg.MemAlertThreshold > 0 && n.Mem >= cfg.MemAlertThreshold {
			c.maybeAlert(n, "mem_high", "warning",
				fmt.Sprintf("内存使用率过高 (%.1f%%): %s", n.Mem, n.Name),
				fmt.Sprintf("节点 %s (%s) 内存 %.1f%% >= %.0f%%", n.Name, n.Host, n.Mem, cfg.MemAlertThreshold), cfg)
		}
	}

	_ = c.st.UpdateNodeSnapshot(n)
	_ = c.st.InsertSample(model.NodeSample{
		NodeID:        n.ID,
		TS:            now,
		Online:        n.Online,
		CPU:           n.CPU,
		Mem:           n.Mem,
		Load1:         n.Load1,
		TCP:           n.TCP,
		ActiveConns:   n.ActiveConns,
		IOSend:        n.IOSend,
		IORecv:        n.IORecv,
		ClientsOnline: n.ClientsOnline,
		FlowIn:        n.TotalFlowIn,
		FlowOut:       n.TotalFlowOut,
		ProbeStatus:   n.ProbeStatus,
		ProbeTTFBMs:   n.ProbeTTFBMs,
	})
}

func (c *Collector) handleTransition(n *model.Node, online bool, errMsg string, cfg model.Settings) {
	c.mu.Lock()
	prev, exists := c.lastOnline[n.ID]
	c.lastOnline[n.ID] = online
	c.mu.Unlock()

	if !exists {
		return
	}
	if prev && !online {
		ev := model.Event{
			NodeID:   n.ID,
			NodeName: n.Name,
			Level:    "error",
			Category: "alert",
			Title:    fmt.Sprintf("节点离线: %s", n.Name),
			Detail:   fmt.Sprintf("%s:%d 无法连接 (%s)", n.Host, n.WebPort, errMsg),
		}
		_ = c.st.AddEvent(ev)
		c.sendWebhook(cfg, ev)
	} else if !prev && online {
		ev := model.Event{
			NodeID:   n.ID,
			NodeName: n.Name,
			Level:    "success",
			Category: "alert",
			Title:    fmt.Sprintf("节点恢复在线: %s", n.Name),
			Detail:   fmt.Sprintf("%s:%d 已恢复连通，版本 %s", n.Host, n.WebPort, n.Version),
		}
		_ = c.st.AddEvent(ev)
		c.sendWebhook(cfg, ev)
	}
}

func (c *Collector) maybeAlert(n *model.Node, kind, level, title, detail string, cfg model.Settings) {
	key := fmt.Sprintf("%d:%s", n.ID, kind)
	c.mu.Lock()
	last := c.lastAlertAt[key]
	if time.Since(last) < 10*time.Minute {
		c.mu.Unlock()
		return
	}
	c.lastAlertAt[key] = time.Now()
	c.mu.Unlock()

	ev := model.Event{
		NodeID:   n.ID,
		NodeName: n.Name,
		Level:    level,
		Category: "alert",
		Title:    title,
		Detail:   detail,
	}
	_ = c.st.AddEvent(ev)
	c.sendWebhook(cfg, ev)
}

func (c *Collector) sendWebhook(cfg model.Settings, ev model.Event) {
	if !cfg.WebhookEnabled || strings.TrimSpace(cfg.WebhookURL) == "" {
		return
	}
	go func() {
		payload := map[string]any{
			"msgtype": "markdown",
			"markdown": map[string]string{
				"title": ev.Title,
				"text":  fmt.Sprintf("### [%s] %s\n- 节点：%s\n- 详情：%s\n- 时间：%s", strings.ToUpper(ev.Level), ev.Title, ev.NodeName, ev.Detail, time.Now().Format("2006-01-02 15:04:05")),
			},
			"text": fmt.Sprintf("[%s] %s - %s", strings.ToUpper(ev.Level), ev.Title, ev.Detail),
		}
		b, _ := json.Marshal(payload)
		req, err := http.NewRequest(http.MethodPost, cfg.WebhookURL, bytes.NewReader(b))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		hc := &http.Client{Timeout: 8 * time.Second}
		resp, err := hc.Do(req)
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
}

func (c *Collector) GetCachedClients(nodeID int64) []model.RemoteClient {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if nodeID > 0 {
		list := c.clientsCache[nodeID]
		return append([]model.RemoteClient(nil), list...)
	}
	all := make([]model.RemoteClient, 0)
	for _, list := range c.clientsCache {
		all = append(all, list...)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].NodeID != all[j].NodeID {
			return all[i].NodeID < all[j].NodeID
		}
		return all[i].ClientID < all[j].ClientID
	})
	return all
}

// CompareSeries represents one node's downsampled metric line for multi-node charts.
type CompareSeries struct {
	NodeID   int64     `json:"node_id"`
	NodeName string    `json:"node_name"`
	Host     string    `json:"host"`
	Values   []float64 `json:"values"`
}

// CompareResponse is returned by /api/monitor/compare.
type CompareResponse struct {
	Range         string          `json:"range"`
	Metric        string          `json:"metric"`
	BucketSeconds int64           `json:"bucket_seconds"`
	Labels        []string        `json:"labels"`
	Series        []CompareSeries `json:"series"`
	TotalTrafficIn  int64         `json:"total_traffic_in"`
	TotalTrafficOut int64         `json:"total_traffic_out"`
}

func PeriodStart(rangeKey string, now time.Time) time.Time {
	y, m, d := now.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	switch rangeKey {
	case "week":
		offset := (int(now.Weekday()) + 6) % 7
		return day.AddDate(0, 0, -offset)
	case "month":
		return time.Date(y, m, 1, 0, 0, 0, 0, now.Location())
	default:
		return day
	}
}

func chooseBucket(span int64) int64 {
	target := span / 96
	if target < 15 {
		target = 15
	}
	nice := []int64{15, 30, 60, 120, 300, 600, 900, 1800, 3600, 7200, 14400, 21600, 43200, 86400}
	for _, n := range nice {
		if n >= target {
			return n
		}
	}
	return nice[len(nice)-1]
}

// BuildCompare aggregates multi-node comparison series from SQLite samples.
func (c *Collector) BuildCompare(rangeKey, metric string) (*CompareResponse, error) {
	now := time.Now()
	start := PeriodStart(rangeKey, now)
	startUnix, endUnix := start.Unix(), now.Unix()
	nodes, err := c.st.ListNodes()
	if err != nil {
		return nil, err
	}
	samples, err := c.st.QuerySamples(0, startUnix, endUnix)
	if err != nil {
		return nil, err
	}
	if len(samples) == 0 {
		return &CompareResponse{
			Range:  rangeKey,
			Metric: metric,
			Labels: []string{},
			Series: []CompareSeries{},
		}, nil
	}
	// Limit span to actual first sample if just started, so chart is readable immediately
	firstTS := samples[0].TS
	span := endUnix - firstTS
	if span < 60 {
		span = 60
	}
	bucket := chooseBucket(span)

	type agg struct {
		sum float64
		n   int
	}
	bucketSet := make(map[int64]struct{})
	perNode := make(map[int64]map[int64]*agg)
	// Also calculate period traffic delta per node
	prevFlow := make(map[int64][2]int64)
	var totIn, totOut int64

	for _, sp := range samples {
		if prev, ok := prevFlow[sp.NodeID]; ok {
			if d := sp.FlowIn - prev[0]; d > 0 {
				totIn += d
			}
			if d := sp.FlowOut - prev[1]; d > 0 {
				totOut += d
			}
		}
		prevFlow[sp.NodeID] = [2]int64{sp.FlowIn, sp.FlowOut}

		b := (sp.TS / bucket) * bucket
		bucketSet[b] = struct{}{}
		m := perNode[sp.NodeID]
		if m == nil {
			m = make(map[int64]*agg)
			perNode[sp.NodeID] = m
		}
		a := m[b]
		if a == nil {
			a = &agg{}
			m[b] = a
		}
		var v float64
		switch metric {
		case "cpu":
			v = sp.CPU
		case "mem":
			v = sp.Mem
		case "conns":
			v = float64(sp.ActiveConns)
		case "ttfb":
			v = float64(sp.ProbeTTFBMs)
		default: // bandwidth (bytes/s total)
			v = sp.IOSend + sp.IORecv
		}
		a.sum += v
		a.n++
	}

	buckets := make([]int64, 0, len(bucketSet))
	for b := range bucketSet {
		buckets = append(buckets, b)
	}
	sort.Slice(buckets, func(i, j int) bool { return buckets[i] < buckets[j] })

	labels := make([]string, len(buckets))
	for i, b := range buckets {
		t := time.Unix(b, 0).In(now.Location())
		if rangeKey == "today" || rangeKey == "" {
			if bucket < 60 {
				labels[i] = t.Format("15:04:05")
			} else {
				labels[i] = t.Format("15:04")
			}
		} else {
			labels[i] = t.Format("01-02 15:04")
		}
	}

	series := make([]CompareSeries, 0, len(nodes))
	for _, n := range nodes {
		m := perNode[n.ID]
		vals := make([]float64, len(buckets))
		for i, b := range buckets {
			if m != nil && m[b] != nil && m[b].n > 0 {
				vals[i] = math.Round((m[b].sum/float64(m[b].n))*100) / 100
			}
		}
		series = append(series, CompareSeries{
			NodeID:   n.ID,
			NodeName: n.Name,
			Host:     n.Host,
			Values:   vals,
		})
	}

	return &CompareResponse{
		Range:           rangeKey,
		Metric:          metric,
		BucketSeconds:   bucket,
		Labels:          labels,
		Series:          series,
		TotalTrafficIn:  totIn,
		TotalTrafficOut: totOut,
	}, nil
}
