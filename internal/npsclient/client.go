package npsclient

import (
	"context"
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"nps-center/internal/model"
)

type Client struct {
	httpClient *http.Client
}

func New() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 12 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     60 * time.Second,
			},
		},
	}
}

func BaseURL(n *model.Node) string {
	scheme := "http"
	if n.UseTLS {
		scheme = "https"
	}
	base := strings.TrimRight(strings.TrimSpace(n.WebBaseURL), "/")
	if base != "" && !strings.HasPrefix(base, "/") {
		base = "/" + base
	}
	return fmt.Sprintf("%s://%s:%d%s", scheme, n.Host, n.WebPort, base)
}

func authParams(authKey string) url.Values {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sum := md5.Sum([]byte(authKey + ts))
	q := url.Values{}
	q.Set("auth_key", hex.EncodeToString(sum[:]))
	q.Set("timestamp", ts)
	return q
}

type CheckUpdateResp struct {
	Status         int    `json:"status"`
	Msg            string `json:"msg"`
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	HasUpdate      bool   `json:"has_update"`
	ReleaseURL     string `json:"release_url"`
	Repo           string `json:"repo"`
}

func (c *Client) CheckUpdate(ctx context.Context, n *model.Node, refresh bool) (*CheckUpdateResp, int64, error) {
	q := authParams(n.AuthKey)
	if refresh {
		q.Set("refresh", "1")
	}
	u := BaseURL(n) + "/index/checkupdate?" + q.Encode()
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "NPS-Center/1.0")
	resp, err := c.httpClient.Do(req)
	lat := time.Since(start).Milliseconds()
	if err != nil {
		return nil, lat, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, lat, err
	}
	if resp.StatusCode != 200 {
		return nil, lat, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var out CheckUpdateResp
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, lat, fmt.Errorf("invalid checkupdate json: %w", err)
	}
	return &out, lat, nil
}

func (c *Client) GetMetrics(ctx context.Context, n *model.Node, rangeKey string) (*model.NPSMetricsResponse, error) {
	if rangeKey == "" {
		rangeKey = "today"
	}
	q := authParams(n.AuthKey)
	q.Set("range", rangeKey)
	u := BaseURL(n) + "/index/metrics?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NPS-Center/1.0")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var out model.NPSMetricsResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("invalid metrics json: %w", err)
	}
	return &out, nil
}

type npsClientRow struct {
	ID             int    `json:"Id"`
	VerifyKey      string `json:"VerifyKey"`
	Addr           string `json:"Addr"`
	LocalAddr      string `json:"LocalAddr"`
	Remark         string `json:"Remark"`
	Status         bool   `json:"Status"`
	IsConnect      bool   `json:"IsConnect"`
	MaxConn        int    `json:"MaxConn"`
	NowConn        int    `json:"NowConn"`
	Version        string `json:"Version"`
	LastOnlineTime string `json:"LastOnlineTime"`
	Rate           *struct {
		NowRate int64 `json:"NowRate"`
	} `json:"Rate"`
	Flow *struct {
		InletFlow  int64 `json:"InletFlow"`
		ExportFlow int64 `json:"ExportFlow"`
	} `json:"Flow"`
}

type npsClientListResp struct {
	Total int            `json:"total"`
	Rows  []npsClientRow `json:"rows"`
}

func (c *Client) ListClients(ctx context.Context, n *model.Node) ([]model.RemoteClient, error) {
	q := authParams(n.AuthKey)
	u := BaseURL(n) + "/client/list?" + q.Encode()
	form := url.Values{}
	form.Set("offset", "0")
	form.Set("limit", "500")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "NPS-Center/1.0")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var raw npsClientListResp
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid client list json: %w", err)
	}
	out := make([]model.RemoteClient, 0, len(raw.Rows))
	for _, r := range raw.Rows {
		rc := model.RemoteClient{
			NodeID:         n.ID,
			NodeName:       n.Name,
			NodeHost:       n.Host,
			ClientID:       r.ID,
			Remark:         r.Remark,
			Version:        r.Version,
			VerifyKey:      r.VerifyKey,
			Addr:           r.Addr,
			LocalAddr:      r.LocalAddr,
			Status:         r.Status,
			IsConnect:      r.IsConnect,
			NowConn:        r.NowConn,
			MaxConn:        r.MaxConn,
			LastOnlineTime: r.LastOnlineTime,
		}
		if r.Rate != nil {
			rc.NowRate = r.Rate.NowRate
		}
		if r.Flow != nil {
			rc.InletFlow = r.Flow.InletFlow
			rc.ExportFlow = r.Flow.ExportFlow
		}
		out = append(out, rc)
	}
	return out, nil
}

func (c *Client) GetNPCUpdateStatus(ctx context.Context, n *model.Node) (map[string]any, error) {
	q := authParams(n.AuthKey)
	u := BaseURL(n) + "/index/npcupdatestatus?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "NPS-Center/1.0")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) PushNPCUpdate(ctx context.Context, n *model.Node, clientID int, targetVersion string) (map[string]any, error) {
	q := authParams(n.AuthKey)
	u := BaseURL(n) + "/index/npcupdate?" + q.Encode()
	form := url.Values{}
	form.Set("client_id", strconv.Itoa(clientID))
	if targetVersion != "" {
		form.Set("version", targetVersion)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "NPS-Center/1.0")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ProbeEntry probes node.ProbeURL while forcing TCP resolution to node.Host (like curl --resolve).
func (c *Client) ProbeEntry(ctx context.Context, n *model.Node) (statusCode int, ttfbMs int64, err error) {
	rawURL := strings.TrimSpace(n.ProbeURL)
	if rawURL == "" {
		return 0, 0, nil
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return 0, 0, fmt.Errorf("invalid probe url")
	}
	port := parsed.Port()
	if port == "" {
		if parsed.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	targetAddr := net.JoinHostPort(n.Host, port)
	dialer := &net.Dialer{Timeout: 6 * time.Second}
	tr := &http.Transport{
		DialContext: func(dctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(dctx, network, targetAddr)
		},
		TLSClientConfig: &tls.Config{
			ServerName:         parsed.Hostname(),
			InsecureSkipVerify: true,
		},
		DisableKeepAlives: true,
	}
	defer tr.CloseIdleConnections()

	hc := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, 0, err
	}
	req.Header.Set("User-Agent", "NPS-Center-Probe/1.0")
	start := time.Now()
	resp, err := hc.Do(req)
	ttfbMs = time.Since(start).Milliseconds()
	if err != nil {
		return 0, ttfbMs, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode, ttfbMs, nil
}
