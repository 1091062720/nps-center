<template>
  <div class="space-y-6">
    <!-- Top Header -->
    <div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200/80 bg-white px-6 py-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
      <div class="flex items-center gap-3.5">
        <button @click="$emit('back')" class="flex h-9 w-9 items-center justify-center rounded-xl border border-slate-200 bg-slate-50 text-slate-600 hover:border-brand-300 hover:text-brand-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
          <ArrowLeft class="h-4 w-4" />
        </button>
        <div>
          <div class="flex items-center gap-2.5">
            <h2 class="text-lg font-bold text-slate-900 dark:text-white">{{ node.name }}</h2>
            <span class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold" :class="node.online ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300' : 'bg-rose-50 text-rose-700 dark:bg-rose-950/60 dark:text-rose-300'">
              <span class="h-1.5 w-1.5 rounded-full" :class="node.online ? 'bg-emerald-500 pulse-online' : 'bg-rose-500'"></span>
              {{ node.online ? '在线' : '离线' }}
            </span>
            <span class="rounded-lg bg-slate-100 px-2 py-0.5 font-mono text-xs text-slate-600 dark:bg-slate-800 dark:text-slate-300">v{{ node.version || '未知' }}</span>
          </div>
          <div class="mt-0.5 flex flex-wrap items-center gap-3 text-xs text-slate-500">
            <span class="font-mono">{{ node.host }}:{{ node.web_port }}</span>
            <span>· 桥接 {{ node.bridge_port || '--' }} / TLS {{ node.tls_bridge_port || '--' }}</span>
            <span v-if="node.probe_url">· 入口探活 HTTP {{ node.probe_status || '--' }} ({{ node.probe_ttfb_ms }}ms)</span>
          </div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <a :href="nodePanelUrl(node)" target="_blank" class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:border-brand-300 hover:text-brand-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200">
          <ExternalLink class="h-3.5 w-3.5" /> 打开原生后台
        </a>
        <button @click="$emit('edit', node)" class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200">
          <Pencil class="h-3.5 w-3.5" /> 编辑
        </button>
        <button @click="$emit('restart', node)" :disabled="!node.has_ssh_secret" class="inline-flex items-center gap-1.5 rounded-xl border border-amber-200 bg-amber-50 px-3.5 py-2 text-xs font-semibold text-amber-700 hover:bg-amber-100 disabled:opacity-40 dark:border-amber-900/50 dark:bg-amber-950/40 dark:text-amber-300">
          <RotateCw class="h-3.5 w-3.5" /> 重启
        </button>
        <button @click="$emit('upgrade', node)" :disabled="!node.has_ssh_secret" class="inline-flex items-center gap-1.5 rounded-xl bg-gradient-to-r from-brand-500 to-violet-500 px-3.5 py-2 text-xs font-semibold text-white shadow-sm hover:brightness-105 disabled:opacity-40">
          <ArrowUpCircle class="h-3.5 w-3.5" /> 一键升级
        </button>
      </div>
    </div>

    <!-- Tabs -->
    <div class="flex gap-1.5 rounded-xl bg-white p-1.5 shadow-card border border-slate-200/80 w-fit dark:bg-slate-900 dark:border-slate-800">
      <button v-for="t in tabs" :key="t.key" @click="activeTab = t.key"
        :class="activeTab === t.key ? 'bg-brand-500 text-white shadow-sm' : 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'"
        class="flex items-center gap-1.5 rounded-lg px-4 py-1.5 text-xs font-semibold transition">
        <component :is="t.icon" class="h-3.5 w-3.5" /> {{ t.label }}
      </button>
    </div>

    <!-- METRICS TAB -->
    <div v-if="activeTab === 'metrics'" class="space-y-5">
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200/80 bg-white px-5 py-3.5 shadow-card dark:border-slate-800 dark:bg-slate-900">
        <div class="text-xs text-slate-500 dark:text-slate-400">
          <span>节点历史资源趋势（直接读取节点持久化统计数据）</span>
          <span v-if="metrics?.summary?.samples" class="ml-2 font-semibold text-slate-700 dark:text-slate-200">· 共 {{ metrics.summary.samples }} 个原始采样</span>
        </div>
        <div class="flex items-center gap-2">
          <div class="flex rounded-xl bg-slate-100 p-1 dark:bg-slate-800">
            <button v-for="r in ranges" :key="r.key" @click="loadMetrics(r.key)"
              :class="range === r.key ? 'bg-brand-500 text-white shadow-sm' : 'text-slate-600 dark:text-slate-300'"
              class="rounded-lg px-3.5 py-1 text-xs font-semibold transition">{{ r.label }}</button>
          </div>
          <button @click="loadMetrics(range)" class="rounded-xl border border-slate-200 p-2 text-slate-500 hover:text-brand-500 dark:border-slate-700">
            <RefreshCw class="h-3.5 w-3.5" :class="loadingMetrics ? 'animate-spin' : ''" />
          </button>
        </div>
      </div>

      <!-- Summary cards -->
      <div v-if="metrics?.summary" class="grid grid-cols-2 gap-3.5 md:grid-cols-3 xl:grid-cols-6">
        <div class="rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
          <div class="text-xs text-slate-400">CPU 均值 / 峰值</div>
          <div class="mt-1.5 text-xl font-bold text-slate-900 dark:text-white">{{ metrics.summary.cpu_avg.toFixed(1) }}%</div>
          <div class="mt-0.5 text-[11px] text-brand-500">峰值 {{ metrics.summary.cpu_max.toFixed(1) }}%</div>
        </div>
        <div class="rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
          <div class="text-xs text-slate-400">内存均值 / 峰值</div>
          <div class="mt-1.5 text-xl font-bold text-slate-900 dark:text-white">{{ metrics.summary.mem_avg.toFixed(1) }}%</div>
          <div class="mt-0.5 text-[11px] text-cyan-500">峰值 {{ metrics.summary.mem_max.toFixed(1) }}%</div>
        </div>
        <div class="rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
          <div class="text-xs text-slate-400">1m 负载均值 / 峰值</div>
          <div class="mt-1.5 text-xl font-bold text-slate-900 dark:text-white">{{ metrics.summary.load1_avg.toFixed(2) }}</div>
          <div class="mt-0.5 text-[11px] text-violet-500">峰值 {{ metrics.summary.load1_max.toFixed(2) }}</div>
        </div>
        <div class="rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
          <div class="text-xs text-slate-400">TCP 连接均值 / 峰值</div>
          <div class="mt-1.5 text-xl font-bold text-slate-900 dark:text-white">{{ metrics.summary.tcp_avg.toFixed(1) }}</div>
          <div class="mt-0.5 text-[11px] text-emerald-500">峰值 {{ Math.round(metrics.summary.tcp_max) }}</div>
        </div>
        <div class="rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
          <div class="text-xs text-slate-400">峰值入站 / 出站带宽</div>
          <div class="mt-1.5 text-lg font-bold text-slate-900 dark:text-white">{{ fmtRate(metrics.summary.io_recv_max) }}</div>
          <div class="mt-0.5 text-[11px] text-amber-500">出站 {{ fmtRate(metrics.summary.io_send_max) }}</div>
        </div>
        <div class="rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
          <div class="text-xs text-slate-400">区间累计流量</div>
          <div class="mt-1.5 text-lg font-bold text-slate-900 dark:text-white">{{ fmtBytes(metrics.summary.traffic_in) }}</div>
          <div class="mt-0.5 text-[11px] text-rose-500">出站 {{ fmtBytes(metrics.summary.traffic_out) }}</div>
        </div>
      </div>

      <div v-if="metricsErr" class="rounded-2xl border border-rose-200 bg-rose-50 px-5 py-4 text-xs text-rose-600 dark:border-rose-900/50 dark:bg-rose-950/40 dark:text-rose-300">
        {{ metricsErr }}
      </div>

      <div v-else class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card dark:border-slate-800 dark:bg-slate-900">
          <div class="mb-2 flex items-center justify-between"><h4 class="text-sm font-bold">CPU & 内存使用率</h4><span class="text-[11px] text-slate-400">单位 %</span></div>
          <EChart :option="cpuMemOpt" height="250px" />
        </div>
        <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card dark:border-slate-800 dark:bg-slate-900">
          <div class="mb-2 flex items-center justify-between"><h4 class="text-sm font-bold">系统负载 & 连接数</h4><span class="text-[11px] text-slate-400">TCP / 1m 负载</span></div>
          <EChart :option="connLoadOpt" height="250px" />
        </div>
        <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card lg:col-span-2 dark:border-slate-800 dark:bg-slate-900">
          <div class="mb-2 flex items-center justify-between"><h4 class="text-sm font-bold">实时带宽趋势</h4><span class="text-[11px] text-slate-400">入站 / 出站速率</span></div>
          <EChart :option="bwOpt" height="240px" />
        </div>
      </div>
    </div>

    <!-- CLIENTS TAB -->
    <div v-else-if="activeTab === 'clients'" class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card dark:border-slate-800 dark:bg-slate-900">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-sm font-bold">该节点下的 NPC 客户端（{{ clients.length }}）</h3>
        <button @click="loadClients" class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-600 hover:text-brand-500 dark:border-slate-700 dark:text-slate-300">
          <RefreshCw class="h-3.5 w-3.5" /> 刷新
        </button>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead>
            <tr class="border-b border-slate-100 text-slate-400 dark:border-slate-800">
              <th class="py-2.5 px-3 font-semibold">ID</th>
              <th class="py-2.5 px-3 font-semibold">备注</th>
              <th class="py-2.5 px-3 font-semibold">版本</th>
              <th class="py-2.5 px-3 font-semibold">当前连接数</th>
              <th class="py-2.5 px-3 font-semibold">出口 / 内网地址</th>
              <th class="py-2.5 px-3 font-semibold">实时速率</th>
              <th class="py-2.5 px-3 font-semibold">累计流量 (入/出)</th>
              <th class="py-2.5 px-3 font-semibold">在线</th>
              <th class="py-2.5 px-3 font-semibold text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
            <tr v-for="c in clients" :key="c.client_id" class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40">
              <td class="py-3 px-3 font-mono font-bold text-slate-700 dark:text-slate-200">#{{ c.client_id }}</td>
              <td class="py-3 px-3">{{ c.remark || '-' }}</td>
              <td class="py-3 px-3 font-mono">{{ c.version || '-' }}</td>
              <td class="py-3 px-3 font-mono font-bold text-brand-600 dark:text-brand-400">{{ c.now_conn }}</td>
              <td class="py-3 px-3 font-mono text-slate-500">{{ c.addr }} <span v-if="c.local_addr">/ {{ c.local_addr }}</span></td>
              <td class="py-3 px-3 font-mono">{{ fmtRate(c.now_rate) }}</td>
              <td class="py-3 px-3 font-mono text-slate-500">{{ fmtBytes(c.inlet_flow) }} / {{ fmtBytes(c.export_flow) }}</td>
              <td class="py-3 px-3">
                <span class="rounded-full px-2 py-0.5 text-[11px] font-semibold" :class="c.is_connect ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300' : 'bg-slate-100 text-slate-500 dark:bg-slate-800'">
                  {{ c.is_connect ? '在线' : '离线' }}
                </span>
              </td>
              <td class="py-3 px-3 text-right">
                <button v-if="c.is_connect" @click="pushClientUpdate(c.client_id)" class="rounded-lg bg-brand-50 px-2.5 py-1 text-[11px] font-semibold text-brand-600 hover:bg-brand-500 hover:text-white dark:bg-brand-950/50 dark:text-brand-300">
                  推送更新
                </button>
              </td>
            </tr>
            <tr v-if="!clients.length">
              <td colspan="9" class="py-10 text-center text-slate-400">暂无客户端数据</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- LOGS TAB -->
    <div v-else class="overflow-hidden rounded-2xl border border-slate-800 bg-[#0b1222] shadow-lg">
      <div class="flex items-center justify-between border-b border-slate-800 bg-slate-900 px-4 py-3">
        <div class="flex items-center gap-2 text-xs font-mono text-slate-300">
          <Terminal class="h-4 w-4 text-brand-400" />
          {{ node.compose_dir }} · 最近 200 行容器日志
        </div>
        <button @click="loadLogs" class="inline-flex items-center gap-1.5 rounded-lg bg-slate-800 px-3 py-1 text-xs font-semibold text-slate-200 hover:bg-slate-700">
          <RefreshCw class="h-3.5 w-3.5" :class="loadingLogs ? 'animate-spin' : ''" /> 刷新日志
        </button>
      </div>
      <div v-if="logsErr" class="p-6 text-xs text-rose-400">{{ logsErr }}</div>
      <pre v-else class="h-[460px] overflow-y-auto p-4 font-mono text-xs leading-6 text-slate-200 whitespace-pre-wrap break-all">{{ logs || '暂无日志输出' }}</pre>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Activity, ArrowLeft, ArrowUpCircle, ExternalLink, Monitor, Pencil, RefreshCw, RotateCw, Terminal } from 'lucide-vue-next'
import * as echarts from 'echarts'
import { api, fmtBytes, fmtRate, nodePanelUrl, type NodeItem, type RemoteClient } from '../api'
import EChart from './EChart.vue'

const props = defineProps<{ node: NodeItem; isDark: boolean }>()
defineEmits<{
  (e: 'back'): void
  (e: 'edit', n: NodeItem): void
  (e: 'upgrade', n: NodeItem): void
  (e: 'restart', n: NodeItem): void
}>()

const tabs = [
  { key: 'metrics', label: '资源监控', icon: Activity },
  { key: 'clients', label: '客户端列表', icon: Monitor },
  { key: 'logs', label: '实时容器日志', icon: Terminal },
]
const ranges = [
  { key: 'today', label: '今日' },
  { key: 'week', label: '本周' },
  { key: 'month', label: '本月' },
]

const activeTab = ref('metrics')
const range = ref('today')
const metrics = ref<any>(null)
const loadingMetrics = ref(false)
const metricsErr = ref('')
const clients = ref<RemoteClient[]>([])
const logs = ref('')
const loadingLogs = ref(false)
const logsErr = ref('')

async function loadMetrics(r = range.value) {
  range.value = r
  loadingMetrics.value = true
  metricsErr.value = ''
  try {
    metrics.value = await api.nodeMetrics(props.node.id, r)
  } catch (e: any) {
    metricsErr.value = e.message || '加载失败'
  } finally {
    loadingMetrics.value = false
  }
}

async function loadClients() {
  try {
    const res = await api.nodeClients(props.node.id)
    clients.value = res.clients || []
  } catch {}
}

async function loadLogs() {
  loadingLogs.value = true
  logsErr.value = ''
  try {
    const res = await api.nodeLogs(props.node.id, 200)
    logs.value = res.logs || ''
  } catch (e: any) {
    logsErr.value = e.message || '读取日志失败'
  } finally {
    loadingLogs.value = false
  }
}

async function pushClientUpdate(clientId: number) {
  if (!confirm(`确定向节点 ${props.node.name} 的客户端 #${clientId} 推送更新？`)) return
  try {
    const res = await api.pushNPCUpdate(props.node.id, clientId, props.node.latest_version || '')
    alert(res.msg || '更新指令已下发')
  } catch (e: any) {
    alert(e.message || '下发失败')
  }
}

function areaGrad(hex: string) {
  return new echarts.graphic.LinearGradient(0, 0, 0, 1, [
    { offset: 0, color: hex + '38' },
    { offset: 1, color: hex + '02' },
  ])
}

const axisText = computed(() => (props.isDark ? '#94a3b8' : '#64748b'))
const splitColor = computed(() => (props.isDark ? '#1e293b' : '#edf1f7'))

const cpuMemOpt = computed(() => {
  const pts = metrics.value?.points || []
  return {
    tooltip: { trigger: 'axis' },
    legend: { top: 0, right: 0, textStyle: { color: axisText.value, fontSize: 11 } },
    grid: { left: 10, right: 12, top: 34, bottom: 6, containLabel: true },
    xAxis: { type: 'category', boundaryGap: false, data: pts.map((p: any) => p.label), axisLabel: { color: axisText.value, fontSize: 11 }, axisLine: { lineStyle: { color: splitColor.value } } },
    yAxis: { type: 'value', min: 0, max: 100, axisLabel: { color: axisText.value, formatter: '{value}%' }, splitLine: { lineStyle: { color: splitColor.value, type: 'dashed' } } },
    series: [
      { name: 'CPU', type: 'line', smooth: 0.35, showSymbol: false, lineStyle: { width: 2.3, color: '#4f6ef7' }, itemStyle: { color: '#4f6ef7' }, areaStyle: { color: areaGrad('#4f6ef7') }, data: pts.map((p: any) => p.cpu) },
      { name: '内存', type: 'line', smooth: 0.35, showSymbol: false, lineStyle: { width: 2.3, color: '#06b6d4' }, itemStyle: { color: '#06b6d4' }, areaStyle: { color: areaGrad('#06b6d4') }, data: pts.map((p: any) => p.mem) },
    ],
  }
})

const connLoadOpt = computed(() => {
  const pts = metrics.value?.points || []
  return {
    tooltip: { trigger: 'axis' },
    legend: { top: 0, left: 'center', textStyle: { color: axisText.value, fontSize: 11 } },
    grid: { left: 10, right: 12, top: 44, bottom: 6, containLabel: true },
    xAxis: { type: 'category', boundaryGap: false, data: pts.map((p: any) => p.label), axisLabel: { color: axisText.value, fontSize: 11 }, axisLine: { lineStyle: { color: splitColor.value } } },
    yAxis: [
      { type: 'value', name: 'TCP', nameTextStyle: { color: axisText.value, fontSize: 11 }, axisLabel: { color: axisText.value }, splitLine: { lineStyle: { color: splitColor.value, type: 'dashed' } } },
      { type: 'value', name: 'Load', nameTextStyle: { color: axisText.value, fontSize: 11 }, axisLabel: { color: axisText.value }, splitLine: { show: false } },
    ],
    series: [
      { name: 'TCP 连接', type: 'line', smooth: 0.35, showSymbol: false, lineStyle: { width: 2.3, color: '#10b981' }, itemStyle: { color: '#10b981' }, areaStyle: { color: areaGrad('#10b981') }, data: pts.map((p: any) => Math.round(p.tcp)) },
      { name: '1m 负载', type: 'line', yAxisIndex: 1, smooth: 0.35, showSymbol: false, lineStyle: { width: 2.2, color: '#8b5cf6' }, itemStyle: { color: '#8b5cf6' }, data: pts.map((p: any) => p.l1) },
    ],
  }
})

const bwOpt = computed(() => {
  const pts = metrics.value?.points || []
  return {
    tooltip: {
      trigger: 'axis',
      formatter: (params: any[]) => {
        if (!params?.length) return ''
        return params[0].axisValue + '<br/>' + params.map((p) => `${p.marker} ${p.seriesName}: <b>${fmtRate(p.value)}</b>`).join('<br/>')
      },
    },
    legend: { top: 0, right: 0, textStyle: { color: axisText.value, fontSize: 11 } },
    grid: { left: 10, right: 12, top: 34, bottom: 6, containLabel: true },
    xAxis: { type: 'category', boundaryGap: false, data: pts.map((p: any) => p.label), axisLabel: { color: axisText.value, fontSize: 11 }, axisLine: { lineStyle: { color: splitColor.value } } },
    yAxis: { type: 'value', axisLabel: { color: axisText.value, formatter: (v: number) => fmtBytes(v) }, splitLine: { lineStyle: { color: splitColor.value, type: 'dashed' } } },
    series: [
      { name: '入站', type: 'line', smooth: 0.35, showSymbol: false, lineStyle: { width: 2.3, color: '#10b981' }, itemStyle: { color: '#10b981' }, areaStyle: { color: areaGrad('#10b981') }, data: pts.map((p: any) => p.io_recv) },
      { name: '出站', type: 'line', smooth: 0.35, showSymbol: false, lineStyle: { width: 2.3, color: '#f59e0b' }, itemStyle: { color: '#f59e0b' }, areaStyle: { color: areaGrad('#f59e0b') }, data: pts.map((p: any) => p.io_send) },
    ],
  }
})

watch(activeTab, (t) => {
  if (t === 'clients') loadClients()
  if (t === 'logs' && !logs.value) loadLogs()
})

watch(() => props.node.id, () => {
  logs.value = ''
  loadMetrics('today')
  loadClients()
})

onMounted(() => {
  loadMetrics('today')
  loadClients()
})
</script>
