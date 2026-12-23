package deployer

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"nps-center/internal/crypto"
	"nps-center/internal/model"
	"nps-center/internal/monitor"
	"nps-center/internal/npsclient"
	"nps-center/internal/store"

	"golang.org/x/crypto/ssh"
)

type StreamEvent struct {
	Type        string `json:"type"` // "log" | "step" | "done" | "error"
	Time        string `json:"time"`
	Line        string `json:"line,omitempty"`
	Step        int    `json:"step,omitempty"`
	TotalSteps  int    `json:"total_steps,omitempty"`
	StepTitle   string `json:"step_title,omitempty"`
	Status      string `json:"status,omitempty"`
	Message     string `json:"message,omitempty"`
	ResultJSON  string `json:"result_json,omitempty"`
}

type liveTask struct {
	mu          sync.Mutex
	task        *model.Task
	logBuf      strings.Builder
	subscribers map[chan StreamEvent]struct{}
	closed      bool
}

type Manager struct {
	st        *store.Store
	client    *npsclient.Client
	collector *monitor.Collector

	mu    sync.RWMutex
	tasks map[string]*liveTask
}

func New(st *store.Store, client *npsclient.Client, collector *monitor.Collector) *Manager {
	return &Manager{
		st:        st,
		client:    client,
		collector: collector,
		tasks:     make(map[string]*liveTask),
	}
}

func (m *Manager) newLiveTask(taskType, nodeName, targetHost string, nodeID int64, totalSteps int) *liveTask {
	id := fmt.Sprintf("tsk_%d_%s", time.Now().UnixMilli(), crypto.RandomString(5))
	t := &model.Task{
		ID:         id,
		Type:       taskType,
		Status:     "running",
		NodeID:     nodeID,
		NodeName:   nodeName,
		TargetHost: targetHost,
		TotalSteps: totalSteps,
		StartedAt:  time.Now().Unix(),
	}
	lt := &liveTask{
		task:        t,
		subscribers: make(map[chan StreamEvent]struct{}),
	}
	m.mu.Lock()
	m.tasks[id] = lt
	m.mu.Unlock()
	_ = m.st.SaveTask(t)
	return lt
}

func (m *Manager) GetTask(id string) (*model.Task, error) {
	m.mu.RLock()
	lt, ok := m.tasks[id]
	m.mu.RUnlock()
	if ok {
		lt.mu.Lock()
		cp := *lt.task
		cp.Logs = lt.logBuf.String()
		lt.mu.Unlock()
		return &cp, nil
	}
	return m.st.GetTask(id)
}

// Subscribe returns existing log lines, current task snapshot, a live channel, and an unsubscribe func.
func (m *Manager) Subscribe(id string) (snapshot *model.Task, ch chan StreamEvent, unsub func(), err error) {
	m.mu.RLock()
	lt, ok := m.tasks[id]
	m.mu.RUnlock()
	if !ok {
		t, derr := m.st.GetTask(id)
		if derr != nil {
			return nil, nil, nil, derr
		}
		return t, nil, func() {}, nil
	}
	lt.mu.Lock()
	cp := *lt.task
	cp.Logs = lt.logBuf.String()
	if lt.closed {
		lt.mu.Unlock()
		return &cp, nil, func() {}, nil
	}
	ch = make(chan StreamEvent, 128)
	lt.subscribers[ch] = struct{}{}
	lt.mu.Unlock()
	unsub = func() {
		lt.mu.Lock()
		delete(lt.subscribers, ch)
		lt.mu.Unlock()
	}
	return &cp, ch, unsub, nil
}

func (m *Manager) emit(lt *liveTask, ev StreamEvent) {
	ev.Time = time.Now().Format("15:04:05")
	lt.mu.Lock()
	switch ev.Type {
	case "log":
		lt.logBuf.WriteString("[" + ev.Time + "] " + ev.Line + "\n")
	case "step":
		lt.task.CurrentStep = ev.Step
		lt.task.StepTitle = ev.StepTitle
		lt.logBuf.WriteString(fmt.Sprintf("[%s] ==> 步骤 %d/%d: %s\n", ev.Time, ev.Step, lt.task.TotalSteps, ev.StepTitle))
	case "done", "error":
		lt.task.Status = ev.Status
		lt.task.Message = ev.Message
		lt.task.ResultJSON = ev.ResultJSON
		lt.task.FinishedAt = time.Now().Unix()
		lt.task.Logs = lt.logBuf.String()
		lt.closed = true
	}
	for ch := range lt.subscribers {
		select {
		case ch <- ev:
		default:
		}
		if lt.closed {
			close(ch)
			delete(lt.subscribers, ch)
		}
	}
	cp := *lt.task
	cp.Logs = lt.logBuf.String()
	lt.mu.Unlock()
	_ = m.st.SaveTask(&cp)
}

func (m *Manager) logf(lt *liveTask, format string, args ...any) {
	m.emit(lt, StreamEvent{Type: "log", Line: fmt.Sprintf(format, args...)})
}

func (m *Manager) step(lt *liveTask, idx int, title string) {
	m.emit(lt, StreamEvent{Type: "step", Step: idx, TotalSteps: lt.task.TotalSteps, StepTitle: title})
}

func (m *Manager) finish(lt *liveTask, ok bool, msg string, result any) {
	status := "success"
	evType := "done"
	if !ok {
		status = "failed"
		evType = "error"
	}
	var resJSON string
	if result != nil {
		if b, err := json.Marshal(result); err == nil {
			resJSON = string(b)
		}
	}
	m.emit(lt, StreamEvent{
		Type:       evType,
		Status:     status,
		Message:    msg,
		ResultJSON: resJSON,
	})
}

// SSH helper
func dialSSH(host string, port int, user, authType, secret string) (*ssh.Client, error) {
	if port <= 0 {
		port = 22
	}
	if user == "" {
		user = "root"
	}
	var authMethods []ssh.AuthMethod
	switch authType {
	case "key":
		signer, err := ssh.ParsePrivateKey([]byte(secret))
		if err != nil {
			return nil, fmt.Errorf("解析 SSH 私钥失败: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	default:
		if secret == "" {
			return nil, errors.New("未提供 SSH 登录密码")
		}
		authMethods = append(authMethods, ssh.Password(secret))
		authMethods = append(authMethods, ssh.KeyboardInteractive(func(u, instruction string, questions []string, echos []bool) ([]string, error) {
			ans := make([]string, len(questions))
			for i := range questions {
				ans[i] = secret
			}
			return ans, nil
		}))
	}
	cfg := &ssh.ClientConfig{
		User:            user,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         12 * time.Second,
	}
	addr := net.JoinHostPort(strings.TrimSpace(host), strconv.Itoa(port))
	return ssh.Dial("tcp", addr, cfg)
}

func runSSH(client *ssh.Client, cmd string) (string, error) {
	sess, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer sess.Close()
	var buf bytes.Buffer
	sess.Stdout = &buf
	sess.Stderr = &buf
	err = sess.Run(cmd)
	return buf.String(), err
}

func runSSHStream(client *ssh.Client, cmd string, onLine func(string)) error {
	sess, err := client.NewSession()
	if err != nil {
		return err
	}
	defer sess.Close()
	pr, pw := io.Pipe()
	sess.Stdout = pw
	sess.Stderr = pw
	done := make(chan struct{})
	go func() {
		defer close(done)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 32*1024), 512*1024)
		for sc.Scan() {
			line := strings.TrimSpace(stripANSI(sc.Text()))
			if line != "" && onLine != nil {
				onLine(line)
			}
		}
	}()
	runErr := sess.Run(cmd)
	_ = pw.Close()
	<-done
	return runErr
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// StartInstall runs the 6-step SSH NPS installation workflow asynchronously.
func (m *Manager) StartInstall(req model.InstallRequest) (*model.Task, error) {
	req.Host = strings.TrimSpace(req.Host)
	if req.Host == "" {
		return nil, errors.New("请填写服务器 IP 或域名")
	}
	if req.Name == "" {
		req.Name = "NPS-" + req.Host
	}
	if req.GroupName == "" {
		req.GroupName = "默认分组"
	}
	if req.SSHPort <= 0 {
		req.SSHPort = 22
	}
	if req.SSHUser == "" {
		req.SSHUser = "root"
	}
	if req.SSHAuthType == "" {
		req.SSHAuthType = "password"
	}
	secret := req.SSHPassword
	if req.SSHAuthType == "key" {
		secret = req.SSHPrivateKey
	}
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("请填写 SSH 密码或私钥")
	}

	cfg := m.st.GetSettings()
	if req.Image == "" {
		req.Image = cfg.DefaultImage
	}
	if req.ComposeDir == "" {
		req.ComposeDir = cfg.DefaultComposeDir
	}
	if req.WebPort <= 0 {
		req.WebPort = 2628
	}
	if req.BridgePort <= 0 {
		req.BridgePort = 8026
	}
	if req.TLSBridgePort <= 0 {
		req.TLSBridgePort = 8025
	}
	if req.WebUsername == "" {
		req.WebUsername = "admin"
	}
	if req.WebPassword == "" {
		req.WebPassword = crypto.RandomString(12)
	}
	if req.AuthKey == "" {
		req.AuthKey = crypto.RandomString(16)
	}

	lt := m.newLiveTask("install", req.Name, req.Host, 0, 6)
	go m.execInstall(lt, req, secret)
	cp := *lt.task
	return &cp, nil
}

func (m *Manager) execInstall(lt *liveTask, req model.InstallRequest, secret string) {
	// Step 1: SSH connect & probe system
	m.step(lt, 1, "连接 SSH 并探测目标服务器环境")
	m.logf(lt, "正在连接 %s@%s:%d ...", req.SSHUser, req.Host, req.SSHPort)
	cli, err := dialSSH(req.Host, req.SSHPort, req.SSHUser, req.SSHAuthType, secret)
	if err != nil {
		m.logf(lt, "SSH 连接失败: %v", err)
		m.finish(lt, false, "SSH 连接失败: "+err.Error(), nil)
		return
	}
	defer cli.Close()

	sysOut, _ := runSSH(cli, `echo "OS: $(. /etc/os-release 2>/dev/null && echo $PRETTY_NAME || uname -a)"; echo "ARCH: $(uname -m) | CPU: $(nproc)核 | MEM: $(free -h 2>/dev/null | awk '/Mem:/{print $2}') | DISK: $(df -h / | awk 'NR==2{print $4}') 可用"`)
	for _, line := range strings.Split(strings.TrimSpace(sysOut), "\n") {
		if strings.TrimSpace(line) != "" {
			m.logf(lt, "%s", strings.TrimSpace(line))
		}
	}

	// Step 2: Port pre-check
	m.step(lt, 2, "检测端口占用与目录状态")
	portsToCheck := []int{req.WebPort, req.BridgePort, req.TLSBridgePort}
	portListStr := ""
	for _, p := range portsToCheck {
		portListStr += fmt.Sprintf(" %d", p)
	}
	checkCmd := fmt.Sprintf(`for p in%s; do if ss -lnt 2>/dev/null | awk '{print $4}' | grep -qE "(:|\\])${p}$"; then echo "PORT_IN_USE:$p"; fi; done`, portListStr)
	portOut, _ := runSSH(cli, checkCmd)
	if strings.Contains(portOut, "PORT_IN_USE:") {
		m.logf(lt, "端口冲突检测结果: %s", strings.TrimSpace(portOut))
		m.logf(lt, "提示: 若目标端口已有旧 NPS 占用，可先停止旧容器或更换端口")
	} else {
		m.logf(lt, "端口 %d / %d / %d 检查通过，无冲突", req.WebPort, req.BridgePort, req.TLSBridgePort)
	}

	// Step 3: Ensure Docker & Compose
	m.step(lt, 3, "检查并准备 Docker 与 Compose 环境")
	dkCheck, dkErr := runSSH(cli, `command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1 && (docker compose version >/dev/null 2>&1 || command -v docker-compose >/dev/null 2>&1) && echo DOCKER_OK`)
	if dkErr != nil || !strings.Contains(dkCheck, "DOCKER_OK") {
		m.logf(lt, "未检测到可用的 Docker / Compose，正在自动安装（使用国内镜像源）...")
		installDockerCmd := `set -e
if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | sh -s -- --mirror Aliyun
fi
systemctl enable docker >/dev/null 2>&1 || true
systemctl start docker >/dev/null 2>&1 || true
docker --version
docker compose version || true`
		if err := runSSHStream(cli, installDockerCmd, func(line string) { m.logf(lt, "%s", line) }); err != nil {
			m.logf(lt, "Docker 自动安装失败: %v", err)
			m.finish(lt, false, "Docker 安装失败: "+err.Error(), nil)
			return
		}
	} else {
		verOut, _ := runSSH(cli, `docker --version; docker compose version 2>/dev/null || docker-compose --version 2>/dev/null`)
		for _, line := range strings.Split(strings.TrimSpace(verOut), "\n") {
			m.logf(lt, "已就绪: %s", strings.TrimSpace(line))
		}
	}

	// Step 4: Write configuration and docker-compose.yml
	m.step(lt, 4, "生成 NPS 配置文件与 docker-compose.yml")
	authCryptKey := crypto.RandomString(16)
	npsConf := fmt.Sprintf(`appname = nps
runmode = dev

http_proxy_ip=0.0.0.0
http_proxy_port=%s
https_proxy_port=%s
https_just_proxy=true
https_default_cert_file=conf/server.pem
https_default_key_file=conf/server.key

bridge_type=tcp
bridge_port=%d
bridge_ip=0.0.0.0

public_vkey=
ip_limit=false
flow_store_interval=1
log_level=6

web_host=
web_username=%s
web_password=%s
web_port=%d
web_ip=0.0.0.0
web_base_url=
web_open_ssl=false
web_cert_file=conf/server.pem
web_key_file=conf/server.key

auth_key=%s
auth_crypt_key=%s

allow_user_login=false
allow_user_register=false
allow_user_change_username=false
allow_flow_limit=true
allow_rate_limit=true
allow_tunnel_num_limit=true
allow_local_proxy=false
allow_connection_num_limit=true
allow_multi_ip=true
system_info_display=true
http_cache=false
http_cache_length=100
http_add_origin_header=false
disconnect_timeout=60

tls_enable=true
tls_bridge_port=%d
`, req.HTTPProxyPort, req.HTTPSProxyPort, req.BridgePort, req.WebUsername, req.WebPassword, req.WebPort, req.AuthKey, authCryptKey, req.TLSBridgePort)

	composeYAML := fmt.Sprintf(`services:
  nps:
    image: %s
    container_name: nps-server
    restart: unless-stopped
    network_mode: host
    environment:
      - TZ=Asia/Shanghai
    volumes:
      - ./conf:/conf
    logging:
      driver: "json-file"
      options:
        max-size: "50m"
        max-file: "3"
`, req.Image)

	dirQ := shellSingleQuote(req.ComposeDir)
	writeScript := fmt.Sprintf(`set -e
mkdir -p %s/conf
cat <<'EOF_NPS_CONF' > %s/conf/nps.conf
%sEOF_NPS_CONF
cat <<'EOF_COMPOSE' > %s/docker-compose.yml
%sEOF_COMPOSE
echo "CONFIG_WRITTEN_OK"`, dirQ, dirQ, npsConf, dirQ, composeYAML)

	if out, err := runSSH(cli, writeScript); err != nil {
		m.logf(lt, "写入配置失败: %s (%v)", strings.TrimSpace(out), err)
		m.finish(lt, false, "写入配置失败: "+err.Error(), nil)
		return
	}
	m.logf(lt, "已写入 %s/conf/nps.conf 与 docker-compose.yml (network_mode: host, 日志轮转 50m×3)", req.ComposeDir)

	// Step 5: Pull image and start container
	m.step(lt, 5, "拉取镜像并启动 NPS 服务容器")
	startCmd := fmt.Sprintf(`set -e
cd %s
if docker compose version >/dev/null 2>&1; then
  docker compose pull
  docker compose up -d --force-recreate
else
  docker-compose pull
  docker-compose up -d --force-recreate
fi`, dirQ)
	if err := runSSHStream(cli, startCmd, func(line string) { m.logf(lt, "%s", line) }); err != nil {
		m.logf(lt, "启动容器失败: %v", err)
		m.finish(lt, false, "启动 NPS 容器失败: "+err.Error(), nil)
		return
	}
	m.logf(lt, "NPS 容器已启动，等待服务监听就绪...")

	// Step 6: Health check & register node
	m.step(lt, 6, "健康检查并自动纳管到主控后台")
	node := &model.Node{
		Name:          req.Name,
		GroupName:     req.GroupName,
		Host:          req.Host,
		WebPort:       req.WebPort,
		AuthKey:       req.AuthKey,
		BridgePort:    req.BridgePort,
		TLSBridgePort: req.TLSBridgePort,
		SSHPort:       req.SSHPort,
		SSHUser:       req.SSHUser,
		ComposeDir:    req.ComposeDir,
		Image:         req.Image,
		ProbeURL:      req.ProbeURL,
	}
	if req.SaveSSHSecret {
		node.SSHAuthType = req.SSHAuthType
		node.SSHSecret = secret
	} else {
		node.SSHAuthType = "none"
	}

	var cu *npsclient.CheckUpdateResp
	var lastErr error
	for attempt := 1; attempt <= 10; attempt++ {
		time.Sleep(1500 * time.Millisecond)
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		resp, lat, err := m.client.CheckUpdate(ctx, node, false)
		cancel()
		if err == nil && resp != nil {
			cu = resp
			m.logf(lt, "健康校验通过！版本 %s，管理接口耗时 %dms", resp.CurrentVersion, lat)
			break
		}
		lastErr = err
		m.logf(lt, "等待管理口响应 (%d/10): %v", attempt, err)
	}
	if cu == nil {
		m.logf(lt, "警告: 容器已启动但无法从主控直接访问 %s:%d (%v)，请检查云安全组是否放行端口 %d / %d / %d", req.Host, req.WebPort, lastErr, req.WebPort, req.BridgePort, req.TLSBridgePort)
	}

	// Create or update node record
	var nodeID int64
	if existing, err := m.st.FindNodeByHostPort(node.Host, node.WebPort); err == nil && existing != nil {
		node.ID = existing.ID
		_ = m.st.UpdateNode(node, true, req.SaveSSHSecret)
		nodeID = existing.ID
		m.logf(lt, "检测到同 IP:端口 节点 (#%d)，已更新配置", nodeID)
	} else {
		id, err := m.st.CreateNode(node)
		if err != nil {
			m.finish(lt, false, "保存节点到数据库失败: "+err.Error(), nil)
			return
		}
		nodeID = id
		m.logf(lt, "已自动纳管节点 #%d (%s)", nodeID, node.Name)
	}

	lt.mu.Lock()
	lt.task.NodeID = nodeID
	lt.mu.Unlock()

	_, _ = m.collector.PollNodeByID(context.Background(), nodeID)

	_ = m.st.AddEvent(model.Event{
		NodeID:   nodeID,
		NodeName: node.Name,
		Level:    "success",
		Category: "deploy",
		Title:    fmt.Sprintf("快速安装 NPS 成功: %s", node.Name),
		Detail:   fmt.Sprintf("IP=%s Web=%d Bridge=%d TLS=%d Image=%s", node.Host, node.WebPort, node.BridgePort, node.TLSBridgePort, node.Image),
	})

	result := map[string]any{
		"node_id":         nodeID,
		"name":            node.Name,
		"host":            node.Host,
		"web_url":         fmt.Sprintf("http://%s:%d", node.Host, node.WebPort),
		"web_username":    req.WebUsername,
		"web_password":    req.WebPassword,
		"auth_key":        req.AuthKey,
		"bridge_port":     req.BridgePort,
		"tls_bridge_port": req.TLSBridgePort,
		"version":         "",
		"reachable":       cu != nil,
	}
	if cu != nil {
		result["version"] = cu.CurrentVersion
	}
	msg := "NPS 服务端安装完成并已纳管"
	if cu == nil {
		msg = "NPS 容器已安装启动，但公网管理口暂不可达（请检查防火墙/安全组）"
	}
	m.finish(lt, true, msg, result)
}

// DiscoverViaSSH inspects an existing NPS server via SSH and reads its nps.conf automatically.
func (m *Manager) DiscoverViaSSH(req model.ImportRequest) (*model.Node, error) {
	secret := req.SSHPassword
	if req.SSHAuthType == "key" {
		secret = req.SSHPrivateKey
	}
	cli, err := dialSSH(req.Host, req.SSHPort, req.SSHUser, req.SSHAuthType, secret)
	if err != nil {
		return nil, fmt.Errorf("SSH 连接失败: %w", err)
	}
	defer cli.Close()

	composeDir := strings.TrimSpace(req.ComposeDir)
	findScript := fmt.Sprintf(`
DIR=%s
if [ -n "$DIR" ] && [ -f "$DIR/conf/nps.conf" ]; then
  CONF="$DIR/conf/nps.conf"
else
  CONF=$(find /www/dk_project/dk_app/nps /opt /root /etc -maxdepth 4 -name nps.conf 2>/dev/null | head -1)
fi
if [ -z "$CONF" ]; then
  echo "NOT_FOUND"
  exit 0
fi
DIR=$(dirname "$(dirname "$CONF")")
echo "FOUND_DIR=$DIR"
IMG=$(grep -E '^[[:space:]]*image:' "$DIR/docker-compose.yml" 2>/dev/null | head -1 | sed -E 's/^[[:space:]]*image:[[:space:]]*//' | tr -d '"' | tr -d "'" || true)
echo "FOUND_IMG=$IMG"
grep -E '^[[:space:]]*(web_port|web_base_url|web_open_ssl|auth_key|bridge_port|tls_bridge_port)[[:space:]]*=' "$CONF" 2>/dev/null | tr -d '\r' || true
`, shellSingleQuote(composeDir))

	out, err := runSSH(cli, findScript)
	if err != nil {
		return nil, fmt.Errorf("读取远端配置失败: %w", err)
	}
	if strings.Contains(out, "NOT_FOUND") {
		return nil, errors.New("未在目标机器自动找到 nps.conf，请手动填写 Compose 目录或切换 API 模式导入")
	}

	kv := make(map[string]string)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if idx := strings.IndexByte(line, '='); idx > 0 {
			k := strings.TrimSpace(line[:idx])
			v := strings.TrimSpace(line[idx+1:])
			kv[k] = v
		}
	}
	webPort, _ := strconv.Atoi(kv["web_port"])
	if webPort <= 0 {
		webPort = req.WebPort
	}
	if webPort <= 0 {
		webPort = 2628
	}
	bridgePort, _ := strconv.Atoi(kv["bridge_port"])
	tlsPort, _ := strconv.Atoi(kv["tls_bridge_port"])
	useTLS := strings.EqualFold(kv["web_open_ssl"], "true")

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "NPS-" + req.Host
	}
	node := &model.Node{
		Name:          name,
		GroupName:     req.GroupName,
		Host:          req.Host,
		WebPort:       webPort,
		WebBaseURL:    kv["web_base_url"],
		UseTLS:        useTLS,
		AuthKey:       kv["auth_key"],
		BridgePort:    bridgePort,
		TLSBridgePort: tlsPort,
		SSHPort:       req.SSHPort,
		SSHUser:       req.SSHUser,
		ComposeDir:    kv["FOUND_DIR"],
		Image:         kv["FOUND_IMG"],
		ProbeURL:      req.ProbeURL,
	}
	if req.SaveSSHSecret {
		node.SSHAuthType = req.SSHAuthType
		node.SSHSecret = secret
	} else {
		node.SSHAuthType = "none"
	}
	return node, nil
}

// StartNodeAction upgrades or restarts an existing node via SSH docker compose.
func (m *Manager) StartNodeAction(nodeID int64, action string) (*model.Task, error) {
	node, err := m.st.GetNode(nodeID)
	if err != nil {
		return nil, err
	}
	if node.SSHAuthType == "none" || node.SSHSecret == "" {
		return nil, errors.New("该节点未保存 SSH 凭据，请先编辑节点填写 SSH 密码或私钥")
	}
	steps := 3
	if action == "upgrade" {
		steps = 4
	}
	lt := m.newLiveTask(action, node.Name, node.Host, node.ID, steps)
	go m.execNodeAction(lt, node, action)
	cp := *lt.task
	return &cp, nil
}

func (m *Manager) execNodeAction(lt *liveTask, node *model.Node, action string) {
	m.step(lt, 1, fmt.Sprintf("SSH 连接节点 %s (%s)", node.Name, node.Host))
	cli, err := dialSSH(node.Host, node.SSHPort, node.SSHUser, node.SSHAuthType, node.SSHSecret)
	if err != nil {
		m.logf(lt, "SSH 连接失败: %v", err)
		m.finish(lt, false, "SSH 连接失败: "+err.Error(), nil)
		return
	}
	defer cli.Close()

	dirQ := shellSingleQuote(node.ComposeDir)
	stepIdx := 2
	if action == "upgrade" {
		m.step(lt, stepIdx, "拉取最新 NPS 镜像")
		stepIdx++
		pullCmd := fmt.Sprintf(`set -e; cd %s; if docker compose version >/dev/null 2>&1; then docker compose pull; else docker-compose pull; fi`, dirQ)
		if err := runSSHStream(cli, pullCmd, func(line string) { m.logf(lt, "%s", line) }); err != nil {
			m.logf(lt, "镜像拉取失败: %v", err)
			m.finish(lt, false, "镜像拉取失败: "+err.Error(), nil)
			return
		}
	}

	actionLabel := "强制重建容器 (保持 host 网络)"
	cmdBody := `docker compose up -d --force-recreate`
	if action == "restart" {
		actionLabel = "重启 NPS 容器"
		cmdBody = `docker compose restart`
	}
	m.step(lt, stepIdx, actionLabel)
	stepIdx++
	runCmd := fmt.Sprintf(`set -e; cd %s; if docker compose version >/dev/null 2>&1; then %s; else %s; fi`,
		dirQ, cmdBody, strings.ReplaceAll(cmdBody, "docker compose", "docker-compose"))
	if err := runSSHStream(cli, runCmd, func(line string) { m.logf(lt, "%s", line) }); err != nil {
		m.logf(lt, "容器操作失败: %v", err)
		m.finish(lt, false, "容器操作失败: "+err.Error(), nil)
		return
	}

	m.step(lt, stepIdx, "等待服务恢复并校验版本")
	time.Sleep(3 * time.Second)
	updated, _ := m.collector.PollNodeByID(context.Background(), node.ID)
	if updated != nil && updated.Online {
		m.logf(lt, "节点已恢复在线！当前版本 %s，管理接口耗时 %dms", updated.Version, updated.APILatencyMs)
		if updated.ProbeURL != "" {
			m.logf(lt, "入口探活: HTTP %d / TTFB %dms", updated.ProbeStatus, updated.ProbeTTFBMs)
		}
		_ = m.st.AddEvent(model.Event{
			NodeID:   node.ID,
			NodeName: node.Name,
			Level:    "success",
			Category: "upgrade",
			Title:    fmt.Sprintf("节点 %s %s成功", node.Name, map[string]string{"upgrade": "升级", "restart": "重启"}[action]),
			Detail:   fmt.Sprintf("版本=%s HTTP探活=%d (%dms)", updated.Version, updated.ProbeStatus, updated.ProbeTTFBMs),
		})
		m.finish(lt, true, fmt.Sprintf("操作完成，当前版本 %s", updated.Version), map[string]any{"version": updated.Version})
		return
	}
	m.finish(lt, false, "容器已操作，但节点尚未恢复连通，请查看日志排查", nil)
}

// StartRollingUpgrade upgrades multiple nodes sequentially with health verification between nodes.
func (m *Manager) StartRollingUpgrade(nodeIDs []int64) (*model.Task, error) {
	if len(nodeIDs) == 0 {
		all, err := m.st.ListNodes()
		if err != nil {
			return nil, err
		}
		for _, n := range all {
			if n.HasSSHSecret {
				nodeIDs = append(nodeIDs, n.ID)
			}
		}
	}
	if len(nodeIDs) == 0 {
		return nil, errors.New("没有配置 SSH 凭据的可升级节点")
	}
	lt := m.newLiveTask("rolling_upgrade", fmt.Sprintf("全网滚动升级 (%d台)", len(nodeIDs)), "multi-node", 0, len(nodeIDs))
	go func() {
		succeeded := 0
		for i, id := range nodeIDs {
			node, err := m.st.GetNode(id)
			if err != nil {
				m.logf(lt, "跳过未知节点 #%d", id)
				continue
			}
			m.step(lt, i+1, fmt.Sprintf("滚动升级 %s (%s)", node.Name, node.Host))
			if !node.HasSSHSecret {
				m.logf(lt, "节点 %s 未保存 SSH 凭据，跳过", node.Name)
				continue
			}
			cli, err := dialSSH(node.Host, node.SSHPort, node.SSHUser, node.SSHAuthType, node.SSHSecret)
			if err != nil {
				m.logf(lt, "节点 %s SSH 失败: %v，停止后续灰度", node.Name, err)
				m.finish(lt, false, fmt.Sprintf("节点 %s 升级失败，已中断滚动升级", node.Name), nil)
				return
			}
			dirQ := shellSingleQuote(node.ComposeDir)
			cmd := fmt.Sprintf(`set -e; cd %s; docker compose pull && docker compose up -d --force-recreate`, dirQ)
			runErr := runSSHStream(cli, cmd, func(line string) { m.logf(lt, "[%s] %s", node.Name, line) })
			_ = cli.Close()
			if runErr != nil {
				m.logf(lt, "节点 %s 升级命令报错: %v，停止后续滚动", node.Name, runErr)
				m.finish(lt, false, fmt.Sprintf("节点 %s 升级失败，已中断滚动升级", node.Name), nil)
				return
			}
			m.logf(lt, "[%s] 等待 5 秒进行健康校验...", node.Name)
			time.Sleep(5 * time.Second)
			updated, _ := m.collector.PollNodeByID(context.Background(), node.ID)
			if updated == nil || !updated.Online {
				m.logf(lt, "[%s] 健康检查未通过，停止后续滚动升级！", node.Name)
				m.finish(lt, false, fmt.Sprintf("节点 %s 升级后健康检查失败，已熔断", node.Name), nil)
				return
			}
			m.logf(lt, "[%s] 校验通过！版本=%s 延迟=%dms", node.Name, updated.Version, updated.APILatencyMs)
			succeeded++
		}
		_ = m.st.AddEvent(model.Event{
			Level:    "success",
			Category: "upgrade",
			Title:    fmt.Sprintf("全网滚动升级完成 (%d/%d)", succeeded, len(nodeIDs)),
			Detail:   "所有选中节点均通过健康检查",
		})
		m.finish(lt, true, fmt.Sprintf("滚动升级完成 (%d/%d 台成功)", succeeded, len(nodeIDs)), map[string]any{"succeeded": succeeded})
	}()
	cp := *lt.task
	return &cp, nil
}

// FetchNodeLogs reads the last N lines of the NPS container log via SSH.
func (m *Manager) FetchNodeLogs(nodeID int64, tailLines int) (string, error) {
	node, err := m.st.GetNode(nodeID)
	if err != nil {
		return "", err
	}
	if node.SSHAuthType == "none" || node.SSHSecret == "" {
		return "", errors.New("该节点未配置 SSH 凭据，无法拉取容器日志")
	}
	if tailLines <= 0 || tailLines > 1000 {
		tailLines = 200
	}
	cli, err := dialSSH(node.Host, node.SSHPort, node.SSHUser, node.SSHAuthType, node.SSHSecret)
	if err != nil {
		return "", err
	}
	defer cli.Close()
	cmd := fmt.Sprintf(`cd %s && (docker compose logs --tail=%d --no-color 2>&1 || docker logs --tail=%d $(docker ps -q --filter name=nps | head -1) 2>&1)`,
		shellSingleQuote(node.ComposeDir), tailLines, tailLines)
	out, err := runSSH(cli, cmd)
	if err != nil && strings.TrimSpace(out) == "" {
		return "", err
	}
	return stripANSI(out), nil
}
