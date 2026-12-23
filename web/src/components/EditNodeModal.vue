<template>
  <div v-if="node" class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/55 p-4 backdrop-blur-sm" @click.self="$emit('close')">
    <div class="w-full max-w-xl overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-2xl dark:border-slate-800 dark:bg-slate-900">
      <div class="flex items-center justify-between border-b border-slate-200/80 px-6 py-4 dark:border-slate-800">
        <div>
          <h3 class="text-base font-bold text-slate-900 dark:text-white">编辑节点 · {{ node.name }}</h3>
          <p class="text-xs text-slate-500">敏感凭据留空表示保持原有配置不变</p>
        </div>
        <button @click="$emit('close')" class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"><X class="h-4 w-4" /></button>
      </div>
      <form @submit.prevent="save" class="max-h-[75vh] overflow-y-auto px-6 py-5 space-y-3.5 text-xs">
        <div v-if="err" class="rounded-xl bg-rose-50 px-3 py-2 text-rose-600 dark:bg-rose-950/50 dark:text-rose-300">{{ err }}</div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">节点名称</label>
            <input v-model="f.name" required class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
          <div>
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">分组</label>
            <input v-model="f.group_name" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
        </div>
        <div class="grid grid-cols-12 gap-3">
          <div class="col-span-6">
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">IP / 域名</label>
            <input v-model="f.host" required class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
          <div class="col-span-3">
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">Web 端口</label>
            <input v-model.number="f.web_port" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
          <div class="col-span-3">
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">桥接端口</label>
            <input v-model.number="f.bridge_port" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
        </div>
        <div>
          <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">API Auth Key（已保存：{{ node.has_auth_key ? '是' : '否' }}，留空不改）</label>
          <input v-model="f.auth_key" placeholder="留空保持不变" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
        </div>
        <div>
          <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">入口探活 URL（自动按节点 IP 解析探测 HTTP 状态码与 TTFB）</label>
          <input v-model="f.probe_url" placeholder="https://rtsbox.cn/" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">Compose 目录</label>
            <input v-model="f.compose_dir" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
          <div>
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">镜像地址</label>
            <input v-model="f.image" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
        </div>
        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">SSH 端口</label>
            <input v-model.number="f.ssh_port" type="number" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
          <div>
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">SSH 用户</label>
            <input v-model="f.ssh_user" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          </div>
          <div>
            <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">SSH 认证方式</label>
            <select v-model="f.ssh_auth_type" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-800 dark:text-white">
              <option value="password">密码</option>
              <option value="key">私钥</option>
              <option value="none">不保存</option>
            </select>
          </div>
        </div>
        <div v-if="f.ssh_auth_type !== 'none'">
          <label class="mb-1 block font-semibold text-slate-600 dark:text-slate-300">SSH 凭据（当前已存：{{ node.has_ssh_secret ? '是' : '否' }}，留空不改）</label>
          <input v-if="f.ssh_auth_type === 'password'" v-model="f.ssh_secret" type="password" placeholder="输入新 SSH 密码，留空保持不变" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-800 dark:text-white" />
          <textarea v-else v-model="f.ssh_secret" rows="3" placeholder="输入新 SSH 私钥，留空保持不变" class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono dark:border-slate-700 dark:bg-slate-800 dark:text-white"></textarea>
        </div>
      </form>
      <div class="flex justify-end gap-2 border-t border-slate-200/80 bg-slate-50 px-6 py-3.5 dark:border-slate-800 dark:bg-slate-950/60">
        <button @click="$emit('close')" class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">取消</button>
        <button @click="save" :disabled="saving" class="rounded-xl bg-brand-500 px-5 py-2 text-xs font-semibold text-white hover:bg-brand-600 disabled:opacity-50">{{ saving ? '保存中...' : '保存配置' }}</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { X } from 'lucide-vue-next'
import { api, type NodeItem } from '../api'

const props = defineProps<{ node: NodeItem | null }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()

const saving = ref(false)
const err = ref('')
const f = reactive({
  name: '',
  group_name: '',
  host: '',
  web_port: 2628,
  web_base_url: '',
  use_tls: false,
  auth_key: '',
  bridge_port: 8026,
  tls_bridge_port: 8025,
  ssh_port: 22,
  ssh_user: 'root',
  ssh_auth_type: 'password',
  ssh_secret: '',
  compose_dir: '',
  image: '',
  probe_url: '',
})

watch(() => props.node, (n) => {
  if (!n) return
  err.value = ''
  Object.assign(f, {
    name: n.name,
    group_name: n.group_name,
    host: n.host,
    web_port: n.web_port,
    web_base_url: n.web_base_url,
    use_tls: n.use_tls,
    auth_key: '',
    bridge_port: n.bridge_port,
    tls_bridge_port: n.tls_bridge_port,
    ssh_port: n.ssh_port,
    ssh_user: n.ssh_user,
    ssh_auth_type: n.ssh_auth_type === 'none' ? 'password' : n.ssh_auth_type,
    ssh_secret: '',
    compose_dir: n.compose_dir,
    image: n.image,
    probe_url: n.probe_url,
  })
}, { immediate: true })

async function save() {
  if (!props.node) return
  saving.value = true
  err.value = ''
  try {
    await api.updateNode(props.node.id, {
      ...f,
      clear_ssh: f.ssh_auth_type === 'none',
    })
    emit('saved')
    emit('close')
  } catch (e: any) {
    err.value = e.message || '保存失败'
  } finally {
    saving.value = false
  }
}
</script>
