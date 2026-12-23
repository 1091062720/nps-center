package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"nps-center/internal/auth"
	"nps-center/internal/crypto"
	"nps-center/internal/model"

	_ "modernc.org/sqlite"
)

type Store struct {
	db  *sql.DB
	box *crypto.Box
}

func Open(dataDir string, box *crypto.Box) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dataDir, "nps-center.db")
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite serializes writes cleanly with single pool conn
	s := &Store{db: db, box: box}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	ddl := `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT UNIQUE NOT NULL,
	password_hash TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS nodes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	group_name TEXT NOT NULL DEFAULT '默认分组',
	host TEXT NOT NULL,
	web_port INTEGER NOT NULL DEFAULT 2628,
	web_base_url TEXT NOT NULL DEFAULT '',
	use_tls INTEGER NOT NULL DEFAULT 0,
	auth_key_enc TEXT NOT NULL DEFAULT '',
	bridge_port INTEGER NOT NULL DEFAULT 8026,
	tls_bridge_port INTEGER NOT NULL DEFAULT 8025,
	ssh_port INTEGER NOT NULL DEFAULT 22,
	ssh_user TEXT NOT NULL DEFAULT 'root',
	ssh_auth_type TEXT NOT NULL DEFAULT 'none',
	ssh_secret_enc TEXT NOT NULL DEFAULT '',
	compose_dir TEXT NOT NULL DEFAULT '/opt/nps',
	image TEXT NOT NULL DEFAULT 'ghcr.nju.edu.cn/1091062720/nps:latest',
	probe_url TEXT NOT NULL DEFAULT '',
	online INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT '',
	version TEXT NOT NULL DEFAULT '',
	latest_version TEXT NOT NULL DEFAULT '',
	has_update INTEGER NOT NULL DEFAULT 0,
	cpu REAL NOT NULL DEFAULT 0,
	mem REAL NOT NULL DEFAULT 0,
	swap REAL NOT NULL DEFAULT 0,
	load1 REAL NOT NULL DEFAULT 0,
	load5 REAL NOT NULL DEFAULT 0,
	load15 REAL NOT NULL DEFAULT 0,
	tcp INTEGER NOT NULL DEFAULT 0,
	udp INTEGER NOT NULL DEFAULT 0,
	io_send REAL NOT NULL DEFAULT 0,
	io_recv REAL NOT NULL DEFAULT 0,
	clients_total INTEGER NOT NULL DEFAULT 0,
	clients_online INTEGER NOT NULL DEFAULT 0,
	active_conns INTEGER NOT NULL DEFAULT 0,
	today_traffic_in INTEGER NOT NULL DEFAULT 0,
	today_traffic_out INTEGER NOT NULL DEFAULT 0,
	total_flow_in INTEGER NOT NULL DEFAULT 0,
	total_flow_out INTEGER NOT NULL DEFAULT 0,
	api_latency_ms INTEGER NOT NULL DEFAULT 0,
	probe_status INTEGER NOT NULL DEFAULT 0,
	probe_ttfb_ms INTEGER NOT NULL DEFAULT 0,
	probe_error TEXT NOT NULL DEFAULT '',
	last_seen_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS node_samples (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	node_id INTEGER NOT NULL,
	ts INTEGER NOT NULL,
	online INTEGER NOT NULL,
	cpu REAL NOT NULL,
	mem REAL NOT NULL,
	load1 REAL NOT NULL,
	tcp INTEGER NOT NULL,
	active_conns INTEGER NOT NULL,
	io_send REAL NOT NULL,
	io_recv REAL NOT NULL,
	clients_online INTEGER NOT NULL,
	flow_in INTEGER NOT NULL,
	flow_out INTEGER NOT NULL,
	probe_status INTEGER NOT NULL,
	probe_ttfb_ms INTEGER NOT NULL,
	FOREIGN KEY(node_id) REFERENCES nodes(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_node_samples_node_ts ON node_samples(node_id, ts);
CREATE INDEX IF NOT EXISTS idx_node_samples_ts ON node_samples(ts);

CREATE TABLE IF NOT EXISTS tasks (
	id TEXT PRIMARY KEY,
	type TEXT NOT NULL,
	status TEXT NOT NULL,
	node_id INTEGER NOT NULL DEFAULT 0,
	node_name TEXT NOT NULL DEFAULT '',
	target_host TEXT NOT NULL DEFAULT '',
	current_step INTEGER NOT NULL DEFAULT 0,
	total_steps INTEGER NOT NULL DEFAULT 1,
	step_title TEXT NOT NULL DEFAULT '',
	message TEXT NOT NULL DEFAULT '',
	result_json TEXT NOT NULL DEFAULT '',
	logs TEXT NOT NULL DEFAULT '',
	started_at INTEGER NOT NULL,
	finished_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_tasks_started_at ON tasks(started_at DESC);

CREATE TABLE IF NOT EXISTS events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	node_id INTEGER NOT NULL DEFAULT 0,
	node_name TEXT NOT NULL DEFAULT '',
	level TEXT NOT NULL,
	category TEXT NOT NULL,
	title TEXT NOT NULL,
	detail TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_events_created_at ON events(created_at DESC);
`
	_, err := s.db.Exec(ddl)
	return err
}

// EnsureAdmin creates the initial admin user if no users exist.
func (s *Store) EnsureAdmin(username, password string) (bool, error) {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return false, err
	}
	now := time.Now().Unix()
	_, err = s.db.Exec(`INSERT INTO users(username, password_hash, created_at, updated_at) VALUES(?,?,?,?)`, username, hash, now, now)
	return err == nil, err
}

func (s *Store) VerifyUser(username, password string) (bool, error) {
	var hash string
	err := s.db.QueryRow(`SELECT password_hash FROM users WHERE username = ?`, username).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return auth.CheckPassword(hash, password), nil
}

func (s *Store) UpdatePassword(username, newPassword string) error {
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE users SET password_hash = ?, updated_at = ? WHERE username = ?`, hash, time.Now().Unix(), username)
	return err
}

func DefaultSettings() model.Settings {
	return model.Settings{
		PollIntervalSec:   15,
		DefaultImage:      "ghcr.nju.edu.cn/1091062720/nps:latest",
		DefaultComposeDir: "/opt/nps",
		CPUAlertThreshold: 90,
		MemAlertThreshold: 90,
		TTFBAlertMs:       2500,
		WebhookURL:        "",
		WebhookEnabled:    false,
		RetentionDays:     40,
	}
}

func (s *Store) GetSettings() model.Settings {
	cfg := DefaultSettings()
	var raw string
	if err := s.db.QueryRow(`SELECT value FROM settings WHERE key = 'global'`).Scan(&raw); err == nil {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	if cfg.PollIntervalSec < 5 {
		cfg.PollIntervalSec = 15
	}
	if cfg.DefaultImage == "" {
		cfg.DefaultImage = "ghcr.nju.edu.cn/1091062720/nps:latest"
	}
	if cfg.DefaultComposeDir == "" {
		cfg.DefaultComposeDir = "/opt/nps"
	}
	if cfg.RetentionDays < 7 {
		cfg.RetentionDays = 40
	}
	return cfg
}

func (s *Store) SaveSettings(cfg model.Settings) error {
	if cfg.PollIntervalSec < 5 {
		cfg.PollIntervalSec = 5
	}
	if cfg.PollIntervalSec > 300 {
		cfg.PollIntervalSec = 300
	}
	if cfg.RetentionDays < 7 {
		cfg.RetentionDays = 7
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO settings(key, value) VALUES('global', ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, string(raw))
	return err
}

func (s *Store) CreateNode(n *model.Node) (int64, error) {
	now := time.Now().Unix()
	if n.GroupName == "" {
		n.GroupName = "默认分组"
	}
	if n.WebPort == 0 {
		n.WebPort = 2628
	}
	if n.SSHPort == 0 {
		n.SSHPort = 22
	}
	if n.SSHUser == "" {
		n.SSHUser = "root"
	}
	if n.SSHAuthType == "" {
		n.SSHAuthType = "none"
	}
	if n.ComposeDir == "" {
		n.ComposeDir = "/opt/nps"
	}
	if n.Image == "" {
		n.Image = "ghcr.nju.edu.cn/1091062720/nps:latest"
	}
	authEnc, err := s.box.Encrypt(n.AuthKey)
	if err != nil {
		return 0, err
	}
	sshEnc, err := s.box.Encrypt(n.SSHSecret)
	if err != nil {
		return 0, err
	}
	res, err := s.db.Exec(`INSERT INTO nodes(
		name, group_name, host, web_port, web_base_url, use_tls, auth_key_enc,
		bridge_port, tls_bridge_port, ssh_port, ssh_user, ssh_auth_type, ssh_secret_enc,
		compose_dir, image, probe_url, created_at, updated_at
	) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		n.Name, n.GroupName, n.Host, n.WebPort, n.WebBaseURL, boolToInt(n.UseTLS), authEnc,
		n.BridgePort, n.TLSBridgePort, n.SSHPort, n.SSHUser, n.SSHAuthType, sshEnc,
		n.ComposeDir, n.Image, n.ProbeURL, now, now)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	n.ID = id
	n.CreatedAt = now
	n.UpdatedAt = now
	return id, err
}

func (s *Store) UpdateNode(n *model.Node, updateAuthKey, updateSSHSecret bool) error {
	now := time.Now().Unix()
	existing, err := s.GetNode(n.ID)
	if err != nil {
		return err
	}
	authKey := existing.AuthKey
	if updateAuthKey {
		authKey = n.AuthKey
	}
	sshSecret := existing.SSHSecret
	if updateSSHSecret {
		sshSecret = n.SSHSecret
	}
	authEnc, err := s.box.Encrypt(authKey)
	if err != nil {
		return err
	}
	sshEnc, err := s.box.Encrypt(sshSecret)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE nodes SET
		name=?, group_name=?, host=?, web_port=?, web_base_url=?, use_tls=?, auth_key_enc=?,
		bridge_port=?, tls_bridge_port=?, ssh_port=?, ssh_user=?, ssh_auth_type=?, ssh_secret_enc=?,
		compose_dir=?, image=?, probe_url=?, updated_at=?
		WHERE id=?`,
		n.Name, n.GroupName, n.Host, n.WebPort, n.WebBaseURL, boolToInt(n.UseTLS), authEnc,
		n.BridgePort, n.TLSBridgePort, n.SSHPort, n.SSHUser, n.SSHAuthType, sshEnc,
		n.ComposeDir, n.Image, n.ProbeURL, now, n.ID)
	return err
}

func (s *Store) DeleteNode(id int64) error {
	_, err := s.db.Exec(`DELETE FROM nodes WHERE id = ?`, id)
	return err
}

const nodeSelectCols = `
	id, name, group_name, host, web_port, web_base_url, use_tls, auth_key_enc,
	bridge_port, tls_bridge_port, ssh_port, ssh_user, ssh_auth_type, ssh_secret_enc,
	compose_dir, image, probe_url,
	online, last_error, version, latest_version, has_update,
	cpu, mem, swap, load1, load5, load15, tcp, udp, io_send, io_recv,
	clients_total, clients_online, active_conns,
	today_traffic_in, today_traffic_out, total_flow_in, total_flow_out,
	api_latency_ms, probe_status, probe_ttfb_ms, probe_error,
	last_seen_at, created_at, updated_at
`

func (s *Store) scanNode(row interface{ Scan(dest ...any) error }) (*model.Node, error) {
	var n model.Node
	var useTLS, online, hasUpdate int
	var authEnc, sshEnc string
	err := row.Scan(
		&n.ID, &n.Name, &n.GroupName, &n.Host, &n.WebPort, &n.WebBaseURL, &useTLS, &authEnc,
		&n.BridgePort, &n.TLSBridgePort, &n.SSHPort, &n.SSHUser, &n.SSHAuthType, &sshEnc,
		&n.ComposeDir, &n.Image, &n.ProbeURL,
		&online, &n.LastError, &n.Version, &n.LatestVersion, &hasUpdate,
		&n.CPU, &n.Mem, &n.Swap, &n.Load1, &n.Load5, &n.Load15, &n.TCP, &n.UDP, &n.IOSend, &n.IORecv,
		&n.ClientsTotal, &n.ClientsOnline, &n.ActiveConns,
		&n.TodayTrafficIn, &n.TodayTrafficOut, &n.TotalFlowIn, &n.TotalFlowOut,
		&n.APILatencyMs, &n.ProbeStatus, &n.ProbeTTFBMs, &n.ProbeError,
		&n.LastSeenAt, &n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	n.UseTLS = useTLS == 1
	n.Online = online == 1
	n.HasUpdate = hasUpdate == 1
	if dec, e := s.box.Decrypt(authEnc); e == nil {
		n.AuthKey = dec
	}
	if dec, e := s.box.Decrypt(sshEnc); e == nil {
		n.SSHSecret = dec
	}
	n.HasAuthKey = n.AuthKey != ""
	n.HasSSHSecret = n.SSHSecret != ""
	return &n, nil
}

func (s *Store) ListNodes() ([]*model.Node, error) {
	rows, err := s.db.Query(`SELECT ` + nodeSelectCols + ` FROM nodes ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*model.Node, 0)
	for rows.Next() {
		n, err := s.scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Store) GetNode(id int64) (*model.Node, error) {
	return s.scanNode(s.db.QueryRow(`SELECT `+nodeSelectCols+` FROM nodes WHERE id = ?`, id))
}

func (s *Store) FindNodeByHostPort(host string, webPort int) (*model.Node, error) {
	return s.scanNode(s.db.QueryRow(`SELECT `+nodeSelectCols+` FROM nodes WHERE host = ? AND web_port = ? LIMIT 1`, host, webPort))
}

func (s *Store) UpdateNodeSnapshot(n *model.Node) error {
	_, err := s.db.Exec(`UPDATE nodes SET
		online=?, last_error=?, version=?, latest_version=?, has_update=?,
		cpu=?, mem=?, swap=?, load1=?, load5=?, load15=?, tcp=?, udp=?, io_send=?, io_recv=?,
		clients_total=?, clients_online=?, active_conns=?,
		today_traffic_in=?, today_traffic_out=?, total_flow_in=?, total_flow_out=?,
		api_latency_ms=?, probe_status=?, probe_ttfb_ms=?, probe_error=?, last_seen_at=?
		WHERE id=?`,
		boolToInt(n.Online), n.LastError, n.Version, n.LatestVersion, boolToInt(n.HasUpdate),
		n.CPU, n.Mem, n.Swap, n.Load1, n.Load5, n.Load15, n.TCP, n.UDP, n.IOSend, n.IORecv,
		n.ClientsTotal, n.ClientsOnline, n.ActiveConns,
		n.TodayTrafficIn, n.TodayTrafficOut, n.TotalFlowIn, n.TotalFlowOut,
		n.APILatencyMs, n.ProbeStatus, n.ProbeTTFBMs, n.ProbeError, n.LastSeenAt,
		n.ID)
	return err
}

func (s *Store) InsertSample(sp model.NodeSample) error {
	_, err := s.db.Exec(`INSERT INTO node_samples(
		node_id, ts, online, cpu, mem, load1, tcp, active_conns, io_send, io_recv,
		clients_online, flow_in, flow_out, probe_status, probe_ttfb_ms
	) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		sp.NodeID, sp.TS, boolToInt(sp.Online), sp.CPU, sp.Mem, sp.Load1, sp.TCP, sp.ActiveConns,
		sp.IOSend, sp.IORecv, sp.ClientsOnline, sp.FlowIn, sp.FlowOut, sp.ProbeStatus, sp.ProbeTTFBMs)
	return err
}

func (s *Store) QuerySamples(nodeID int64, fromTS, toTS int64) ([]model.NodeSample, error) {
	var rows *sql.Rows
	var err error
	if nodeID > 0 {
		rows, err = s.db.Query(`SELECT id, node_id, ts, online, cpu, mem, load1, tcp, active_conns, io_send, io_recv, clients_online, flow_in, flow_out, probe_status, probe_ttfb_ms
			FROM node_samples WHERE node_id = ? AND ts >= ? AND ts <= ? ORDER BY ts ASC`, nodeID, fromTS, toTS)
	} else {
		rows, err = s.db.Query(`SELECT id, node_id, ts, online, cpu, mem, load1, tcp, active_conns, io_send, io_recv, clients_online, flow_in, flow_out, probe_status, probe_ttfb_ms
			FROM node_samples WHERE ts >= ? AND ts <= ? ORDER BY ts ASC`, fromTS, toTS)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.NodeSample, 0, 256)
	for rows.Next() {
		var sp model.NodeSample
		var online int
		if err := rows.Scan(&sp.ID, &sp.NodeID, &sp.TS, &online, &sp.CPU, &sp.Mem, &sp.Load1, &sp.TCP, &sp.ActiveConns,
			&sp.IOSend, &sp.IORecv, &sp.ClientsOnline, &sp.FlowIn, &sp.FlowOut, &sp.ProbeStatus, &sp.ProbeTTFBMs); err != nil {
			return nil, err
		}
		sp.Online = online == 1
		out = append(out, sp)
	}
	return out, rows.Err()
}

func (s *Store) RecentSparkline(nodeID int64, limit int) []float64 {
	rows, err := s.db.Query(`SELECT io_send + io_recv FROM node_samples WHERE node_id = ? ORDER BY ts DESC LIMIT ?`, nodeID, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	rev := make([]float64, 0, limit)
	for rows.Next() {
		var v float64
		if rows.Scan(&v) == nil {
			rev = append(rev, v)
		}
	}
	// reverse to chronological
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

func (s *Store) PruneOldSamples(olderThan int64) error {
	_, err := s.db.Exec(`DELETE FROM node_samples WHERE ts < ?`, olderThan)
	return err
}

func (s *Store) SaveTask(t *model.Task) error {
	_, err := s.db.Exec(`INSERT INTO tasks(
		id, type, status, node_id, node_name, target_host, current_step, total_steps,
		step_title, message, result_json, logs, started_at, finished_at
	) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	ON CONFLICT(id) DO UPDATE SET
		status=excluded.status, node_id=excluded.node_id, node_name=excluded.node_name,
		current_step=excluded.current_step, total_steps=excluded.total_steps,
		step_title=excluded.step_title, message=excluded.message,
		result_json=excluded.result_json, logs=excluded.logs, finished_at=excluded.finished_at`,
		t.ID, t.Type, t.Status, t.NodeID, t.NodeName, t.TargetHost, t.CurrentStep, t.TotalSteps,
		t.StepTitle, t.Message, t.ResultJSON, t.Logs, t.StartedAt, t.FinishedAt)
	return err
}

func (s *Store) GetTask(id string) (*model.Task, error) {
	var t model.Task
	err := s.db.QueryRow(`SELECT id, type, status, node_id, node_name, target_host, current_step, total_steps,
		step_title, message, result_json, logs, started_at, finished_at FROM tasks WHERE id = ?`, id).Scan(
		&t.ID, &t.Type, &t.Status, &t.NodeID, &t.NodeName, &t.TargetHost, &t.CurrentStep, &t.TotalSteps,
		&t.StepTitle, &t.Message, &t.ResultJSON, &t.Logs, &t.StartedAt, &t.FinishedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Store) ListTasks(limit int) ([]*model.Task, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.db.Query(`SELECT id, type, status, node_id, node_name, target_host, current_step, total_steps,
		step_title, message, result_json, '', started_at, finished_at FROM tasks ORDER BY started_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*model.Task, 0)
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.Type, &t.Status, &t.NodeID, &t.NodeName, &t.TargetHost, &t.CurrentStep, &t.TotalSteps,
			&t.StepTitle, &t.Message, &t.ResultJSON, &t.Logs, &t.StartedAt, &t.FinishedAt); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	return out, rows.Err()
}

func (s *Store) AddEvent(ev model.Event) error {
	if ev.CreatedAt == 0 {
		ev.CreatedAt = time.Now().Unix()
	}
	_, err := s.db.Exec(`INSERT INTO events(node_id, node_name, level, category, title, detail, created_at) VALUES(?,?,?,?,?,?,?)`,
		ev.NodeID, ev.NodeName, ev.Level, ev.Category, ev.Title, ev.Detail, ev.CreatedAt)
	return err
}

func (s *Store) ListEvents(limit int, category string) ([]model.Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var rows *sql.Rows
	var err error
	if category != "" && category != "all" {
		rows, err = s.db.Query(`SELECT id, node_id, node_name, level, category, title, detail, created_at FROM events WHERE category = ? ORDER BY created_at DESC, id DESC LIMIT ?`, category, limit)
	} else {
		rows, err = s.db.Query(`SELECT id, node_id, node_name, level, category, title, detail, created_at FROM events ORDER BY created_at DESC, id DESC LIMIT ?`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Event, 0)
	for rows.Next() {
		var ev model.Event
		if err := rows.Scan(&ev.ID, &ev.NodeID, &ev.NodeName, &ev.Level, &ev.Category, &ev.Title, &ev.Detail, &ev.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
