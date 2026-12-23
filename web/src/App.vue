<template>
  <!-- LOGIN SCREEN -->
  <div v-if="!authed" class="nps-auth-bg flex min-h-screen items-center justify-center px-4 py-10">
    <div class="w-full max-w-md rounded-3xl border border-white/15 bg-white/95 p-8 shadow-2xl backdrop-blur-xl dark:bg-slate-900/95">
      <div class="mb-7 flex flex-col items-center text-center">
        <div class="mb-3.5 flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-brand-500 to-violet-600 text-white shadow-hero">
          <Server class="h-7 w-7" />
        </div>
        <h1 class="text-2xl font-extrabold tracking-tight text-slate-900 dark:text-white">NPS Center</h1>
        <p class="mt-1 text-xs font-medium text-slate-500">多节点内网穿透主控与自动化运维平台</p>
      </div>

      <form @submit.prevent="doLogin" class="space-y-4">
        <div v-if="loginErr" class="rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs font-medium text-rose-600">
          {{ loginErr }}
        </div>
        <div>
          <label class="mb-1.5 block text-xs font-semibold text-slate-600 dark:text-slate-300">管理员账号</label>
          <input v-model="loginForm.username" required autocomplete="username" placeholder="admin" class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 py-2.5 text-sm outline-none transition focus:border-brand-500 focus:bg-white focus:ring-4 focus:ring-brand-500/15 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
        </div>
        <div>
          <label class="mb-1.5 block text-xs font-semibold text-slate-600 dark:text-slate-300">密码</label>
          <input v-model="loginForm.password" type="password" required autocomplete="current-password" placeholder="请输入登录密码" class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3.5 py-2.5 text-sm outline-none transition focus:border-brand-500 focus:bg-white focus:ring-4 focus:ring-brand-500/15 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
        </div>
        <button type="submit" :disabled="loggingIn" class="mt-2 flex w-full items-center justify-center gap-2 rounded-xl bg-gradient-to-r from-brand-500 to-violet-600 py-3 text-sm font-bold text-white shadow-hero transition hover:brightness-105 disabled:opacity-60">
          <Loader2 v-if="loggingIn" class="h-4 w-4 animate-spin" />
          {{ loggingIn ? '正在验证...' : '登录主控台' }}
        </button>
      </form>
      <div class="mt-6 text-center text-[11px] text-slate-400">
        NPS Center · 统一节点部署 · 实时监控 · 滚动升级
      </div>
    </div>
  </div>

  <!-- MAIN CONSOLE -->
  <div v-else class="flex min-h-screen bg-[#f2f5fb] text-slate-800 dark:bg-[#090f1e] dark:text-slate-100">
    <!-- Left Sidebar -->
    <aside class="nps-sidebar fixed inset-y-0 left-0 z-30 flex w-60 flex-col border-r border-white/5 text-slate-200 transition-transform duration-200 lg:translate-x-0" :class="sidebarOpen ? 'translate-x-0' : '-translate-x-full'">
      <div class="flex items-center gap-3 px-5 py-5 border-b border-white/10">
        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-brand-500 to-violet-500 text-white shadow-lg">
          <Layers class="h-5 w-5" />
        </div>
        <div class="min-w-0">
          <div class="truncate text-base font-extrabold tracking-tight text-white">NPS Center</div>
          <div class="text-[11px] text-slate-400">多节点主控 v{{ appVersion }}</div>
        </div>
      </div>

      <nav class="flex-1 space-y-1.5 px-3 py-4">
        <button
          v-for="item in navItems"
          :key="item.key"
          @click="switchPage(item.key)"
          :class="page === item.key && !selectedNode ? 'bg-gradient-to-r from-brand-500 to-indigo-500 text-white shadow-lg shadow-brand-600/30' : 'text-slate-300/85 hover:bg-white/10 hover:text-white'"
          class="flex w-full items-center justify-between rounded-xl px-3.5 py-2.5 text-[13px] font-semibold transition"
        >
          <span class="flex items-center gap-2.5">
            <component :is="item.icon" class="h-4 w-4 shrink-0" />
            {{ item.label }}
          </span>
          <span v-if="item.badge" class="rounded-full bg-white/15 px-2 py-0.5 text-[10px] font-bold">{{ item.badge }}</span>
        </button>
      </nav>

      <!-- Bottom Quick Action -->
      <div class="p-3.5 border-t border-white/10 space-y-2.5">
        <button @click="openDeploy('install')" class="flex w-full items-center justify-center gap-2 rounded-xl bg-white/10 px-3 py-2.5 text-xs font-bold text-white ring-1 ring-white/15 transition hover:bg-brand-500 hover:ring-brand-400">
          <Rocket class="h-4 w-4" /> 快速部署新节点
        </button>
        <div class="flex items-center justify-between px-1 text-[11px] text-slate-400">
          <span class="flex items-center gap-1.5">
            <span class="h-2 w-2 rounded-full bg-emerald-400 pulse-online"></span>
            {{ overview?.summary.nodes_online ?? 0 }}/{{ overview?.summary.nodes_total ?? 0 }} 在线
          </span>
          <span class="font-mono">{{ username }}</span>
        </div>
      </div>
    </aside>

    <!-- Mobile backdrop -->
    <div v-if="sidebarOpen" @click="sidebarOpen = false" class="fixed inset-0 z-20 bg-slate-950/50 lg:hidden"></div>

    <!-- Main Area -->
    <div class="flex min-w-0 flex-1 flex-col lg:pl-60">
      <!-- Top Glass Header -->
      <header class="sticky top-0 z-20 flex h-16 items-center justify-between border-b border-slate-200/75 bg-white/85 px-5 backdrop-blur-md dark:border-slate-800/80 dark:bg-slate-900/80">
        <div class="flex items-center gap-3">
          <button @click="sidebarOpen = !sidebarOpen" class="rounded-xl border border-slate-200 p-2 text-slate-600 lg:hidden dark:border-slate-700 dark:text-slate-300">
            <Menu class="h-4 w-4" />
          </button>
          <div>
            <h1 class="text-base font-bold text-slate-900 dark:text-white">{{ selectedNode ? `节点详情 · ${selectedNode.name}` : currentNavTitle }}</h1>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <button @click="forceRefresh" :disabled="refreshing" class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200/90 bg-white px-3 py-1.5 text-xs font-semibold text-slate-600 transition hover:border-brand-300 hover:text-brand-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
            <RefreshCw class="h-3.5 w-3.5" :class="refreshing ? 'animate-spin' : ''" />
            <span class="hidden sm:inline">立即采集</span>
          </button>
          <button @click="toggleDark" :title="isDark ? '切换浅色模式' : '切换暗黑模式'" class="rounded-xl border border-slate-200/90 bg-white p-2 text-slate-600 transition hover:border-brand-300 hover:text-brand-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
            <Sun v-if="isDark" class="h-4 w-4" />
            <Moon v-else class="h-4 w-4" />
          </button>
          <button @click="openDeploy('install')" class="inline-flex items-center gap-1.5 rounded-xl bg-gradient-to-r from-brand-500 to-violet-600 px-3.5 py-1.5 text-xs font-bold text-white shadow-sm transition hover:brightness-105">
            <Plus class="h-3.5 w-3.5" /> 安装 NPS
          </button>
          <button @click="doLogout" title="退出登录" class="rounded-xl border border-slate-200/90 bg-white p-2 text-slate-500 transition hover:border-rose-300 hover:text-rose-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
            <LogOut class="h-4 w-4" />
          </button>
        </div>
      </header>

      <!-- Main Body -->
      <main class="flex-1 p-5 lg:p-6 max-w-[1640px] w-full mx-auto">
        <!-- NODE DETAIL SUBVIEW -->
        <NodeDetail
          v-if="selectedNode"
          :node="selectedNode"
          :is-dark="isDark"
          @back="selectedNode = null"
          @edit="editingNode = $event"
          @upgrade="triggerNodeAction($event, 'upgrade')"
          @restart="triggerNodeAction($event, 'restart')"
        />

        <!-- 1. DASHBOARD OVERVIEW -->
        <div v-else-if="page === 'dashboard'" class="space-y-6">
          <!-- Hero -->
          <section class="nps-hero rounded-3xl px-6 py-6 text-white shadow-hero">
            <div class="relative z-10 flex flex-wrap items-center justify-between gap-4">
              <div>
                <div class="inline-flex items-center gap-2 rounded-full bg-white/10 px-3 py-1 text-[11px] font-semibold text-blue-100 ring-1 ring-white/15">
                  <span class="h-2 w-2 rounded-full bg-emerald-400 pulse-online"></span>
                  全网监控运行中 · 每 {{ settings.poll_interval_sec }} 秒自动采集
                </div>
                <h2 class="mt-2.5 text-2xl font-extrabold tracking-tight">NPS 多节点运行总览</h2>
                <p class="mt-1 text-xs text-blue-100/80">
                  实时汇聚全部 NPS 节点的带宽、活跃连接、入口 TTFB 延迟与客户端版本状态，支持填写 IP / 密码一键部署新节点。
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2.5">
                <button @click="openDeploy('import')" class="inline-flex items-center gap-1.5 rounded-xl bg-white/12 px-4 py-2.5 text-xs font-bold text-white ring-1 ring-white/20 transition hover:bg-white/20">
                  <DownloadCloud class="h-4 w-4" /> 导入已有节点
                </button>
                <button @click="openDeploy('install')" class="inline-flex items-center gap-1.5 rounded-xl bg-white px-4 py-2.5 text-xs font-extrabold text-brand-700 shadow-lg transition hover:bg-blue-50">
                  <Rocket class="h-4 w-4" /> 快速安装 NPS 服务端
                </button>
              </div>
            </div>
          </section>

          <!-- 5 KPI Cards -->
          <section class="grid grid-cols-2 gap-4 md:grid-cols-3 xl:grid-cols-5">
            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card transition hover:-translate-y-0.5 hover:shadow-card-hover dark:border-slate-800 dark:bg-slate-900">
              <div class="flex items-center justify-between">
                <span class="text-xs font-semibold text-slate-400">受管节点在线</span>
                <span class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400"><Server class="h-4 w-4" /></span>
              </div>
              <div class="mt-3 flex items-baseline gap-1.5">
                <span class="text-3xl font-extrabold text-slate-900 dark:text-white">{{ overview?.summary.nodes_online ?? 0 }}</span>
                <span class="text-sm font-semibold text-slate-400">/ {{ overview?.summary.nodes_total ?? 0 }}</span>
              </div>
              <div class="mt-1.5 text-[11px] text-slate-500">
                最新 Release: <span class="font-mono font-semibold text-brand-600 dark:text-brand-400">{{ overview?.latest_version || '--' }}</span>
              </div>
            </div>

            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card transition hover:-translate-y-0.5 hover:shadow-card-hover dark:border-slate-800 dark:bg-slate-900">
              <div class="flex items-center justify-between">
                <span class="text-xs font-semibold text-slate-400">全网在线客户端</span>
                <span class="flex h-8 w-8 items-center justify-center rounded-xl bg-brand-50 text-brand-600 dark:bg-brand-950/60 dark:text-brand-400"><Monitor class="h-4 w-4" /></span>
              </div>
              <div class="mt-3 flex items-baseline gap-1.5">
                <span class="text-3xl font-extrabold text-slate-900 dark:text-white">{{ overview?.summary.clients_online ?? 0 }}</span>
                <span class="text-sm font-semibold text-slate-400">/ {{ overview?.summary.clients_total ?? 0 }}</span>
              </div>
              <div class="mt-1.5 text-[11px] text-slate-500">跨节点在线 NPC 汇总</div>
            </div>

            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card transition hover:-translate-y-0.5 hover:shadow-card-hover dark:border-slate-800 dark:bg-slate-900">
              <div class="flex items-center justify-between">
                <span class="text-xs font-semibold text-slate-400">全网当前连接数</span>
                <span class="flex h-8 w-8 items-center justify-center rounded-xl bg-violet-50 text-violet-600 dark:bg-violet-950/60 dark:text-violet-400"><Activity class="h-4 w-4" /></span>
              </div>
              <div class="mt-3 text-3xl font-extrabold text-slate-900 dark:text-white">{{ overview?.summary.active_conns ?? 0 }}</div>
              <div class="mt-1.5 text-[11px] text-slate-500">实时活跃隧道并发连接</div>
            </div>

            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card transition hover:-translate-y-0.5 hover:shadow-card-hover dark:border-slate-800 dark:bg-slate-900">
              <div class="flex items-center justify-between">
                <span class="text-xs font-semibold text-slate-400">全网实时总带宽</span>
                <span class="flex h-8 w-8 items-center justify-center rounded-xl bg-cyan-50 text-cyan-600 dark:bg-cyan-950/60 dark:text-cyan-400"><Gauge class="h-4 w-4" /></span>
              </div>
              <div class="mt-3 text-2xl font-extrabold text-slate-900 dark:text-white">{{ fmtRate((overview?.summary.bandwidth_in || 0) + (overview?.summary.bandwidth_out || 0)) }}</div>
              <div class="mt-1.5 text-[11px] text-slate-500">↓ {{ fmtRate(overview?.summary.bandwidth_in || 0) }} · ↑ {{ fmtRate(overview?.summary.bandwidth_out || 0) }}</div>
            </div>

            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card transition hover:-translate-y-0.5 hover:shadow-card-hover dark:border-slate-800 dark:bg-slate-900">
              <div class="flex items-center justify-between">
                <span class="text-xs font-semibold text-slate-400">今日全网累计流量</span>
                <span class="flex h-8 w-8 items-center justify-center rounded-xl bg-amber-50 text-amber-600 dark:bg-amber-950/60 dark:text-amber-400"><HardDrive class="h-4 w-4" /></span>
              </div>
              <div class="mt-3 text-2xl font-extrabold text-slate-900 dark:text-white">{{ fmtBytes((overview?.summary.today_flow_in || 0) + (overview?.summary.today_flow_out || 0)) }}</div>
              <div class="mt-1.5 text-[11px] text-slate-500">入 {{ fmtBytes(overview?.summary.today_flow_in || 0) }} · 出 {{ fmtBytes(overview?.summary.today_flow_out || 0) }}</div>
            </div>
          </section>

          <!-- Node Matrix -->
          <section class="space-y-3.5">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <h3 class="text-sm font-extrabold text-slate-900 dark:text-white">NPS 节点实时矩阵</h3>
                <span class="rounded-full bg-slate-200/75 px-2.5 py-0.5 text-[11px] font-bold text-slate-600 dark:bg-slate-800 dark:text-slate-300">{{ nodes.length }} 台</span>
              </div>
              <div class="flex items-center gap-2">
                <button @click="viewMode = 'cards'" :class="viewMode === 'cards' ? 'bg-brand-500 text-white' : 'bg-white text-slate-500 dark:bg-slate-900'" class="rounded-lg border border-slate-200/80 px-2.5 py-1 text-xs font-semibold dark:border-slate-800">卡片</button>
                <button @click="viewMode = 'table'" :class="viewMode === 'table' ? 'bg-brand-500 text-white' : 'bg-white text-slate-500 dark:bg-slate-900'" class="rounded-lg border border-slate-200/80 px-2.5 py-1 text-xs font-semibold dark:border-slate-800">紧凑表格</button>
              </div>
            </div>

            <!-- Empty state -->
            <div v-if="!nodes.length" class="flex flex-col items-center justify-center rounded-3xl border border-dashed border-slate-300 bg-white py-14 text-center dark:border-slate-700 dark:bg-slate-900">
              <Server class="h-10 w-10 text-slate-300 mb-3" />
              <div class="text-sm font-bold text-slate-700 dark:text-slate-200">还没有纳管的 NPS 节点</div>
              <p class="mt-1 text-xs text-slate-400">填写服务器 IP 与 SSH 密码即可一键安装，或直接导入已有 NPS 节点</p>
              <div class="mt-4 flex gap-2.5">
                <button @click="openDeploy('install')" class="rounded-xl bg-brand-500 px-4 py-2 text-xs font-bold text-white shadow-sm hover:bg-brand-600">快速安装 NPS</button>
                <button @click="openDeploy('import')" class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-bold text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200">导入已有节点</button>
              </div>
            </div>

            <!-- Card Grid -->
            <div v-else-if="viewMode === 'cards'" class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
              <div
                v-for="n in nodes"
                :key="n.id"
                class="group relative flex flex-col justify-between rounded-2xl border border-slate-200/85 bg-white p-5 shadow-card transition duration-200 hover:-translate-y-0.5 hover:border-brand-300/80 hover:shadow-card-hover dark:border-slate-800 dark:bg-slate-900"
              >
                <div>
                  <!-- Card Header -->
                  <div class="flex items-start justify-between gap-2">
                    <div class="min-w-0">
                      <div class="flex items-center gap-2">
                        <span class="h-2.5 w-2.5 shrink-0 rounded-full" :class="n.online ? 'bg-emerald-500 pulse-online' : 'bg-rose-500'"></span>
                        <button @click="selectedNode = n" class="truncate text-base font-extrabold text-slate-900 hover:text-brand-600 dark:text-white dark:hover:text-brand-400">{{ n.name }}</button>
                      </div>
                      <div class="mt-1 flex items-center gap-2 text-xs text-slate-400">
                        <span class="font-mono">{{ n.host }}:{{ n.web_port }}</span>
                        <span class="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-500 dark:bg-slate-800 dark:text-slate-400">{{ n.group_name }}</span>
                      </div>
                    </div>
                    <div class="flex flex-col items-end gap-1">
                      <span class="rounded-lg px-2 py-0.5 font-mono text-[11px] font-bold" :class="n.has_update ? 'bg-amber-50 text-amber-700 dark:bg-amber-950/60 dark:text-amber-300' : 'bg-brand-50 text-brand-700 dark:bg-brand-950/60 dark:text-brand-300'">
                        v{{ n.version || '--' }}
                      </span>
                      <span v-if="n.probe_url && n.probe_status" class="rounded-md px-1.5 py-0.5 font-mono text-[10px] font-semibold" :class="n.probe_status >= 200 && n.probe_status < 400 ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300' : 'bg-rose-50 text-rose-700'">
                        HTTP {{ n.probe_status }} · {{ n.probe_ttfb_ms }}ms
                      </span>
                    </div>
                  </div>

                  <!-- Error Banner if offline -->
                  <div v-if="!n.online" class="mt-3 rounded-xl bg-rose-50 px-3 py-2 text-[11px] text-rose-600 dark:bg-rose-950/40 dark:text-rose-300">
                    离线: {{ n.last_error || '连接超时' }}
                  </div>

                  <!-- Resource Bars -->
                  <div class="mt-4 grid grid-cols-2 gap-3">
                    <div>
                      <div class="mb-1 flex justify-between text-[11px]">
                        <span class="text-slate-400">CPU</span>
                        <span class="font-mono font-bold text-slate-700 dark:text-slate-200">{{ n.cpu.toFixed(1) }}%</span>
                      </div>
                      <div class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                        <div class="h-full rounded-full transition-all" :class="barColor(n.cpu)" :style="{ width: `${Math.min(100, n.cpu)}%` }"></div>
                      </div>
                    </div>
                    <div>
                      <div class="mb-1 flex justify-between text-[11px]">
                        <span class="text-slate-400">内存</span>
                        <span class="font-mono font-bold text-slate-700 dark:text-slate-200">{{ n.mem.toFixed(1) }}%</span>
                      </div>
                      <div class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                        <div class="h-full rounded-full transition-all" :class="barColor(n.mem)" :style="{ width: `${Math.min(100, n.mem)}%` }"></div>
                      </div>
                    </div>
                  </div>

                  <!-- Sparkline & Stats -->
                  <div class="mt-3.5 rounded-xl bg-slate-50/80 px-3 py-2.5 dark:bg-slate-800/40">
                    <div class="mb-1 flex items-center justify-between text-[11px]">
                      <span class="text-slate-400">实时带宽</span>
                      <span class="font-mono font-bold text-slate-700 dark:text-slate-200">{{ fmtRate(n.io_recv + n.io_send) }}</span>
                    </div>
                    <Sparkline :data="n.sparkline" :color="n.online ? '#4f6ef7' : '#94a3b8'" :id-key="n.id" />
                  </div>

                  <div class="mt-3.5 grid grid-cols-3 gap-2 text-center">
                    <div class="rounded-xl border border-slate-100 py-2 dark:border-slate-800">
                      <div class="text-[10px] text-slate-400">在线客户端</div>
                      <div class="mt-0.5 font-mono text-sm font-extrabold text-slate-800 dark:text-white">{{ n.clients_online }}<span class="text-[11px] font-normal text-slate-400">/{{ n.clients_total }}</span></div>
                    </div>
                    <div class="rounded-xl border border-slate-100 py-2 dark:border-slate-800">
                      <div class="text-[10px] text-slate-400">活跃连接</div>
                      <div class="mt-0.5 font-mono text-sm font-extrabold text-brand-600 dark:text-brand-400">{{ n.active_conns }}</div>
                    </div>
                    <div class="rounded-xl border border-slate-100 py-2 dark:border-slate-800">
                      <div class="text-[10px] text-slate-400">今日流量</div>
                      <div class="mt-0.5 font-mono text-xs font-extrabold text-slate-800 dark:text-white">{{ fmtBytes(n.today_traffic_in + n.today_traffic_out) }}</div>
                    </div>
                  </div>
                </div>

                <!-- Card Footer Actions -->
                <div class="mt-4 flex items-center justify-between border-t border-slate-100 pt-3 dark:border-slate-800">
                  <div class="flex items-center gap-1.5">
                    <button @click="selectedNode = n" class="rounded-lg bg-brand-50 px-2.5 py-1.5 text-[11px] font-bold text-brand-600 transition hover:bg-brand-500 hover:text-white dark:bg-brand-950/60 dark:text-brand-300">监控详情</button>
                    <a :href="nodePanelUrl(n)" target="_blank" class="rounded-lg border border-slate-200/80 px-2.5 py-1.5 text-[11px] font-semibold text-slate-600 hover:border-brand-300 hover:text-brand-600 dark:border-slate-700 dark:text-slate-300">原后台</a>
                  </div>
                  <div class="flex items-center gap-1">
                    <button @click="editingNode = n" title="编辑配置" class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800"><Pencil class="h-3.5 w-3.5" /></button>
                    <button @click="triggerNodeAction(n, 'restart')" :disabled="!n.has_ssh_secret" title="重启容器" class="rounded-lg p-1.5 text-slate-400 hover:bg-amber-50 hover:text-amber-600 disabled:opacity-30 dark:hover:bg-slate-800"><RotateCw class="h-3.5 w-3.5" /></button>
                    <button @click="triggerNodeAction(n, 'upgrade')" :disabled="!n.has_ssh_secret" title="一键无损升级" class="rounded-lg p-1.5 text-slate-400 hover:bg-brand-50 hover:text-brand-600 disabled:opacity-30 dark:hover:bg-slate-800"><ArrowUpCircle class="h-3.5 w-3.5" /></button>
                  </div>
                </div>
              </div>
            </div>

            <!-- Compact Table Mode -->
            <div v-else class="overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-card dark:border-slate-800 dark:bg-slate-900">
              <div class="overflow-x-auto">
                <table class="w-full text-left text-xs">
                  <thead class="bg-slate-50/80 text-slate-400 dark:bg-slate-950/50">
                    <tr>
                      <th class="py-3 px-4 font-semibold">节点</th>
                      <th class="py-3 px-3 font-semibold">状态</th>
                      <th class="py-3 px-3 font-semibold">版本</th>
                      <th class="py-3 px-3 font-semibold">CPU / 内存</th>
                      <th class="py-3 px-3 font-semibold">实时带宽</th>
                      <th class="py-3 px-3 font-semibold">客户端 / 连接</th>
                      <th class="py-3 px-3 font-semibold">入口 TTFB</th>
                      <th class="py-3 px-4 font-semibold text-right">操作</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
                    <tr v-for="n in nodes" :key="n.id" class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40">
                      <td class="py-3 px-4">
                        <button @click="selectedNode = n" class="font-bold text-slate-900 hover:text-brand-600 dark:text-white">{{ n.name }}</button>
                        <div class="font-mono text-[11px] text-slate-400">{{ n.host }}:{{ n.web_port }}</div>
                      </td>
                      <td class="py-3 px-3">
                        <span class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-semibold" :class="n.online ? 'bg-emerald-50 text-emerald-700' : 'bg-rose-50 text-rose-700'">
                          <span class="h-1.5 w-1.5 rounded-full" :class="n.online ? 'bg-emerald-500' : 'bg-rose-500'"></span>{{ n.online ? '在线' : '离线' }}
                        </span>
                      </td>
                      <td class="py-3 px-3 font-mono">{{ n.version || '--' }}</td>
                      <td class="py-3 px-3 font-mono">{{ n.cpu.toFixed(1) }}% / {{ n.mem.toFixed(1) }}%</td>
                      <td class="py-3 px-3 font-mono">{{ fmtRate(n.io_recv + n.io_send) }}</td>
                      <td class="py-3 px-3 font-mono">{{ n.clients_online }}/{{ n.clients_total }} · <b>{{ n.active_conns }}</b></td>
                      <td class="py-3 px-3 font-mono">{{ n.probe_status ? `HTTP ${n.probe_status} (${n.probe_ttfb_ms}ms)` : '--' }}</td>
                      <td class="py-3 px-4 text-right whitespace-nowrap space-x-1.5">
                        <button @click="selectedNode = n" class="rounded-lg bg-brand-50 px-2.5 py-1 font-semibold text-brand-600 hover:bg-brand-500 hover:text-white">详情</button>
                        <button @click="triggerNodeAction(n, 'upgrade')" :disabled="!n.has_ssh_secret" class="rounded-lg bg-slate-100 px-2.5 py-1 font-semibold text-slate-600 hover:bg-brand-500 hover:text-white disabled:opacity-30">升级</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </section>

          <!-- Multi-node Compare Chart + Recent Events -->
          <section class="grid grid-cols-1 gap-4 xl:grid-cols-12">
            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card xl:col-span-8 dark:border-slate-800 dark:bg-slate-900">
              <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h3 class="text-sm font-extrabold text-slate-900 dark:text-white">多节点实时对比分析</h3>
                  <p class="text-[11px] text-slate-400">横向对比各节点带宽、CPU、活跃连接与入口 TTFB 延迟</p>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <div class="flex rounded-xl bg-slate-100 p-1 text-[11px] dark:bg-slate-800">
                    <button v-for="m in compareMetrics" :key="m.key" @click="loadCompare(compareRange, m.key)"
                      :class="compareMetric === m.key ? 'bg-white text-brand-600 shadow-sm dark:bg-slate-900 dark:text-brand-400' : 'text-slate-500'"
                      class="rounded-lg px-2.5 py-1 font-semibold transition">{{ m.label }}</button>
                  </div>
                  <div class="flex rounded-xl bg-slate-100 p-1 text-[11px] dark:bg-slate-800">
                    <button v-for="r in ['today','week','month']" :key="r" @click="loadCompare(r, compareMetric)"
                      :class="compareRange === r ? 'bg-brand-500 text-white shadow-sm' : 'text-slate-500'"
                      class="rounded-lg px-2.5 py-1 font-semibold transition">{{ r === 'today' ? '今日' : r === 'week' ? '本周' : '本月' }}</button>
                  </div>
                </div>
              </div>
              <EChart :option="compareChartOpt" height="290px" />
            </div>

            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card xl:col-span-4 dark:border-slate-800 dark:bg-slate-900">
              <div class="mb-3.5 flex items-center justify-between">
                <h3 class="text-sm font-extrabold text-slate-900 dark:text-white">最近事件与审计</h3>
                <button @click="switchPage('events')" class="text-xs font-semibold text-brand-600 hover:underline">查看全部</button>
              </div>
              <div class="space-y-2.5 max-h-[295px] overflow-y-auto pr-1">
                <div v-for="ev in (overview?.recent_events || [])" :key="ev.id" class="flex items-start gap-2.5 rounded-xl border border-slate-100 bg-slate-50/70 p-3 dark:border-slate-800 dark:bg-slate-800/40">
                  <span class="mt-1 h-2 w-2 shrink-0 rounded-full" :class="eventDot(ev.level)"></span>
                  <div class="min-w-0 flex-1">
                    <div class="truncate text-xs font-bold text-slate-800 dark:text-slate-100">{{ ev.title }}</div>
                    <div class="mt-0.5 truncate text-[11px] text-slate-500">{{ ev.detail }}</div>
                    <div class="mt-1 text-[10px] text-slate-400">{{ fmtDateTime(ev.created_at) }}</div>
                  </div>
                </div>
                <div v-if="!(overview?.recent_events?.length)" class="py-12 text-center text-xs text-slate-400">暂无告警或操作记录</div>
              </div>
            </div>
          </section>
        </div>

        <!-- 2. NODES MANAGEMENT PAGE -->
        <div v-else-if="page === 'nodes'" class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
            <div class="flex flex-wrap items-center gap-2.5">
              <div class="relative">
                <Search class="absolute left-3 top-2.5 h-3.5 w-3.5 text-slate-400" />
                <input v-model="nodeSearch" placeholder="搜索节点名称 / IP / 分组..." class="w-64 rounded-xl border border-slate-200 bg-slate-50 pl-8 pr-3 py-2 text-xs outline-none focus:border-brand-500 focus:bg-white dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
              <select v-model="nodeGroup" class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-semibold dark:border-slate-700 dark:bg-slate-800 dark:text-white">
                <option value="">全部分组</option>
                <option v-for="g in nodeGroups" :key="g" :value="g">{{ g }}</option>
              </select>
            </div>
            <div class="flex items-center gap-2">
              <button @click="openDeploy('import')" class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-bold text-slate-700 hover:border-brand-300 hover:text-brand-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200">
                <DownloadCloud class="h-3.5 w-3.5" /> 导入已有节点
              </button>
              <button @click="openDeploy('install')" class="inline-flex items-center gap-1.5 rounded-xl bg-gradient-to-r from-brand-500 to-violet-600 px-4 py-2 text-xs font-bold text-white shadow-sm hover:brightness-105">
                <Rocket class="h-3.5 w-3.5" /> SSH 一键安装 NPS
              </button>
            </div>
          </div>

          <div class="overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-card dark:border-slate-800 dark:bg-slate-900">
            <div class="overflow-x-auto">
              <table class="w-full text-left text-xs">
                <thead class="border-b border-slate-100 bg-slate-50/70 text-slate-400 dark:border-slate-800 dark:bg-slate-950/40">
                  <tr>
                    <th class="py-3 px-4 font-semibold">节点名称 / 分组</th>
                    <th class="py-3 px-3 font-semibold">地址与端口</th>
                    <th class="py-3 px-3 font-semibold">状态 / 延迟</th>
                    <th class="py-3 px-3 font-semibold">版本</th>
                    <th class="py-3 px-3 font-semibold">资源 (CPU/Mem)</th>
                    <th class="py-3 px-3 font-semibold">SSH 托管</th>
                    <th class="py-3 px-3 font-semibold">入口探活</th>
                    <th class="py-3 px-4 font-semibold text-right">管理操作</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
                  <tr v-for="n in filteredNodes" :key="n.id" class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40">
                    <td class="py-3.5 px-4">
                      <button @click="selectedNode = n" class="font-bold text-slate-900 hover:text-brand-600 dark:text-white">{{ n.name }}</button>
                      <div class="mt-0.5 text-[11px] text-slate-400">{{ n.group_name }}</div>
                    </td>
                    <td class="py-3.5 px-3 font-mono">
                      <div class="text-slate-700 dark:text-slate-200">{{ n.host }}:{{ n.web_port }}</div>
                      <div class="text-[11px] text-slate-400">桥接 {{ n.bridge_port || '--' }} / TLS {{ n.tls_bridge_port || '--' }}</div>
                    </td>
                    <td class="py-3.5 px-3">
                      <span class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-[11px] font-semibold" :class="n.online ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300' : 'bg-rose-50 text-rose-700'">
                        <span class="h-1.5 w-1.5 rounded-full" :class="n.online ? 'bg-emerald-500' : 'bg-rose-500'"></span>
                        {{ n.online ? `在线 · ${n.api_latency_ms}ms` : '离线' }}
                      </span>
                    </td>
                    <td class="py-3.5 px-3 font-mono">
                      <span class="font-semibold">{{ n.version || '--' }}</span>
                      <span v-if="n.has_update" class="ml-1 rounded bg-amber-100 px-1.5 py-0.5 text-[10px] font-bold text-amber-700">可更新</span>
                    </td>
                    <td class="py-3.5 px-3 font-mono">{{ n.cpu.toFixed(1) }}% / {{ n.mem.toFixed(1) }}%</td>
                    <td class="py-3.5 px-3">
                      <span v-if="n.has_ssh_secret" class="rounded-lg bg-emerald-50 px-2 py-0.5 text-[11px] font-semibold text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300">已加密托管</span>
                      <span v-else class="rounded-lg bg-slate-100 px-2 py-0.5 text-[11px] text-slate-500 dark:bg-slate-800">仅 API 监控</span>
                    </td>
                    <td class="py-3.5 px-3 font-mono text-[11px]">
                      <span v-if="n.probe_url">{{ n.probe_status ? `HTTP ${n.probe_status} · ${n.probe_ttfb_ms}ms` : (n.probe_error || '等待中') }}</span>
                      <span v-else class="text-slate-400">未配置</span>
                    </td>
                    <td class="py-3.5 px-4 text-right whitespace-nowrap space-x-1">
                      <button @click="selectedNode = n" class="rounded-lg bg-brand-50 px-2.5 py-1 font-semibold text-brand-600 hover:bg-brand-500 hover:text-white dark:bg-brand-950/60 dark:text-brand-300">详情</button>
                      <button @click="editingNode = n" class="rounded-lg bg-slate-100 px-2.5 py-1 font-semibold text-slate-600 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-200">编辑</button>
                      <button @click="triggerNodeAction(n, 'upgrade')" :disabled="!n.has_ssh_secret" class="rounded-lg bg-violet-50 px-2.5 py-1 font-semibold text-violet-600 hover:bg-violet-500 hover:text-white disabled:opacity-30 dark:bg-violet-950/50 dark:text-violet-300">升级</button>
                      <button @click="removeNode(n)" class="rounded-lg bg-rose-50 px-2.5 py-1 font-semibold text-rose-600 hover:bg-rose-500 hover:text-white dark:bg-rose-950/50 dark:text-rose-300">移除</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- 3. GLOBAL CLIENTS VIEW -->
        <div v-else-if="page === 'clients'" class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
            <div class="flex flex-wrap items-center gap-2.5">
              <div class="relative">
                <Search class="absolute left-3 top-2.5 h-3.5 w-3.5 text-slate-400" />
                <input v-model="clientSearch" placeholder="搜索备注 / IP / 版本 / 节点..." class="w-64 rounded-xl border border-slate-200 bg-slate-50 pl-8 pr-3 py-2 text-xs outline-none focus:border-brand-500 focus:bg-white dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
              <select v-model="clientNodeFilter" class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-semibold dark:border-slate-700 dark:bg-slate-800 dark:text-white">
                <option value="">全部节点</option>
                <option v-for="n in nodes" :key="n.id" :value="String(n.id)">{{ n.name }}</option>
              </select>
              <label class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-slate-300 cursor-pointer">
                <input type="checkbox" v-model="clientOnlineOnly" class="accent-brand-500" /> 仅看在线
              </label>
            </div>
            <div class="text-xs text-slate-500">共 <b>{{ filteredClients.length }}</b> 条客户端记录</div>
          </div>

          <div class="overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-card dark:border-slate-800 dark:bg-slate-900">
            <div class="overflow-x-auto">
              <table class="w-full text-left text-xs">
                <thead class="border-b border-slate-100 bg-slate-50/70 text-slate-400 dark:border-slate-800 dark:bg-slate-950/40">
                  <tr>
                    <th class="py-3 px-4 font-semibold">所属节点</th>
                    <th class="py-3 px-3 font-semibold">ID / 备注</th>
                    <th class="py-3 px-3 font-semibold">版本</th>
                    <th class="py-3 px-3 font-semibold">状态</th>
                    <th class="py-3 px-3 font-semibold">当前连接</th>
                    <th class="py-3 px-3 font-semibold">出口 / 内网地址</th>
                    <th class="py-3 px-3 font-semibold">实时速率</th>
                    <th class="py-3 px-3 font-semibold">累计流量 (入/出)</th>
                    <th class="py-3 px-4 font-semibold text-right">操作</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
                  <tr v-for="c in filteredClients" :key="`${c.node_id}-${c.client_id}`" class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40">
                    <td class="py-3 px-4">
                      <div class="font-bold text-slate-800 dark:text-white">{{ c.node_name }}</div>
                      <div class="font-mono text-[10px] text-slate-400">{{ c.node_host }}</div>
                    </td>
                    <td class="py-3 px-3">
                      <span class="font-mono font-bold">#{{ c.client_id }}</span>
                      <span class="ml-1.5 text-slate-600 dark:text-slate-300">{{ c.remark || '-' }}</span>
                    </td>
                    <td class="py-3 px-3 font-mono">
                      <span>{{ c.version || '-' }}</span>
                      <span v-if="c.outdated" class="ml-1 rounded bg-amber-100 px-1.5 py-0.5 text-[10px] font-bold text-amber-700">旧版</span>
                    </td>
                    <td class="py-3 px-3">
                      <span class="rounded-full px-2 py-0.5 text-[11px] font-semibold" :class="c.is_connect ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300' : 'bg-slate-100 text-slate-400 dark:bg-slate-800'">
                        {{ c.is_connect ? '在线' : '离线' }}
                      </span>
                    </td>
                    <td class="py-3 px-3 font-mono font-bold text-brand-600 dark:text-brand-400">{{ c.now_conn }}</td>
                    <td class="py-3 px-3 font-mono text-slate-500">{{ c.addr }} <span v-if="c.local_addr">/ {{ c.local_addr }}</span></td>
                    <td class="py-3 px-3 font-mono">{{ fmtRate(c.now_rate) }}</td>
                    <td class="py-3 px-3 font-mono text-slate-500">{{ fmtBytes(c.inlet_flow) }} / {{ fmtBytes(c.export_flow) }}</td>
                    <td class="py-3 px-4 text-right">
                      <button v-if="c.is_connect" @click="pushGlobalNPC(c)" class="rounded-lg bg-brand-50 px-2.5 py-1 text-[11px] font-semibold text-brand-600 hover:bg-brand-500 hover:text-white dark:bg-brand-950/60 dark:text-brand-300">推送更新</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- 4. UPDATES & TASKS CENTER -->
        <div v-else-if="page === 'updates'" class="space-y-5">
          <!-- Rolling Upgrade Banner -->
          <div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card dark:border-slate-800 dark:bg-slate-900">
            <div>
              <h3 class="text-base font-extrabold text-slate-900 dark:text-white">NPS 服务端全网版本矩阵与灰度滚动升级</h3>
              <p class="mt-1 text-xs text-slate-500">
                最新 Release: <span class="font-mono font-bold text-brand-600 dark:text-brand-400">{{ overview?.latest_version || '检查中' }}</span> · 滚动升级会逐台拉取镜像、保持 <code class="rounded bg-slate-100 px-1 dark:bg-slate-800">network_mode: host</code> 重建并校验健康后才进入下一台。
              </p>
            </div>
            <button @click="startRolling" class="inline-flex items-center gap-2 rounded-xl bg-gradient-to-r from-brand-500 to-violet-600 px-4 py-2.5 text-xs font-bold text-white shadow-md hover:brightness-105">
              <ArrowUpCircle class="h-4 w-4" /> 一键全网灰度滚动升级
            </button>
          </div>

          <!-- NPS Server Versions -->
          <div class="grid grid-cols-1 gap-3.5 md:grid-cols-3">
            <div v-for="n in nodes" :key="n.id" class="flex items-center justify-between rounded-2xl border border-slate-200/80 bg-white p-4 shadow-card dark:border-slate-800 dark:bg-slate-900">
              <div>
                <div class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full" :class="n.online ? 'bg-emerald-500' : 'bg-rose-500'"></span>
                  <span class="text-sm font-bold text-slate-900 dark:text-white">{{ n.name }}</span>
                </div>
                <div class="mt-1 font-mono text-xs text-slate-400">{{ n.host }} · 当前 v{{ n.version || '--' }}</div>
              </div>
              <button @click="triggerNodeAction(n, 'upgrade')" :disabled="!n.has_ssh_secret" class="rounded-xl border border-brand-200 bg-brand-50 px-3 py-1.5 text-xs font-bold text-brand-600 hover:bg-brand-500 hover:text-white disabled:opacity-35 dark:border-brand-900/50 dark:bg-brand-950/50 dark:text-brand-300">
                {{ n.has_update ? '立即升级' : '重建/更新' }}
              </button>
            </div>
          </div>

          <!-- Tasks History -->
          <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card dark:border-slate-800 dark:bg-slate-900">
            <div class="mb-4 flex items-center justify-between">
              <h3 class="text-sm font-extrabold text-slate-900 dark:text-white">部署与升级任务记录</h3>
              <button @click="loadTasks" class="rounded-xl border border-slate-200 px-3 py-1 text-xs font-semibold text-slate-600 hover:text-brand-600 dark:border-slate-700 dark:text-slate-300">刷新</button>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-left text-xs">
                <thead class="border-b border-slate-100 text-slate-400 dark:border-slate-800">
                  <tr>
                    <th class="py-2.5 px-3 font-semibold">类型</th>
                    <th class="py-2.5 px-3 font-semibold">目标节点</th>
                    <th class="py-2.5 px-3 font-semibold">状态</th>
                    <th class="py-2.5 px-3 font-semibold">进度 / 结果</th>
                    <th class="py-2.5 px-3 font-semibold">开始时间</th>
                    <th class="py-2.5 px-3 font-semibold text-right">日志</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
                  <tr v-for="t in tasks" :key="t.id">
                    <td class="py-3 px-3 font-semibold">{{ taskTypeLabel(t.type) }}</td>
                    <td class="py-3 px-3">{{ t.node_name }} <span class="font-mono text-slate-400">({{ t.target_host }})</span></td>
                    <td class="py-3 px-3">
                      <span class="rounded-full px-2 py-0.5 text-[11px] font-semibold" :class="t.status === 'success' ? 'bg-emerald-50 text-emerald-700' : t.status === 'failed' ? 'bg-rose-50 text-rose-700' : 'bg-brand-50 text-brand-700'">
                        {{ t.status === 'success' ? '成功' : t.status === 'failed' ? '失败' : '运行中' }}
                      </span>
                    </td>
                    <td class="py-3 px-3 text-slate-500">{{ t.message || t.step_title }}</td>
                    <td class="py-3 px-3 font-mono text-slate-400">{{ fmtDateTime(t.started_at) }}</td>
                    <td class="py-3 px-3 text-right">
                      <button @click="watchingTaskId = t.id" class="rounded-lg bg-slate-100 px-2.5 py-1 font-semibold text-slate-600 hover:bg-brand-500 hover:text-white dark:bg-slate-800 dark:text-slate-200">查看终端</button>
                    </td>
                  </tr>
                  <tr v-if="!tasks.length"><td colspan="6" class="py-8 text-center text-slate-400">暂无任务执行记录</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- 5. EVENTS & SETTINGS -->
        <div v-else-if="page === 'events'" class="grid grid-cols-1 gap-5 xl:grid-cols-12">
          <!-- Events Feed -->
          <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card xl:col-span-7 dark:border-slate-800 dark:bg-slate-900">
            <div class="mb-4 flex items-center justify-between">
              <h3 class="text-sm font-extrabold text-slate-900 dark:text-white">告警与操作审计日志</h3>
              <div class="flex rounded-xl bg-slate-100 p-1 text-[11px] dark:bg-slate-800">
                <button v-for="c in eventCategories" :key="c.key" @click="loadEvents(c.key)"
                  :class="eventCat === c.key ? 'bg-brand-500 text-white' : 'text-slate-500'"
                  class="rounded-lg px-2.5 py-1 font-semibold">{{ c.label }}</button>
              </div>
            </div>
            <div class="space-y-2.5 max-h-[620px] overflow-y-auto pr-1">
              <div v-for="ev in events" :key="ev.id" class="flex items-start gap-3 rounded-xl border border-slate-100 bg-slate-50/70 p-3.5 dark:border-slate-800 dark:bg-slate-800/40">
                <span class="mt-1 h-2.5 w-2.5 shrink-0 rounded-full" :class="eventDot(ev.level)"></span>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center justify-between gap-2">
                    <span class="text-xs font-bold text-slate-900 dark:text-white">{{ ev.title }}</span>
                    <span class="shrink-0 font-mono text-[10px] text-slate-400">{{ fmtDateTime(ev.created_at) }}</span>
                  </div>
                  <div class="mt-0.5 text-xs text-slate-500">{{ ev.detail }}</div>
                </div>
              </div>
              <div v-if="!events.length" class="py-12 text-center text-xs text-slate-400">暂无记录</div>
            </div>
          </div>

          <!-- Settings + Password -->
          <div class="space-y-5 xl:col-span-5">
            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card dark:border-slate-800 dark:bg-slate-900">
              <h3 class="mb-4 text-sm font-extrabold text-slate-900 dark:text-white">监控采集与告警阈值设置</h3>
              <form @submit.prevent="saveSettings" class="space-y-3.5 text-xs">
                <div class="grid grid-cols-2 gap-3">
                  <div>
                    <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">采集间隔 (秒)</label>
                    <input v-model.number="settings.poll_interval_sec" type="number" min="5" max="300" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                  </div>
                  <div>
                    <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">采样保留天数</label>
                    <input v-model.number="settings.retention_days" type="number" min="7" max="365" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                  </div>
                </div>
                <div>
                  <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">默认安装 NPS 镜像</label>
                  <input v-model="settings.default_image" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
                <div class="grid grid-cols-3 gap-2.5">
                  <div>
                    <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">CPU 告警 (%)</label>
                    <input v-model.number="settings.cpu_alert_threshold" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                  </div>
                  <div>
                    <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">内存告警 (%)</label>
                    <input v-model.number="settings.mem_alert_threshold" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                  </div>
                  <div>
                    <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">TTFB 告警 (ms)</label>
                    <input v-model.number="settings.ttfb_alert_ms" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                  </div>
                </div>
                <div>
                  <label class="mb-1 flex items-center justify-between font-semibold text-slate-600 dark:text-slate-300">
                    <span>告警 Webhook（钉钉 / 企微 / 飞书）</span>
                    <label class="flex items-center gap-1 cursor-pointer"><input type="checkbox" v-model="settings.webhook_enabled" class="accent-brand-500" /> 启用</label>
                  </label>
                  <div class="flex gap-2">
                    <input v-model="settings.webhook_url" placeholder="https://oapi.dingtalk.com/robot/send?access_token=..." class="flex-1 rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                    <button type="button" @click="testWebhook" class="rounded-xl border border-slate-200 px-3 py-2 font-semibold text-slate-600 hover:border-brand-400 hover:text-brand-600 dark:border-slate-700 dark:text-slate-300">测试</button>
                  </div>
                </div>
                <button type="submit" class="w-full rounded-xl bg-brand-500 py-2.5 text-xs font-bold text-white shadow-sm hover:bg-brand-600">保存系统设置</button>
              </form>
            </div>

            <div class="rounded-2xl border border-slate-200/80 bg-white p-5 shadow-card dark:border-slate-800 dark:bg-slate-900">
              <h3 class="mb-3.5 text-sm font-extrabold text-slate-900 dark:text-white">修改主控管理员密码</h3>
              <form @submit.prevent="changePass" class="space-y-3 text-xs">
                <input v-model="pwForm.old_password" type="password" required placeholder="当前密码" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                <input v-model="pwForm.new_password" type="password" required minlength="6" placeholder="新密码（至少 6 位）" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                <button type="submit" class="w-full rounded-xl border border-slate-200 bg-slate-900 py-2.5 font-bold text-white hover:bg-slate-800 dark:border-slate-700 dark:bg-brand-600">更新密码</button>
              </form>
            </div>
          </div>
        </div>
      </main>
    </div>

    <!-- Drawers & Modals -->
    <DeployDrawer
      :open="deployOpen"
      :initial-mode="deployMode"
      :default-image="settings.default_image"
      :default-compose-dir="settings.default_compose_dir"
      @close="deployOpen = false"
      @completed="loadAll"
    />
    <EditNodeModal :node="editingNode" @close="editingNode = null" @saved="loadAll" />
    <TaskModal :task-id="watchingTaskId" @close="watchingTaskId = null" @done="loadAll" />

    <!-- Toast -->
    <div v-if="toast" class="fixed bottom-5 right-5 z-50 rounded-xl bg-slate-900 px-4 py-2.5 text-xs font-semibold text-white shadow-xl dark:bg-brand-600">
      {{ toast }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import {
  Activity, ArrowUpCircle, Bell, DownloadCloud, Gauge, HardDrive, Layers,
  LayoutDashboard, Loader2, LogOut, Menu, Monitor, Moon, Pencil, Plus,
  RefreshCw, Rocket, RotateCw, Search, Server, Sun
} from 'lucide-vue-next'
import {
  api, fmtBytes, fmtDateTime, fmtRate, nodePanelUrl,
  type CompareResponse, type EventItem, type NodeItem, type OverviewResponse,
  type RemoteClient, type SettingsItem, type TaskItem
} from './api'
import EChart from './components/EChart.vue'
import Sparkline from './components/Sparkline.vue'
import DeployDrawer from './components/DeployDrawer.vue'
import EditNodeModal from './components/EditNodeModal.vue'
import TaskModal from './components/TaskModal.vue'
import NodeDetail from './components/NodeDetail.vue'

const authed = ref(false)
const username = ref('admin')
const appVersion = ref('1.0.0')
const loginForm = reactive({ username: 'admin', password: '' })
const loggingIn = ref(false)
const loginErr = ref('')

const page = ref<'dashboard' | 'nodes' | 'clients' | 'updates' | 'events'>('dashboard')
const sidebarOpen = ref(false)
const isDark = ref(localStorage.getItem('nps_center_theme') === 'dark')
const viewMode = ref<'cards' | 'table'>('cards')
const refreshing = ref(false)
const toast = ref('')

const overview = ref<OverviewResponse | null>(null)
const compareData = ref<CompareResponse | null>(null)
const compareRange = ref('today')
const compareMetric = ref('bandwidth')
const allClients = ref<RemoteClient[]>([])
const tasks = ref<TaskItem[]>([])
const events = ref<EventItem[]>([])
const eventCat = ref('all')

const settings = reactive<SettingsItem>({
  poll_interval_sec: 15,
  default_image: 'ghcr.nju.edu.cn/1091062720/nps:latest',
  default_compose_dir: '/opt/nps',
  cpu_alert_threshold: 90,
  mem_alert_threshold: 90,
  ttfb_alert_ms: 2500,
  webhook_url: '',
  webhook_enabled: false,
  retention_days: 40,
})
const pwForm = reactive({ old_password: '', new_password: '' })

const selectedNode = ref<NodeItem | null>(null)
const editingNode = ref<NodeItem | null>(null)
const deployOpen = ref(false)
const deployMode = ref<'install' | 'import'>('install')
const watchingTaskId = ref<string | null>(null)

const nodeSearch = ref('')
const nodeGroup = ref('')
const clientSearch = ref('')
const clientNodeFilter = ref('')
const clientOnlineOnly = ref(false)

let pollTimer: number | null = null

const nodes = computed(() => overview.value?.nodes || [])
const nodeGroups = computed(() => Array.from(new Set(nodes.value.map((n) => n.group_name).filter(Boolean))))
const filteredNodes = computed(() =>
  nodes.value.filter((n) => {
    if (nodeGroup.value && n.group_name !== nodeGroup.value) return false
    const q = nodeSearch.value.trim().toLowerCase()
    if (!q) return true
    return n.name.toLowerCase().includes(q) || n.host.toLowerCase().includes(q) || n.group_name.toLowerCase().includes(q)
  })
)
const filteredClients = computed(() =>
  allClients.value.filter((c) => {
    if (clientNodeFilter.value && String(c.node_id) !== clientNodeFilter.value) return false
    if (clientOnlineOnly.value && !c.is_connect) return false
    const q = clientSearch.value.trim().toLowerCase()
    if (!q) return true
    return (
      (c.remark || '').toLowerCase().includes(q) ||
      (c.node_name || '').toLowerCase().includes(q) ||
      (c.addr || '').toLowerCase().includes(q) ||
      (c.version || '').toLowerCase().includes(q)
    )
  })
)

const navItems = computed(() => [
  { key: 'dashboard' as const, label: '全局总览', icon: LayoutDashboard, badge: '' },
  { key: 'nodes' as const, label: '节点管理', icon: Server, badge: String(nodes.value.length || '') },
  { key: 'clients' as const, label: '全网客户端', icon: Monitor, badge: String(overview.value?.summary.clients_online || '') },
  { key: 'updates' as const, label: '更新中心', icon: ArrowUpCircle, badge: overview.value?.summary.nodes_outdated ? `${overview.value.summary.nodes_outdated}` : '' },
  { key: 'events' as const, label: '告警与设置', icon: Bell, badge: '' },
])

const currentNavTitle = computed(() => navItems.value.find((i) => i.key === page.value)?.label || '全局总览')
const compareMetrics = [
  { key: 'bandwidth', label: '带宽' },
  { key: 'cpu', label: 'CPU' },
  { key: 'mem', label: '内存' },
  { key: 'conns', label: '连接数' },
  { key: 'ttfb', label: 'TTFB' },
]
const eventCategories = [
  { key: 'all', label: '全部' },
  { key: 'alert', label: '告警' },
  { key: 'deploy', label: '部署' },
  { key: 'upgrade', label: '升级' },
  { key: 'audit', label: '审计' },
]

function showToast(msg: string) {
  toast.value = msg
  window.setTimeout(() => { if (toast.value === msg) toast.value = '' }, 2800)
}

function applyTheme() {
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('nps_center_theme', isDark.value ? 'dark' : 'light')
}
function toggleDark() {
  isDark.value = !isDark.value
  applyTheme()
}

function openDeploy(m: 'install' | 'import') {
  deployMode.value = m
  deployOpen.value = true
}

function switchPage(p: typeof page.value) {
  page.value = p
  selectedNode.value = null
  sidebarOpen.value = false
  if (p === 'clients') loadClients()
  if (p === 'updates') loadTasks()
  if (p === 'events') { loadEvents(eventCat.value); loadSettings() }
}

function barColor(pct: number) {
  if (pct >= 85) return 'bg-rose-500'
  if (pct >= 65) return 'bg-amber-500'
  return 'bg-gradient-to-r from-brand-500 to-cyan-500'
}

function eventDot(level: string) {
  if (level === 'error') return 'bg-rose-500'
  if (level === 'warning') return 'bg-amber-500'
  if (level === 'success') return 'bg-emerald-500'
  return 'bg-brand-500'
}

function taskTypeLabel(t: string) {
  return ({ install: 'SSH 安装', upgrade: '节点升级', restart: '容器重启', rolling_upgrade: '灰度滚动升级' } as any)[t] || t
}

const palette = ['#4f6ef7', '#10b981', '#f59e0b', '#8b5cf6', '#06b6d4', '#f43f5e']
const compareChartOpt = computed(() => {
  const d = compareData.value
  const axisC = isDark.value ? '#94a3b8' : '#64748b'
  const splitC = isDark.value ? '#1e293b' : '#edf1f7'
  return {
    tooltip: {
      trigger: 'axis',
      formatter: (params: any[]) => {
        if (!params?.length) return ''
        const fmtVal = (v: number) => {
          if (compareMetric.value === 'bandwidth') return fmtRate(v)
          if (compareMetric.value === 'cpu' || compareMetric.value === 'mem') return `${v.toFixed(1)}%`
          if (compareMetric.value === 'ttfb') return `${Math.round(v)} ms`
          return String(Math.round(v))
        }
        return params[0].axisValue + '<br/>' + params.map((p) => `${p.marker} ${p.seriesName}: <b>${fmtVal(p.value)}</b>`).join('<br/>')
      },
    },
    legend: { top: 0, right: 0, textStyle: { color: axisC, fontSize: 11 } },
    grid: { left: 10, right: 12, top: 34, bottom: 6, containLabel: true },
    xAxis: { type: 'category', boundaryGap: false, data: d?.labels || [], axisLabel: { color: axisC, fontSize: 11 }, axisLine: { lineStyle: { color: splitC } } },
    yAxis: {
      type: 'value',
      axisLabel: {
        color: axisC,
        fontSize: 11,
        formatter: (v: number) => {
          if (compareMetric.value === 'bandwidth') return fmtBytes(v)
          if (compareMetric.value === 'cpu' || compareMetric.value === 'mem') return `${v}%`
          if (compareMetric.value === 'ttfb') return `${v}ms`
          return String(v)
        },
      },
      splitLine: { lineStyle: { color: splitC, type: 'dashed' } },
    },
    series: (d?.series || []).map((s, idx) => ({
      name: s.node_name,
      type: 'line',
      smooth: 0.35,
      showSymbol: false,
      lineStyle: { width: 2.3, color: palette[idx % palette.length] },
      itemStyle: { color: palette[idx % palette.length] },
      data: s.values,
    })),
  }
})

async function doLogin() {
  loggingIn.value = true
  loginErr.value = ''
  try {
    const res = await api.login(loginForm.username, loginForm.password)
    authed.value = true
    username.value = res.username
    appVersion.value = res.version
    loginForm.password = ''
    await initConsole()
  } catch (e: any) {
    loginErr.value = e.message || '登录失败'
  } finally {
    loggingIn.value = false
  }
}

async function doLogout() {
  await api.logout().catch(() => {})
  authed.value = false
  stopTimer()
}

async function loadOverview() {
  const res = await api.overview()
  overview.value = res
  if (selectedNode.value) {
    const updated = res.nodes.find((n) => n.id === selectedNode.value?.id)
    if (updated) selectedNode.value = updated
  }
}

async function loadCompare(rng = compareRange.value, met = compareMetric.value) {
  compareRange.value = rng
  compareMetric.value = met
  try {
    compareData.value = await api.compare(rng, met)
  } catch {}
}

async function loadClients() {
  try {
    const res = await api.allClients()
    allClients.value = res.clients || []
  } catch {}
}

async function loadTasks() {
  try {
    const res = await api.listTasks()
    tasks.value = res.tasks || []
  } catch {}
}

async function loadEvents(cat = eventCat.value) {
  eventCat.value = cat
  try {
    const res = await api.listEvents(cat)
    events.value = res.events || []
  } catch {}
}

async function loadSettings() {
  try {
    const res = await api.getSettings()
    Object.assign(settings, res.settings)
  } catch {}
}

async function loadAll() {
  await Promise.all([loadOverview(), loadCompare(), loadClients(), loadTasks()])
}

async function forceRefresh() {
  refreshing.value = true
  try {
    await api.pollNow()
    await new Promise((r) => setTimeout(r, 800))
    await loadAll()
    showToast('已触发全节点即时采集')
  } finally {
    refreshing.value = false
  }
}

async function triggerNodeAction(n: NodeItem, action: 'upgrade' | 'restart') {
  const label = action === 'upgrade' ? '升级镜像并无损重建' : '重启容器'
  if (!confirm(`确定对节点「${n.name} (${n.host})」执行${label}吗？`)) return
  try {
    const res = action === 'upgrade' ? await api.upgradeNode(n.id) : await api.restartNode(n.id)
    watchingTaskId.value = res.task.id
  } catch (e: any) {
    showToast(e.message || '操作失败')
  }
}

async function startRolling() {
  if (!confirm('将按顺序逐台升级所有已托管 SSH 的 NPS 节点（每台校验健康后再升下一台），确定开始？')) return
  try {
    const res = await api.rollingUpgrade([])
    watchingTaskId.value = res.task.id
  } catch (e: any) {
    showToast(e.message || '发起失败')
  }
}

async function removeNode(n: NodeItem) {
  if (!confirm(`仅从主控列表移除「${n.name}」，不会停止远端 NPS 容器。确定移除？`)) return
  await api.deleteNode(n.id)
  showToast('节点已移除')
  await loadAll()
}

async function pushGlobalNPC(c: RemoteClient) {
  if (!confirm(`确定向「${c.node_name}」的客户端 #${c.client_id} (${c.remark || '无备注'}) 推送最新 NPC 更新？`)) return
  try {
    const res = await api.pushNPCUpdate(c.node_id, c.client_id)
    showToast(res.msg || '更新指令已下发')
  } catch (e: any) {
    showToast(e.message || '下发失败')
  }
}

async function saveSettings() {
  try {
    await api.saveSettings({ ...settings })
    showToast('系统设置已保存')
  } catch (e: any) {
    showToast(e.message || '保存失败')
  }
}

async function testWebhook() {
  try {
    const res = await api.testWebhook(settings.webhook_url)
    showToast(`测试通知发送成功 (HTTP ${res.http_status})`)
  } catch (e: any) {
    showToast(e.message || 'Webhook 测试失败')
  }
}

async function changePass() {
  try {
    await api.changePassword(pwForm.old_password, pwForm.new_password)
    pwForm.old_password = ''
    pwForm.new_password = ''
    showToast('管理员密码已更新')
  } catch (e: any) {
    showToast(e.message || '修改密码失败')
  }
}

function stopTimer() {
  if (pollTimer) { window.clearInterval(pollTimer); pollTimer = null }
}

async function initConsole() {
  await loadSettings()
  await loadAll()
  stopTimer()
  pollTimer = window.setInterval(() => {
    if (authed.value && !document.hidden) {
      loadOverview().catch(() => {})
      if (page.value === 'dashboard') loadCompare().catch(() => {})
    }
  }, 15000)
}

onMounted(async () => {
  applyTheme()
  window.addEventListener('nps-unauthorized', () => {
    authed.value = false
    stopTimer()
  })
  try {
    const me = await api.me()
    authed.value = true
    username.value = me.username
    appVersion.value = me.version
    await initConsole()
  } catch {
    authed.value = false
  }
})

onBeforeUnmount(() => stopTimer())
</script>
