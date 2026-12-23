<template>
  <div v-if="open" class="fixed inset-0 z-50 flex justify-end bg-slate-950/55 backdrop-blur-sm" @click.self="$emit('close')">
    <div class="relative flex h-full w-full max-w-2xl flex-col bg-white shadow-2xl dark:bg-slate-900 border-l border-slate-200/80 dark:border-slate-800">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-slate-200/80 px-6 py-4 dark:border-slate-800">
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br from-brand-500 to-violet-500 text-white shadow-md">
            <Rocket v-if="mode === 'install'" class="h-5 w-5" />
            <PlusCircle v-else class="h-5 w-5" />
          </div>
          <div>
            <h3 class="text-base font-bold text-slate-900 dark:text-white">
              {{ mode === 'install' ? 'SSH 一键快速安装 NPS 服务端' : '导入已有 NPS 节点' }}
            </h3>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              {{ mode === 'install' ? '填写服务器 IP 与 SSH 密码，自动安装 Docker、配置并纳管监控' : '支持 SSH 自动读取配置或 API 直连纳管' }}
            </p>
          </div>
        </div>
        <button @click="$emit('close')" class="rounded-xl p-2 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800">
          <X class="h-5 w-5" />
        </button>
      </div>

      <!-- Mode Switcher (only before task starts) -->
      <div v-if="!activeTask" class="flex gap-2 border-b border-slate-100 bg-slate-50/70 px-6 py-2.5 dark:border-slate-800 dark:bg-slate-950/50">
        <button
          @click="mode = 'install'"
          :class="mode === 'install' ? 'bg-brand-500 text-white shadow-sm' : 'text-slate-600 hover:bg-white dark:text-slate-300 dark:hover:bg-slate-800'"
          class="flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition"
        >
          <Rocket class="h-3.5 w-3.5" /> 全新安装 NPS (SSH)
        </button>
        <button
          @click="mode = 'import'"
          :class="mode === 'import' ? 'bg-brand-500 text-white shadow-sm' : 'text-slate-600 hover:bg-white dark:text-slate-300 dark:hover:bg-slate-800'"
          class="flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-semibold transition"
        >
          <DownloadCloud class="h-3.5 w-3.5" /> 导入已有节点
        </button>
      </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto px-6 py-5">
        <!-- LIVE INSTALL TERMINAL VIEW -->
        <div v-if="activeTask" class="space-y-4">
          <!-- Step progress -->
          <div class="rounded-2xl border border-slate-200/80 bg-slate-50/70 p-4 dark:border-slate-800 dark:bg-slate-950/60">
            <div class="flex items-center justify-between text-xs font-semibold mb-2.5">
              <span class="flex items-center gap-2 text-slate-700 dark:text-slate-200">
                <Loader2 v-if="activeTask.status === 'running'" class="h-4 w-4 animate-spin text-brand-500" />
                <CheckCircle2 v-else-if="activeTask.status === 'success'" class="h-4 w-4 text-emerald-500" />
                <AlertCircle v-else class="h-4 w-4 text-rose-500" />
                {{ activeTask.step_title || '正在准备执行...' }}
              </span>
              <span class="text-slate-500">步骤 {{ activeTask.current_step }}/{{ activeTask.total_steps }}</span>
            </div>
            <div class="h-2 w-full overflow-hidden rounded-full bg-slate-200 dark:bg-slate-800">
              <div
                class="h-full rounded-full transition-all duration-500"
                :class="activeTask.status === 'failed' ? 'bg-rose-500' : activeTask.status === 'success' ? 'bg-emerald-500' : 'bg-gradient-to-r from-brand-500 to-violet-500'"
                :style="{ width: `${Math.min(100, Math.round((activeTask.current_step / Math.max(activeTask.total_steps, 1)) * 100))}%` }"
              ></div>
            </div>
          </div>

          <!-- Success result credential card -->
          <div v-if="parsedResult && activeTask.status === 'success'" class="rounded-2xl border border-emerald-200 bg-emerald-50/80 p-4 dark:border-emerald-900/60 dark:bg-emerald-950/30">
            <div class="flex items-center justify-between mb-3">
              <div class="flex items-center gap-2 text-sm font-bold text-emerald-800 dark:text-emerald-300">
                <CheckCircle2 class="h-4 w-4" /> 部署成功并已纳管！
              </div>
              <a :href="parsedResult.web_url" target="_blank" class="inline-flex items-center gap-1 rounded-lg bg-emerald-600 px-3 py-1 text-xs font-semibold text-white hover:bg-emerald-700">
                打开管理后台 <ExternalLink class="h-3 w-3" />
              </a>
            </div>
            <div class="grid grid-cols-2 gap-2.5 text-xs">
              <div class="rounded-xl bg-white/80 p-2.5 dark:bg-slate-900/80">
                <div class="text-slate-400">管理面板地址</div>
                <div class="mt-0.5 font-mono font-semibold text-slate-800 dark:text-slate-100 select-all">{{ parsedResult.web_url }}</div>
              </div>
              <div class="rounded-xl bg-white/80 p-2.5 dark:bg-slate-900/80">
                <div class="text-slate-400">桥接端口 (TCP / TLS)</div>
                <div class="mt-0.5 font-mono font-semibold text-slate-800 dark:text-slate-100">{{ parsedResult.bridge_port }} / {{ parsedResult.tls_bridge_port }}</div>
              </div>
              <div class="rounded-xl bg-white/80 p-2.5 dark:bg-slate-900/80">
                <div class="text-slate-400">后台账号 / 密码</div>
                <div class="mt-0.5 font-mono font-semibold text-slate-800 dark:text-slate-100 select-all">{{ parsedResult.web_username }} / {{ parsedResult.web_password }}</div>
              </div>
              <div class="rounded-xl bg-white/80 p-2.5 dark:bg-slate-900/80">
                <div class="text-slate-400">API Auth Key</div>
                <div class="mt-0.5 font-mono font-semibold text-slate-800 dark:text-slate-100 select-all">{{ parsedResult.auth_key }}</div>
              </div>
            </div>
          </div>

          <!-- Failure banner -->
          <div v-if="activeTask.status === 'failed'" class="rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-medium text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/30 dark:text-rose-300">
            {{ activeTask.message }}
          </div>

          <!-- Live Dark Terminal -->
          <div class="overflow-hidden rounded-2xl border border-slate-800 bg-[#0b1222] shadow-lg">
            <div class="flex items-center justify-between border-b border-slate-800/90 bg-slate-900/80 px-4 py-2">
              <div class="flex items-center gap-1.5">
                <span class="h-2.5 w-2.5 rounded-full bg-rose-500/80"></span>
                <span class="h-2.5 w-2.5 rounded-full bg-amber-500/80"></span>
                <span class="h-2.5 w-2.5 rounded-full bg-emerald-500/80"></span>
                <span class="ml-2 font-mono text-[11px] text-slate-400">SSH Deploy Stream · {{ activeTask.target_host }}</span>
              </div>
              <span class="font-mono text-[11px] text-slate-500">{{ logLines.length }} 行</span>
            </div>
            <pre ref="termRef" class="h-[380px] overflow-y-auto p-4 font-mono text-xs leading-6 text-slate-200 whitespace-pre-wrap break-all">{{ logLines.join('\n') || '等待输出...' }}</pre>
          </div>
        </div>

        <!-- INSTALL FORM -->
        <form v-else-if="mode === 'install'" @submit.prevent="submitInstall" class="space-y-5">
          <div v-if="errorMsg" class="rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300">
            {{ errorMsg }}
          </div>

          <div class="space-y-3">
            <div class="text-xs font-bold uppercase tracking-wider text-slate-400">1. 服务器连接信息</div>
            <div class="grid grid-cols-2 gap-3">
              <div>
                <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">节点名称</label>
                <input v-model="installForm.name" placeholder="例如：阿里云杭州节点" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm outline-none focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
              <div>
                <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">分组标签</label>
                <input v-model="installForm.group_name" placeholder="生产入口" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm outline-none focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
            </div>
            <div class="grid grid-cols-12 gap-3">
              <div class="col-span-6">
                <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">服务器 IP / 域名 <span class="text-rose-500">*</span></label>
                <input v-model="installForm.host" required placeholder="121.41.x.x" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono outline-none focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
              <div class="col-span-3">
                <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">SSH 端口</label>
                <input v-model.number="installForm.ssh_port" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono outline-none focus:border-brand-500 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
              <div class="col-span-3">
                <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">用户名</label>
                <input v-model="installForm.ssh_user" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono outline-none focus:border-brand-500 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
            </div>

            <div class="flex items-center gap-3 pt-1">
              <label class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-slate-300 cursor-pointer">
                <input type="radio" value="password" v-model="installForm.ssh_auth_type" class="accent-brand-500" /> 密码登录
              </label>
              <label class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-slate-300 cursor-pointer">
                <input type="radio" value="key" v-model="installForm.ssh_auth_type" class="accent-brand-500" /> SSH 私钥登录
              </label>
            </div>

            <div v-if="installForm.ssh_auth_type === 'password'">
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">SSH 密码 <span class="text-rose-500">*</span></label>
              <input v-model="installForm.ssh_password" type="password" required placeholder="输入服务器 root 密码" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm outline-none focus:border-brand-500 focus:ring-2 focus:ring-brand-500/20 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
            </div>
            <div v-else>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">SSH 私钥内容 <span class="text-rose-500">*</span></label>
              <textarea v-model="installForm.ssh_private_key" rows="4" required placeholder="-----BEGIN OPENSSH PRIVATE KEY-----" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-mono outline-none focus:border-brand-500 dark:border-slate-700 dark:bg-slate-800 dark:text-white"></textarea>
            </div>

            <label class="flex items-center gap-2 rounded-xl border border-slate-200/80 bg-slate-50 px-3 py-2.5 text-xs text-slate-600 dark:border-slate-800 dark:bg-slate-800/50 dark:text-slate-300 cursor-pointer">
              <input type="checkbox" v-model="installForm.save_ssh_secret" class="h-4 w-4 rounded accent-brand-500" />
              <span>使用 AES-256-GCM 加密保存 SSH 凭据（开启后支持一键远程升级、重启和查看容器日志）</span>
            </label>
          </div>

          <!-- Advanced collapsible -->
          <div class="rounded-2xl border border-slate-200/80 dark:border-slate-800">
            <button type="button" @click="showAdv = !showAdv" class="flex w-full items-center justify-between px-4 py-3 text-xs font-bold text-slate-700 dark:text-slate-200">
              <span class="flex items-center gap-2"><SlidersHorizontal class="h-3.5 w-3.5 text-brand-500" /> 2. NPS 端口、镜像与认证参数（默认已配好）</span>
              <ChevronDown class="h-4 w-4 transition" :class="showAdv ? 'rotate-180' : ''" />
            </button>
            <div v-show="showAdv" class="space-y-3 border-t border-slate-100 px-4 py-4 dark:border-slate-800">
              <div class="grid grid-cols-3 gap-3">
                <div>
                  <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">管理端口</label>
                  <input v-model.number="installForm.web_port" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">TCP 桥接端口</label>
                  <input v-model.number="installForm.bridge_port" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">TLS 桥接端口</label>
                  <input v-model.number="installForm.tls_bridge_port" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
              </div>
              <div class="grid grid-cols-2 gap-3">
                <div>
                  <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">Docker 镜像</label>
                  <input v-model="installForm.image" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">部署目录</label>
                  <input v-model="installForm.compose_dir" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
              </div>
              <div class="grid grid-cols-3 gap-3">
                <div>
                  <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">后台账号</label>
                  <input v-model="installForm.web_username" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">后台密码（留空随机）</label>
                  <input v-model="installForm.web_password" placeholder="自动生成 12 位" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">Auth Key（留空随机）</label>
                  <input v-model="installForm.auth_key" placeholder="自动生成 16 位" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                </div>
              </div>
              <div>
                <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">业务入口探活 URL（可选，按该节点 IP 解析探测 TTFB）</label>
                <input v-model="installForm.probe_url" placeholder="例如：https://rtsbox.cn/" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
            </div>
          </div>
        </form>

        <!-- IMPORT EXISTING NODE FORM -->
        <form v-else @submit.prevent="submitImport" class="space-y-4">
          <div v-if="errorMsg" class="rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-300">
            {{ errorMsg }}
          </div>

          <div class="grid grid-cols-2 gap-2 rounded-xl bg-slate-100 p-1 dark:bg-slate-800">
            <button type="button" @click="importForm.mode = 'ssh'" :class="importForm.mode === 'ssh' ? 'bg-white text-brand-600 shadow-sm dark:bg-slate-900 dark:text-brand-400' : 'text-slate-500'" class="rounded-lg py-1.5 text-xs font-semibold transition">
              SSH 自动发现配置（推荐）
            </button>
            <button type="button" @click="importForm.mode = 'api'" :class="importForm.mode === 'api' ? 'bg-white text-brand-600 shadow-sm dark:bg-slate-900 dark:text-brand-400' : 'text-slate-500'" class="rounded-lg py-1.5 text-xs font-semibold transition">
              填写 API Auth Key 直连
            </button>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">节点名称</label>
              <input v-model="importForm.name" placeholder="例如：入口节点-201" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">分组</label>
              <input v-model="importForm.group_name" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
            </div>
          </div>

          <div class="grid grid-cols-12 gap-3">
            <div class="col-span-7">
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">节点 IP <span class="text-rose-500">*</span></label>
              <input v-model="importForm.host" required placeholder="121.41.116.201" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
            </div>
            <div v-if="importForm.mode === 'api'" class="col-span-5">
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">管理端口</label>
              <input v-model.number="importForm.web_port" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
            </div>
            <div v-else class="col-span-5">
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">SSH 端口 / 用户</label>
              <div class="flex gap-2">
                <input v-model.number="importForm.ssh_port" type="number" class="w-20 rounded-xl border border-slate-200 bg-white px-2.5 py-2 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
                <input v-model="importForm.ssh_user" class="flex-1 rounded-xl border border-slate-200 bg-white px-2.5 py-2 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
              </div>
            </div>
          </div>

          <div v-if="importForm.mode === 'api'" class="space-y-3">
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">Auth Key <span class="text-rose-500">*</span></label>
              <input v-model="importForm.auth_key" required placeholder="conf/nps.conf 中的 auth_key" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
            </div>
          </div>
          <div v-else class="space-y-3">
            <div class="flex items-center gap-3">
              <label class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-slate-300 cursor-pointer">
                <input type="radio" value="password" v-model="importForm.ssh_auth_type" class="accent-brand-500" /> SSH 密码
              </label>
              <label class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-slate-300 cursor-pointer">
                <input type="radio" value="key" v-model="importForm.ssh_auth_type" class="accent-brand-500" /> SSH 私钥
              </label>
            </div>
            <input v-if="importForm.ssh_auth_type === 'password'" v-model="importForm.ssh_password" type="password" required placeholder="SSH 登录密码" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
            <textarea v-else v-model="importForm.ssh_private_key" rows="4" required placeholder="SSH 私钥内容" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white"></textarea>
            <div>
              <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">Compose 目录（留空自动扫描）</label>
              <input v-model="importForm.compose_dir" placeholder="/www/dk_project/dk_app/nps/nps1" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
            </div>
            <label class="flex items-center gap-2 text-xs text-slate-600 dark:text-slate-300 cursor-pointer">
              <input type="checkbox" v-model="importForm.save_ssh_secret" class="h-4 w-4 accent-brand-500" />
              <span>加密保存 SSH 凭据（用于后续一键升级、重启和查看日志）</span>
            </label>
          </div>

          <div>
            <label class="mb-1 block text-xs font-semibold text-slate-600 dark:text-slate-300">业务入口探活 URL（可选）</label>
            <input v-model="importForm.probe_url" placeholder="https://rtsbox.cn/" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
        </form>
      </div>

      <!-- Footer -->
      <div class="flex items-center justify-end gap-2.5 border-t border-slate-200/80 bg-slate-50/70 px-6 py-3.5 dark:border-slate-800 dark:bg-slate-950/60">
        <template v-if="activeTask">
          <button v-if="activeTask.status !== 'running'" @click="resetAndClose" class="rounded-xl bg-brand-500 px-5 py-2 text-xs font-semibold text-white shadow-sm hover:bg-brand-600">
            完成并返回
          </button>
          <button v-else @click="$emit('close')" class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200">
            后台继续运行
          </button>
        </template>
        <template v-else>
          <button type="button" @click="$emit('close')" class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
            取消
          </button>
          <button v-if="mode === 'install'" @click="submitInstall" :disabled="submitting" class="inline-flex items-center gap-1.5 rounded-xl bg-gradient-to-r from-brand-500 to-violet-500 px-5 py-2 text-xs font-semibold text-white shadow-md hover:brightness-105 disabled:opacity-50">
            <Loader2 v-if="submitting" class="h-3.5 w-3.5 animate-spin" />
            <Rocket v-else class="h-3.5 w-3.5" />
            开始自动安装
          </button>
          <button v-else @click="submitImport" :disabled="submitting" class="inline-flex items-center gap-1.5 rounded-xl bg-brand-500 px-5 py-2 text-xs font-semibold text-white shadow-md hover:bg-brand-600 disabled:opacity-50">
            <Loader2 v-if="submitting" class="h-3.5 w-3.5 animate-spin" />
            确认导入节点
          </button>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { AlertCircle, CheckCircle2, ChevronDown, DownloadCloud, ExternalLink, Loader2, PlusCircle, Rocket, SlidersHorizontal, X } from 'lucide-vue-next'
import { api, type TaskItem } from '../api'

const props = defineProps<{
  open: boolean
  initialMode?: 'install' | 'import'
  defaultImage?: string
  defaultComposeDir?: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'completed'): void
}>()

const mode = ref<'install' | 'import'>(props.initialMode || 'install')
const showAdv = ref(false)
const submitting = ref(false)
const errorMsg = ref('')
const activeTask = ref<TaskItem | null>(null)
const logLines = ref<string[]>([])
const termRef = ref<HTMLElement | null>(null)
let es: EventSource | null = null

const installForm = reactive({
  name: '',
  group_name: '生产入口',
  host: '',
  ssh_port: 22,
  ssh_user: 'root',
  ssh_auth_type: 'password',
  ssh_password: '',
  ssh_private_key: '',
  save_ssh_secret: true,
  image: props.defaultImage || 'ghcr.nju.edu.cn/1091062720/nps:latest',
  compose_dir: props.defaultComposeDir || '/opt/nps',
  web_port: 2628,
  bridge_port: 8026,
  tls_bridge_port: 8025,
  http_proxy_port: '',
  https_proxy_port: '',
  web_username: 'admin',
  web_password: '',
  auth_key: '',
  probe_url: '',
})

const importForm = reactive({
  mode: 'ssh' as 'ssh' | 'api',
  name: '',
  group_name: '生产入口',
  host: '',
  web_port: 2628,
  auth_key: '',
  ssh_port: 22,
  ssh_user: 'root',
  ssh_auth_type: 'password',
  ssh_password: '',
  ssh_private_key: '',
  save_ssh_secret: true,
  compose_dir: '',
  probe_url: '',
})

const parsedResult = computed(() => {
  if (!activeTask.value?.result_json) return null
  try {
    return JSON.parse(activeTask.value.result_json)
  } catch {
    return null
  }
})

watch(() => props.open, (v) => {
  if (v) {
    mode.value = props.initialMode || 'install'
    errorMsg.value = ''
    if (props.defaultImage) installForm.image = props.defaultImage
    if (props.defaultComposeDir) installForm.compose_dir = props.defaultComposeDir
  }
})

function scrollTerm() {
  nextTick(() => {
    if (termRef.value) {
      termRef.value.scrollTop = termRef.value.scrollHeight
    }
  })
}

function attachTaskStream(taskId: string) {
  es?.close()
  logLines.value = []
  es = new EventSource(`/api/tasks/${encodeURIComponent(taskId)}/stream`, { withCredentials: true })
  es.addEventListener('snapshot', (e: MessageEvent) => {
    const snap = JSON.parse(e.data) as TaskItem
    activeTask.value = snap
    if (snap.logs) {
      logLines.value = snap.logs.trimEnd().split('\n')
      scrollTerm()
    }
  })
  es.addEventListener('step', (e: MessageEvent) => {
    const ev = JSON.parse(e.data)
    if (activeTask.value) {
      activeTask.value.current_step = ev.step
      activeTask.value.total_steps = ev.total_steps
      activeTask.value.step_title = ev.step_title
    }
    logLines.value.push(`[${ev.time}] ==> 步骤 ${ev.step}/${ev.total_steps}: ${ev.step_title}`)
    scrollTerm()
  })
  es.addEventListener('log', (e: MessageEvent) => {
    const ev = JSON.parse(e.data)
    logLines.value.push(`[${ev.time}] ${ev.line}`)
    scrollTerm()
  })
  const finishHandler = (e: MessageEvent) => {
    const ev = JSON.parse(e.data)
    if (activeTask.value) {
      activeTask.value.status = ev.status
      activeTask.value.message = ev.message
      activeTask.value.result_json = ev.result_json
    }
    es?.close()
    es = null
    emit('completed')
  }
  es.addEventListener('done', finishHandler)
  es.addEventListener('error', (e: any) => {
    if (e?.data) {
      finishHandler(e)
    }
  })
}

async function submitInstall() {
  errorMsg.value = ''
  submitting.value = true
  try {
    const res = await api.installNode({ ...installForm })
    activeTask.value = res.task
    attachTaskStream(res.task.id)
  } catch (err: any) {
    errorMsg.value = err.message || '发起安装失败'
  } finally {
    submitting.value = false
  }
}

async function submitImport() {
  errorMsg.value = ''
  submitting.value = true
  try {
    await api.importNode({ ...importForm })
    emit('completed')
    emit('close')
  } catch (err: any) {
    errorMsg.value = err.message || '导入失败'
  } finally {
    submitting.value = false
  }
}

function resetAndClose() {
  es?.close()
  es = null
  activeTask.value = null
  logLines.value = []
  emit('completed')
  emit('close')
}

onBeforeUnmount(() => {
  es?.close()
})
</script>
