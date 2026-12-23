package model

// Node represents a managed NPS server node.
type Node struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	GroupName     string `json:"group_name"`
	Host          string `json:"host"`
	WebPort       int    `json:"web_port"`
	WebBaseURL    string `json:"web_base_url"`
	UseTLS        bool   `json:"use_tls"`
	AuthKey       string `json:"-"` // encrypted in DB, never returned in list JSON
	HasAuthKey    bool   `json:"has_auth_key"`
	BridgePort    int    `json:"bridge_port"`
	TLSBridgePort int    `json:"tls_bridge_port"`

	// Optional SSH management info
	SSHPort       int    `json:"ssh_port"`
	SSHUser       string `json:"ssh_user"`
	SSHAuthType   string `json:"ssh_auth_type"` // "none" | "password" | "key"
	SSHSecret     string `json:"-"`             // encrypted password or private key
	HasSSHSecret  bool   `json:"has_ssh_secret"`
	ComposeDir    string `json:"compose_dir"`
	Image         string `json:"image"`

	// Optional entry HTTP/HTTPS probe
	ProbeURL      string `json:"probe_url"`

	// Live cached snapshot (populated by collector)
	Online         bool    `json:"online"`
	LastError      string  `json:"last_error"`
	Version        string  `json:"version"`
	LatestVersion  string  `json:"latest_version"`
	HasUpdate      bool    `json:"has_update"`
	CPU            float64 `json:"cpu"`
	Mem            float64 `json:"mem"`
	Swap           float64 `json:"swap"`
	Load1          float64 `json:"load1"`
	Load5          float64 `json:"load5"`
	Load15         float64 `json:"load15"`
	TCP            int64   `json:"tcp"`
	UDP            int64   `json:"udp"`
	IOSend         float64 `json:"io_send"`
	IORecv         float64 `json:"io_recv"`
	ClientsTotal   int     `json:"clients_total"`
	ClientsOnline  int     `json:"clients_online"`
	ActiveConns    int64   `json:"active_conns"`
	TodayTrafficIn int64   `json:"today_traffic_in"`
	TodayTrafficOut int64  `json:"today_traffic_out"`
	TotalFlowIn    int64   `json:"total_flow_in"`
	TotalFlowOut   int64   `json:"total_flow_out"`
	APILatencyMs   int64   `json:"api_latency_ms"`
	ProbeStatus    int     `json:"probe_status"`
	ProbeTTFBMs    int64   `json:"probe_ttfb_ms"`
	ProbeError     string  `json:"probe_error"`
	LastSeenAt     int64   `json:"last_seen_at"`
	CreatedAt      int64   `json:"created_at"`
	UpdatedAt      int64   `json:"updated_at"`

	// Recent sparkline points (filled on list/overview responses)
	Sparkline []float64 `json:"sparkline,omitempty"`
}

// NodeSample is a persisted monitoring snapshot stored in SQLite.
type NodeSample struct {
	ID            int64   `json:"id,omitempty"`
	NodeID        int64   `json:"node_id"`
	TS            int64   `json:"ts"`
	Online        bool    `json:"online"`
	CPU           float64 `json:"cpu"`
	Mem           float64 `json:"mem"`
	Load1         float64 `json:"load1"`
	TCP           int64   `json:"tcp"`
	ActiveConns   int64   `json:"active_conns"`
	IOSend        float64 `json:"io_send"`
	IORecv        float64 `json:"io_recv"`
	ClientsOnline int     `json:"clients_online"`
	FlowIn        int64   `json:"flow_in"`
	FlowOut       int64   `json:"flow_out"`
	ProbeStatus   int     `json:"probe_status"`
	ProbeTTFBMs   int64   `json:"probe_ttfb_ms"`
}

// RemoteClient represents an NPC client running on a managed NPS node.
type RemoteClient struct {
	NodeID         int64  `json:"node_id"`
	NodeName       string `json:"node_name"`
	NodeHost       string `json:"node_host"`
	ClientID       int    `json:"client_id"`
	Remark         string `json:"remark"`
	Version        string `json:"version"`
	VerifyKey      string `json:"verify_key"`
	Addr           string `json:"addr"`
	LocalAddr      string `json:"local_addr"`
	Status         bool   `json:"status"`
	IsConnect      bool   `json:"is_connect"`
	NowConn        int    `json:"now_conn"`
	MaxConn        int    `json:"max_conn"`
	NowRate        int64  `json:"now_rate"`
	InletFlow      int64  `json:"inlet_flow"`
	ExportFlow     int64  `json:"export_flow"`
	Outdated       bool   `json:"outdated"`
	LastOnlineTime string `json:"last_online_time"`
}

// Task represents an async SSH install / upgrade / restart / rolling-upgrade job.
type Task struct {
	ID          string `json:"id"`
	Type        string `json:"type"`   // "install" | "upgrade" | "restart" | "rolling_upgrade" | "discover"
	Status      string `json:"status"` // "running" | "success" | "failed"
	NodeID      int64  `json:"node_id"`
	NodeName    string `json:"node_name"`
	TargetHost  string `json:"target_host"`
	CurrentStep int    `json:"current_step"`
	TotalSteps  int    `json:"total_steps"`
	StepTitle   string `json:"step_title"`
	Message     string `json:"message"`
	ResultJSON  string `json:"result_json,omitempty"`
	Logs        string `json:"logs,omitempty"`
	StartedAt   int64  `json:"started_at"`
	FinishedAt  int64  `json:"finished_at"`
}

// Event represents an alert or audit event.
type Event struct {
	ID        int64  `json:"id"`
	NodeID    int64  `json:"node_id"`
	NodeName  string `json:"node_name"`
	Level     string `json:"level"`    // "info" | "warning" | "error" | "success"
	Category  string `json:"category"` // "alert" | "deploy" | "upgrade" | "audit"
	Title     string `json:"title"`
	Detail    string `json:"detail"`
	CreatedAt int64  `json:"created_at"`
}

// Settings holds global NPS Center settings.
type Settings struct {
	PollIntervalSec    int     `json:"poll_interval_sec"`
	DefaultImage       string  `json:"default_image"`
	DefaultComposeDir  string  `json:"default_compose_dir"`
	CPUAlertThreshold  float64 `json:"cpu_alert_threshold"`
	MemAlertThreshold  float64 `json:"mem_alert_threshold"`
	TTFBAlertMs        int64   `json:"ttfb_alert_ms"`
	WebhookURL         string  `json:"webhook_url"`
	WebhookEnabled     bool    `json:"webhook_enabled"`
	RetentionDays      int     `json:"retention_days"`
}

// InstallRequest is submitted from the Quick Deploy drawer.
type InstallRequest struct {
	Name          string `json:"name"`
	GroupName     string `json:"group_name"`
	Host          string `json:"host"`
	SSHPort       int    `json:"ssh_port"`
	SSHUser       string `json:"ssh_user"`
	SSHAuthType   string `json:"ssh_auth_type"` // "password" | "key"
	SSHPassword   string `json:"ssh_password"`
	SSHPrivateKey string `json:"ssh_private_key"`
	SaveSSHSecret bool   `json:"save_ssh_secret"`

	Image          string `json:"image"`
	ComposeDir     string `json:"compose_dir"`
	WebPort        int    `json:"web_port"`
	BridgePort     int    `json:"bridge_port"`
	TLSBridgePort  int    `json:"tls_bridge_port"`
	HTTPProxyPort  string `json:"http_proxy_port"`
	HTTPSProxyPort string `json:"https_proxy_port"`
	WebUsername    string `json:"web_username"`
	WebPassword    string `json:"web_password"`
	AuthKey        string `json:"auth_key"`
	ProbeURL       string `json:"probe_url"`
}

// ImportRequest imports an existing NPS node via API or SSH discovery.
type ImportRequest struct {
	Mode          string `json:"mode"` // "api" | "ssh"
	Name          string `json:"name"`
	GroupName     string `json:"group_name"`
	Host          string `json:"host"`
	WebPort       int    `json:"web_port"`
	WebBaseURL    string `json:"web_base_url"`
	UseTLS        bool   `json:"use_tls"`
	AuthKey       string `json:"auth_key"`
	BridgePort    int    `json:"bridge_port"`
	TLSBridgePort int    `json:"tls_bridge_port"`
	ProbeURL      string `json:"probe_url"`

	SSHPort       int    `json:"ssh_port"`
	SSHUser       string `json:"ssh_user"`
	SSHAuthType   string `json:"ssh_auth_type"`
	SSHPassword   string `json:"ssh_password"`
	SSHPrivateKey string `json:"ssh_private_key"`
	SaveSSHSecret bool   `json:"save_ssh_secret"`
	ComposeDir    string `json:"compose_dir"`
}

// NPSMetricsPoint mirrors NPS /index/metrics point format.
type NPSMetricsPoint struct {
	T      int64   `json:"t"`
	Label  string  `json:"label"`
	CPU    float64 `json:"cpu"`
	Mem    float64 `json:"mem"`
	Swap   float64 `json:"swap"`
	Load1  float64 `json:"l1"`
	Load5  float64 `json:"l5"`
	Load15 float64 `json:"l15"`
	TCP    float64 `json:"tcp"`
	UDP    float64 `json:"udp"`
	IOSend float64 `json:"io_send"`
	IORecv float64 `json:"io_recv"`
}

// NPSMetricsSummary mirrors NPS /index/metrics summary format.
type NPSMetricsSummary struct {
	Samples    int     `json:"samples"`
	CPUAvg     float64 `json:"cpu_avg"`
	CPUMax     float64 `json:"cpu_max"`
	MemAvg     float64 `json:"mem_avg"`
	MemMax     float64 `json:"mem_max"`
	SwapAvg    float64 `json:"swap_avg"`
	Load1Avg   float64 `json:"load1_avg"`
	Load1Max   float64 `json:"load1_max"`
	TCPAvg     float64 `json:"tcp_avg"`
	TCPMax     float64 `json:"tcp_max"`
	UDPAvg     float64 `json:"udp_avg"`
	UDPMax     float64 `json:"udp_max"`
	IOSendAvg  float64 `json:"io_send_avg"`
	IOSendMax  float64 `json:"io_send_max"`
	IORecvAvg  float64 `json:"io_recv_avg"`
	IORecvMax  float64 `json:"io_recv_max"`
	TrafficIn  int64   `json:"traffic_in"`
	TrafficOut int64   `json:"traffic_out"`
}

// NPSMetricsResponse mirrors NPS /index/metrics payload.
type NPSMetricsResponse struct {
	Status        int               `json:"status"`
	Msg           string            `json:"msg,omitempty"`
	Range         string            `json:"range"`
	TimeZone      string            `json:"timezone"`
	StartAt       int64             `json:"start_at"`
	EndAt         int64             `json:"end_at"`
	DataSince     int64             `json:"data_since"`
	BucketSeconds int64             `json:"bucket_seconds"`
	Points        []NPSMetricsPoint `json:"points"`
	Summary       NPSMetricsSummary `json:"summary"`
	Current       NPSMetricsPoint   `json:"current"`
}
