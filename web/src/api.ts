export interface NodeItem {
  id: number
  name: string
  group_name: string
  host: string
  web_port: number
  web_base_url: string
  use_tls: boolean
  has_auth_key: boolean
  bridge_port: number
  tls_bridge_port: number
  ssh_port: number
  ssh_user: string
  ssh_auth_type: string
  has_ssh_secret: boolean
  compose_dir: string
  image: string
  probe_url: string
  online: boolean
  last_error: string
  version: string
  latest_version: string
  has_update: boolean
  cpu: number
  mem: number
  swap: number
  load1: number
  load5: number
  load15: number
  tcp: number
  udp: number
  io_send: number
  io_recv: number
  clients_total: number
  clients_online: number
  active_conns: number
  today_traffic_in: number
  today_traffic_out: number
  total_flow_in: number
  total_flow_out: number
  api_latency_ms: number
  probe_status: number
  probe_ttfb_ms: number
  probe_error: string
  last_seen_at: number
  sparkline?: number[]
}

export interface RemoteClient {
  node_id: number
  node_name: string
  node_host: string
  client_id: number
  remark: string
  version: string
  verify_key: string
  addr: string
  local_addr: string
  status: boolean
  is_connect: boolean
  now_conn: number
  max_conn: number
  now_rate: number
  inlet_flow: number
  export_flow: number
  outdated: boolean
  last_online_time: string
}

export interface TaskItem {
  id: string
  type: string
  status: string
  node_id: number
  node_name: string
  target_host: string
  current_step: number
  total_steps: number
  step_title: string
  message: string
  result_json?: string
  logs?: string
  started_at: number
  finished_at: number
}

export interface EventItem {
  id: number
  node_id: number
  node_name: string
  level: string
  category: string
  title: string
  detail: string
  created_at: number
}

export interface SettingsItem {
  poll_interval_sec: number
  default_image: string
  default_compose_dir: string
  cpu_alert_threshold: number
  mem_alert_threshold: number
  ttfb_alert_ms: number
  webhook_url: string
  webhook_enabled: boolean
  retention_days: number
}

export interface OverviewResponse {
  version: string
  latest_version: string
  summary: {
    nodes_total: number
    nodes_online: number
    nodes_outdated: number
    clients_total: number
    clients_online: number
    active_conns: number
    bandwidth_in: number
    bandwidth_out: number
    today_flow_in: number
    today_flow_out: number
    total_flow_in: number
    total_flow_out: number
  }
  nodes: NodeItem[]
  recent_events: EventItem[]
}

export interface CompareResponse {
  range: string
  metric: string
  bucket_seconds: number
  labels: string[]
  series: { node_id: number; node_name: string; host: string; values: number[] }[]
  total_traffic_in: number
  total_traffic_out: number
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
    ...init,
  })
  const data = await res.json().catch(() => ({}))
  if (res.status === 401) {
    window.dispatchEvent(new CustomEvent('nps-unauthorized'))
    throw new Error(data.error || '登录已失效')
  }
  if (!res.ok) {
    throw new Error(data.error || `请求失败 (HTTP ${res.status})`)
  }
  return data as T
}

export const api = {
  login: (username: string, password: string) =>
    request<{ ok: boolean; username: string; version: string }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  logout: () => request('/api/auth/logout', { method: 'POST' }),
  me: () => request<{ username: string; version: string }>('/api/auth/me'),
  changePassword: (old_password: string, new_password: string) =>
    request('/api/auth/password', { method: 'POST', body: JSON.stringify({ old_password, new_password }) }),

  overview: () => request<OverviewResponse>('/api/overview'),
  compare: (range: string, metric: string) =>
    request<CompareResponse>(`/api/monitor/compare?range=${encodeURIComponent(range)}&metric=${encodeURIComponent(metric)}`),
  pollNow: () => request('/api/monitor/poll', { method: 'POST' }),

  listNodes: () => request<{ nodes: NodeItem[] }>('/api/nodes'),
  getNode: (id: number) => request<{ node: NodeItem }>(`/api/nodes/${id}`),
  importNode: (payload: Record<string, any>) =>
    request<{ ok: boolean; node: NodeItem }>('/api/nodes/import', { method: 'POST', body: JSON.stringify(payload) }),
  installNode: (payload: Record<string, any>) =>
    request<{ ok: boolean; task: TaskItem }>('/api/nodes/install', { method: 'POST', body: JSON.stringify(payload) }),
  updateNode: (id: number, payload: Record<string, any>) =>
    request<{ ok: boolean; node: NodeItem }>(`/api/nodes/${id}`, { method: 'PUT', body: JSON.stringify(payload) }),
  deleteNode: (id: number) => request(`/api/nodes/${id}`, { method: 'DELETE' }),
  pollNode: (id: number) => request<{ ok: boolean; node: NodeItem }>(`/api/nodes/${id}/poll`, { method: 'POST' }),
  nodeMetrics: (id: number, range: string) => request<any>(`/api/nodes/${id}/metrics?range=${encodeURIComponent(range)}`),
  nodeClients: (id: number) => request<{ clients: RemoteClient[]; stale?: boolean }>(`/api/nodes/${id}/clients`),
  nodeLogs: (id: number, tail = 200) => request<{ logs: string }>(`/api/nodes/${id}/logs?tail=${tail}`),
  upgradeNode: (id: number) => request<{ ok: boolean; task: TaskItem }>(`/api/nodes/${id}/upgrade`, { method: 'POST' }),
  restartNode: (id: number) => request<{ ok: boolean; task: TaskItem }>(`/api/nodes/${id}/restart`, { method: 'POST' }),
  pushNPCUpdate: (id: number, client_id: number, version = '') =>
    request<any>(`/api/nodes/${id}/npc-update`, { method: 'POST', body: JSON.stringify({ client_id, version }) }),

  allClients: () => request<{ clients: RemoteClient[] }>('/api/clients'),
  rollingUpgrade: (node_ids: number[]) =>
    request<{ ok: boolean; task: TaskItem }>('/api/updates/rolling', { method: 'POST', body: JSON.stringify({ node_ids }) }),

  listTasks: () => request<{ tasks: TaskItem[] }>('/api/tasks'),
  getTask: (id: string) => request<{ task: TaskItem }>(`/api/tasks/${id}`),
  listEvents: (category = 'all') => request<{ events: EventItem[] }>(`/api/events?category=${encodeURIComponent(category)}`),

  getSettings: () => request<{ settings: SettingsItem }>('/api/settings'),
  saveSettings: (settings: SettingsItem) =>
    request<{ ok: boolean; settings: SettingsItem }>('/api/settings', { method: 'PUT', body: JSON.stringify(settings) }),
  testWebhook: (webhook_url: string) =>
    request<{ ok: boolean; http_status: number }>('/api/settings/test-webhook', { method: 'POST', body: JSON.stringify({ webhook_url }) }),
}

export function fmtBytes(bytes: number): string {
  const n = Number(bytes) || 0
  if (Math.abs(n) < 1024) return `${n.toFixed(0)} B`
  const units = ['KB', 'MB', 'GB', 'TB']
  let v = n
  let i = -1
  do {
    v /= 1024
    i++
  } while (Math.abs(v) >= 1024 && i < units.length - 1)
  return `${v.toFixed(v >= 100 ? 1 : 2)} ${units[i]}`
}

export function fmtRate(bytesPerSec: number): string {
  return `${fmtBytes(bytesPerSec)}/s`
}

export function fmtDateTime(unixSec: number): string {
  if (!unixSec) return '--'
  const d = new Date(unixSec * 1000)
  const p = (x: number) => (x < 10 ? `0${x}` : `${x}`)
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

export function fmtRelative(unixSec: number): string {
  if (!unixSec) return '从未上报'
  const diff = Math.max(0, Math.floor(Date.now() / 1000) - unixSec)
  if (diff < 60) return `${diff}秒前`
  if (diff < 3600) return `${Math.floor(diff / 60)}分钟前`
  if (diff < 86400) return `${Math.floor(diff / 3600)}小时前`
  return `${Math.floor(diff / 86400)}天前`
}

export function nodePanelUrl(n: NodeItem): string {
  const proto = n.use_tls ? 'https' : 'http'
  const base = n.web_base_url ? (n.web_base_url.startsWith('/') ? n.web_base_url : '/' + n.web_base_url) : ''
  return `${proto}://${n.host}:${n.web_port}${base}`
}
