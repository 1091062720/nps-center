package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"nps-center/internal/auth"
	"nps-center/internal/deployer"
	"nps-center/internal/model"
	"nps-center/internal/monitor"
	"nps-center/internal/npsclient"
	"nps-center/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	version   string
	st        *store.Store
	authMgr   *auth.Manager
	npsClient *npsclient.Client
	collector *monitor.Collector
	deployer  *deployer.Manager
	distFS    fs.FS
}

func NewServer(version string, st *store.Store, authMgr *auth.Manager, npsClient *npsclient.Client, collector *monitor.Collector, dep *deployer.Manager, distFS fs.FS) *Server {
	return &Server{
		version:   version,
		st:        st,
		authMgr:   authMgr,
		npsClient: npsClient,
		collector: collector,
		deployer:  dep,
		distFS:    distFS,
	}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "version": s.version})
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", s.handleLogin)
		r.Post("/auth/logout", s.handleLogout)

		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)

			r.Get("/auth/me", s.handleMe)
			r.Post("/auth/password", s.handleChangePassword)

			r.Get("/overview", s.handleOverview)
			r.Get("/monitor/compare", s.handleCompare)
			r.Post("/monitor/poll", s.handlePollNow)

			r.Get("/nodes", s.handleListNodes)
			r.Post("/nodes/import", s.handleImportNode)
			r.Post("/nodes/install", s.handleInstallNode)
			r.Get("/nodes/{id}", s.handleGetNode)
			r.Put("/nodes/{id}", s.handleUpdateNode)
			r.Delete("/nodes/{id}", s.handleDeleteNode)
			r.Post("/nodes/{id}/poll", s.handlePollNode)
			r.Get("/nodes/{id}/metrics", s.handleNodeMetrics)
			r.Get("/nodes/{id}/clients", s.handleNodeClients)
			r.Get("/nodes/{id}/logs", s.handleNodeLogs)
			r.Post("/nodes/{id}/upgrade", s.handleNodeUpgrade)
			r.Post("/nodes/{id}/restart", s.handleNodeRestart)
			r.Post("/nodes/{id}/npc-update", s.handlePushNPCUpdate)

			r.Get("/clients", s.handleAllClients)
			r.Post("/updates/rolling", s.handleRollingUpgrade)

			r.Get("/tasks", s.handleListTasks)
			r.Get("/tasks/{id}", s.handleGetTask)
			r.Get("/tasks/{id}/stream", s.handleTaskStream)

			r.Get("/events", s.handleListEvents)
			r.Get("/settings", s.handleGetSettings)
			r.Put("/settings", s.handleSaveSettings)
			r.Post("/settings/test-webhook", s.handleTestWebhook)
		})
	})

	// Embedded SPA static files
	r.Handle("/*", s.spaHandler())
	return r
}

func (s *Server) spaHandler() http.Handler {
	sub, err := fs.Sub(s.distFS, "dist")
	if err != nil {
		return http.NotFoundHandler()
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if f, err := sub.Open(p); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		// Fallback to index.html for SPA client routing
		raw, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(raw)
	})
}

type ctxKey string

const ctxUserKey ctxKey = "username"

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var tok string
		if c, err := r.Cookie(auth.CookieName); err == nil {
			tok = c.Value
		}
		if tok == "" {
			if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
				tok = strings.TrimPrefix(h, "Bearer ")
			}
		}
		if tok == "" {
			writeErr(w, http.StatusUnauthorized, "未登录或登录已过期")
			return
		}
		claims, err := s.authMgr.VerifyToken(tok)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "登录态无效，请重新登录")
			return
		}
		ctx := context.WithValue(r.Context(), ctxUserKey, claims.Username)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "请求格式无效")
		return
	}
	ok, err := s.st.VerifyUser(strings.TrimSpace(body.Username), body.Password)
	if err != nil || !ok {
		writeErr(w, 401, "用户名或密码错误")
		return
	}
	tok, err := s.authMgr.IssueToken(strings.TrimSpace(body.Username))
	if err != nil {
		writeErr(w, 500, "签发会话失败")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 3600,
	})
	_ = s.st.AddEvent(model.Event{
		Level:    "info",
		Category: "audit",
		Title:    "管理员登录主控后台",
		Detail:   fmt.Sprintf("用户=%s IP=%s", body.Username, r.RemoteAddr),
	})
	writeJSON(w, 200, map[string]any{"ok": true, "username": body.Username, "version": s.version})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	user, _ := r.Context().Value(ctxUserKey).(string)
	writeJSON(w, 200, map[string]any{"username": user, "version": s.version})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	user, _ := r.Context().Value(ctxUserKey).(string)
	var body struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "请求格式错误")
		return
	}
	if len(body.NewPassword) < 6 {
		writeErr(w, 400, "新密码长度至少 6 位")
		return
	}
	ok, _ := s.st.VerifyUser(user, body.OldPassword)
	if !ok {
		writeErr(w, 400, "当前密码不正确")
		return
	}
	if err := s.st.UpdatePassword(user, body.NewPassword); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	_ = s.st.AddEvent(model.Event{Level: "info", Category: "audit", Title: "管理员修改了登录密码", Detail: "用户=" + user})
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	nodes, err := s.st.ListNodes()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var onlineNodes, clientsTotal, clientsOnline int
	var activeConns, todayIn, todayOut, totalIn, totalOut int64
	var bwIn, bwOut float64
	var latestVersion string
	outdatedNodes := 0
	for _, n := range nodes {
		n.Sparkline = s.st.RecentSparkline(n.ID, 24)
		if n.Online {
			onlineNodes++
			clientsTotal += n.ClientsTotal
			clientsOnline += n.ClientsOnline
			activeConns += n.ActiveConns
			bwIn += n.IORecv
			bwOut += n.IOSend
			todayIn += n.TodayTrafficIn
			todayOut += n.TodayTrafficOut
			totalIn += n.TotalFlowIn
			totalOut += n.TotalFlowOut
		}
		if n.LatestVersion != "" {
			latestVersion = n.LatestVersion
		}
		if n.HasUpdate {
			outdatedNodes++
		}
	}
	events, _ := s.st.ListEvents(8, "all")
	writeJSON(w, 200, map[string]any{
		"version":        s.version,
		"latest_version": latestVersion,
		"summary": map[string]any{
			"nodes_total":     len(nodes),
			"nodes_online":    onlineNodes,
			"nodes_outdated":  outdatedNodes,
			"clients_total":   clientsTotal,
			"clients_online":  clientsOnline,
			"active_conns":    activeConns,
			"bandwidth_in":    bwIn,
			"bandwidth_out":   bwOut,
			"today_flow_in":   todayIn,
			"today_flow_out":  todayOut,
			"total_flow_in":   totalIn,
			"total_flow_out":  totalOut,
		},
		"nodes":         nodes,
		"recent_events": events,
	})
}

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	rng := r.URL.Query().Get("range")
	if rng == "" {
		rng = "today"
	}
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		metric = "bandwidth"
	}
	res, err := s.collector.BuildCompare(rng, metric)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, res)
}

func (s *Server) handlePollNow(w http.ResponseWriter, r *http.Request) {
	s.collector.TriggerNow()
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	nodes, err := s.st.ListNodes()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	for _, n := range nodes {
		n.Sparkline = s.st.RecentSparkline(n.ID, 20)
	}
	writeJSON(w, 200, map[string]any{"nodes": nodes})
}

func (s *Server) handleGetNode(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	n, err := s.st.GetNode(id)
	if err != nil {
		writeErr(w, 404, "节点不存在")
		return
	}
	n.Sparkline = s.st.RecentSparkline(n.ID, 30)
	writeJSON(w, 200, map[string]any{"node": n})
}

func (s *Server) handleImportNode(w http.ResponseWriter, r *http.Request) {
	var req model.ImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "请求参数格式错误")
		return
	}
	req.Host = strings.TrimSpace(req.Host)
	if req.Host == "" {
		writeErr(w, 400, "请填写节点 IP 或域名")
		return
	}

	var node *model.Node
	if req.Mode == "ssh" {
		discovered, err := s.deployer.DiscoverViaSSH(req)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		node = discovered
	} else {
		if req.WebPort <= 0 {
			req.WebPort = 2628
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = "NPS-" + req.Host
		}
		node = &model.Node{
			Name:          name,
			GroupName:     req.GroupName,
			Host:          req.Host,
			WebPort:       req.WebPort,
			WebBaseURL:    req.WebBaseURL,
			UseTLS:        req.UseTLS,
			AuthKey:       strings.TrimSpace(req.AuthKey),
			BridgePort:    req.BridgePort,
			TLSBridgePort: req.TLSBridgePort,
			SSHPort:       req.SSHPort,
			SSHUser:       req.SSHUser,
			ComposeDir:    req.ComposeDir,
			ProbeURL:      strings.TrimSpace(req.ProbeURL),
		}
		if req.SaveSSHSecret {
			if req.SSHAuthType == "key" && strings.TrimSpace(req.SSHPrivateKey) != "" {
				node.SSHAuthType = "key"
				node.SSHSecret = req.SSHPrivateKey
			} else if strings.TrimSpace(req.SSHPassword) != "" {
				node.SSHAuthType = "password"
				node.SSHSecret = req.SSHPassword
			}
		}
	}

	// Quick API reachability test
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	cu, _, testErr := s.npsClient.CheckUpdate(ctx, node, false)
	cancel()
	if testErr != nil && req.Mode == "api" {
		writeErr(w, 400, fmt.Sprintf("无法连接到节点 %s:%d (%v)，请检查地址、端口和 auth_key", node.Host, node.WebPort, testErr))
		return
	}
	if cu != nil {
		node.Version = cu.CurrentVersion
	}

	id, err := s.st.CreateNode(node)
	if err != nil {
		writeErr(w, 500, "保存节点失败: "+err.Error())
		return
	}
	updated, _ := s.collector.PollNodeByID(context.Background(), id)
	_ = s.st.AddEvent(model.Event{
		NodeID:   id,
		NodeName: node.Name,
		Level:    "info",
		Category: "audit",
		Title:    fmt.Sprintf("导入已有 NPS 节点: %s", node.Name),
		Detail:   fmt.Sprintf("方式=%s %s:%d 版本=%s", req.Mode, node.Host, node.WebPort, node.Version),
	})
	writeJSON(w, 200, map[string]any{"ok": true, "node": updated})
}

func (s *Server) handleInstallNode(w http.ResponseWriter, r *http.Request) {
	var req model.InstallRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "请求参数无效")
		return
	}
	task, err := s.deployer.StartInstall(req)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "task": task})
}

func (s *Server) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	var body struct {
		Name          string `json:"name"`
		GroupName     string `json:"group_name"`
		Host          string `json:"host"`
		WebPort       int    `json:"web_port"`
		WebBaseURL    string `json:"web_base_url"`
		UseTLS        bool   `json:"use_tls"`
		AuthKey       string `json:"auth_key"`
		BridgePort    int    `json:"bridge_port"`
		TLSBridgePort int    `json:"tls_bridge_port"`
		SSHPort       int    `json:"ssh_port"`
		SSHUser       string `json:"ssh_user"`
		SSHAuthType   string `json:"ssh_auth_type"`
		SSHSecret     string `json:"ssh_secret"`
		ClearSSH      bool   `json:"clear_ssh"`
		ComposeDir    string `json:"compose_dir"`
		Image         string `json:"image"`
		ProbeURL      string `json:"probe_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "请求格式错误")
		return
	}
	n := &model.Node{
		ID:            id,
		Name:          strings.TrimSpace(body.Name),
		GroupName:     strings.TrimSpace(body.GroupName),
		Host:          strings.TrimSpace(body.Host),
		WebPort:       body.WebPort,
		WebBaseURL:    strings.TrimSpace(body.WebBaseURL),
		UseTLS:        body.UseTLS,
		AuthKey:       strings.TrimSpace(body.AuthKey),
		BridgePort:    body.BridgePort,
		TLSBridgePort: body.TLSBridgePort,
		SSHPort:       body.SSHPort,
		SSHUser:       strings.TrimSpace(body.SSHUser),
		SSHAuthType:   body.SSHAuthType,
		SSHSecret:     body.SSHSecret,
		ComposeDir:    strings.TrimSpace(body.ComposeDir),
		Image:         strings.TrimSpace(body.Image),
		ProbeURL:      strings.TrimSpace(body.ProbeURL),
	}
	updateAuth := body.AuthKey != ""
	updateSSH := body.SSHSecret != "" || body.ClearSSH
	if body.ClearSSH {
		n.SSHAuthType = "none"
		n.SSHSecret = ""
	}
	if err := s.st.UpdateNode(n, updateAuth, updateSSH); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	updated, _ := s.collector.PollNodeByID(context.Background(), id)
	writeJSON(w, 200, map[string]any{"ok": true, "node": updated})
}

func (s *Server) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	n, _ := s.st.GetNode(id)
	if err := s.st.DeleteNode(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if n != nil {
		_ = s.st.AddEvent(model.Event{Level: "warning", Category: "audit", Title: "移除了受管节点: " + n.Name, Detail: n.Host})
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handlePollNode(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	n, err := s.collector.PollNodeByID(r.Context(), id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "node": n})
}

func (s *Server) handleNodeMetrics(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	n, err := s.st.GetNode(id)
	if err != nil {
		writeErr(w, 404, "节点不存在")
		return
	}
	rng := r.URL.Query().Get("range")
	if rng == "" {
		rng = "today"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	m, err := s.npsClient.GetMetrics(ctx, n, rng)
	if err != nil {
		writeErr(w, 502, "拉取节点指标失败: "+err.Error())
		return
	}
	writeJSON(w, 200, m)
}

func (s *Server) handleNodeClients(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	n, err := s.st.GetNode(id)
	if err != nil {
		writeErr(w, 404, "节点不存在")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	clients, err := s.npsClient.ListClients(ctx, n)
	if err != nil {
		// Fall back to cached clients if live call fails
		writeJSON(w, 200, map[string]any{"clients": s.collector.GetCachedClients(id), "stale": true, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"clients": clients, "stale": false})
}

func (s *Server) handleAllClients(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"clients": s.collector.GetCachedClients(0)})
}

func (s *Server) handleNodeLogs(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	tail, _ := strconv.Atoi(r.URL.Query().Get("tail"))
	logs, err := s.deployer.FetchNodeLogs(id, tail)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"logs": logs})
}

func (s *Server) handleNodeUpgrade(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	task, err := s.deployer.StartNodeAction(id, "upgrade")
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "task": task})
}

func (s *Server) handleNodeRestart(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	task, err := s.deployer.StartNodeAction(id, "restart")
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "task": task})
}

func (s *Server) handlePushNPCUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 400, "无效的节点 ID")
		return
	}
	n, err := s.st.GetNode(id)
	if err != nil {
		writeErr(w, 404, "节点不存在")
		return
	}
	var body struct {
		ClientID int    `json:"client_id"`
		Version  string `json:"version"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	res, err := s.npsClient.PushNPCUpdate(ctx, n, body.ClientID, body.Version)
	if err != nil {
		writeErr(w, 502, "推送更新失败: "+err.Error())
		return
	}
	_ = s.st.AddEvent(model.Event{
		NodeID:   n.ID,
		NodeName: n.Name,
		Level:    "info",
		Category: "upgrade",
		Title:    fmt.Sprintf("向节点 %s 推送 NPC 更新", n.Name),
		Detail:   fmt.Sprintf("client_id=%d target=%s", body.ClientID, body.Version),
	})
	writeJSON(w, 200, res)
}

func (s *Server) handleRollingUpgrade(w http.ResponseWriter, r *http.Request) {
	var body struct {
		NodeIDs []int64 `json:"node_ids"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	task, err := s.deployer.StartRollingUpgrade(body.NodeIDs)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "task": task})
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.st.ListTasks(40)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"tasks": tasks})
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	t, err := s.deployer.GetTask(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, 404, "任务不存在")
		return
	}
	writeJSON(w, 200, map[string]any{"task": t})
}

func (s *Server) handleTaskStream(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	snap, ch, unsub, err := s.deployer.Subscribe(id)
	if err != nil {
		writeErr(w, 404, "任务不存在")
		return
	}
	defer unsub()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, 500, "streaming unsupported")
		return
	}

	// Send initial snapshot
	b, _ := json.Marshal(snap)
	_, _ = fmt.Fprintf(w, "event: snapshot\ndata: %s\n\n", b)
	flusher.Flush()

	if ch == nil {
		return
	}
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepalive.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case ev, open := <-ch:
			if !open {
				return
			}
			eb, _ := json.Marshal(ev)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, eb)
			flusher.Flush()
		}
	}
}

func (s *Server) handleListEvents(w http.ResponseWriter, r *http.Request) {
	cat := r.URL.Query().Get("category")
	events, err := s.st.ListEvents(150, cat)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"events": events})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"settings": s.st.GetSettings()})
}

func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	var cfg model.Settings
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeErr(w, 400, "参数无效")
		return
	}
	if err := s.st.SaveSettings(cfg); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	_ = s.st.AddEvent(model.Event{Level: "info", Category: "audit", Title: "更新了主控全局设置"})
	writeJSON(w, 200, map[string]any{"ok": true, "settings": s.st.GetSettings()})
}

func (s *Server) handleTestWebhook(w http.ResponseWriter, r *http.Request) {
	var body struct {
		WebhookURL string `json:"webhook_url"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	target := strings.TrimSpace(body.WebhookURL)
	if target == "" {
		target = s.st.GetSettings().WebhookURL
	}
	if target == "" {
		writeErr(w, 400, "请先填写 Webhook 地址")
		return
	}
	payload := `{"msgtype":"markdown","markdown":{"title":"NPS Center 测试通知","text":"### NPS Center 通知测试\n主控告警通道连通正常。"},"text":"NPS Center 测试通知：告警通道连通正常"}`
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, target, strings.NewReader(payload))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	hc := &http.Client{Timeout: 8 * time.Second}
	resp, err := hc.Do(req)
	if err != nil {
		writeErr(w, 502, "发送失败: "+err.Error())
		return
	}
	defer resp.Body.Close()
	writeJSON(w, 200, map[string]any{"ok": true, "http_status": resp.StatusCode})
}

func parseID(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"ok": false, "error": msg})
}
