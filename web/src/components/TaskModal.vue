<template>
  <div v-if="taskId" class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4 backdrop-blur-sm" @click.self="$emit('close')">
    <div class="w-full max-w-3xl overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-2xl dark:border-slate-800 dark:bg-slate-900">
      <div class="flex items-center justify-between border-b border-slate-200/80 px-5 py-3.5 dark:border-slate-800">
        <div class="flex items-center gap-2.5">
          <Loader2 v-if="task?.status === 'running'" class="h-4 w-4 animate-spin text-brand-500" />
          <CheckCircle2 v-else-if="task?.status === 'success'" class="h-4 w-4 text-emerald-500" />
          <AlertCircle v-else class="h-4 w-4 text-rose-500" />
          <div>
            <div class="text-sm font-bold text-slate-900 dark:text-white">{{ task?.node_name || '远程运维任务' }}</div>
            <div class="text-xs text-slate-500">{{ task?.step_title || task?.message || '连接实时输出中...' }}</div>
          </div>
        </div>
        <button @click="$emit('close')" class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800">
          <X class="h-4 w-4" />
        </button>
      </div>
      <div class="bg-[#0b1222] p-4">
        <pre ref="boxRef" class="h-[380px] overflow-y-auto font-mono text-xs leading-6 text-slate-200 whitespace-pre-wrap break-all">{{ lines.join('\n') || '等待输出...' }}</pre>
      </div>
      <div class="flex items-center justify-between border-t border-slate-200/80 bg-slate-50 px-5 py-3 text-xs dark:border-slate-800 dark:bg-slate-950/60">
        <span :class="task?.status === 'failed' ? 'text-rose-600' : task?.status === 'success' ? 'text-emerald-600' : 'text-slate-500'" class="font-semibold">
          {{ task?.message || (task?.status === 'running' ? '执行中...' : '') }}
        </span>
        <button @click="$emit('close')" class="rounded-lg bg-brand-500 px-4 py-1.5 font-semibold text-white hover:bg-brand-600">关闭</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { AlertCircle, CheckCircle2, Loader2, X } from 'lucide-vue-next'
import type { TaskItem } from '../api'

const props = defineProps<{ taskId: string | null }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'done'): void }>()

const task = ref<TaskItem | null>(null)
const lines = ref<string[]>([])
const boxRef = ref<HTMLElement | null>(null)
let es: EventSource | null = null

function scroll() {
  nextTick(() => {
    if (boxRef.value) boxRef.value.scrollTop = boxRef.value.scrollHeight
  })
}

function connect(id: string) {
  es?.close()
  lines.value = []
  task.value = null
  es = new EventSource(`/api/tasks/${encodeURIComponent(id)}/stream`, { withCredentials: true })
  es.addEventListener('snapshot', (e: MessageEvent) => {
    const s = JSON.parse(e.data) as TaskItem
    task.value = s
    if (s.logs) lines.value = s.logs.trimEnd().split('\n')
    scroll()
  })
  es.addEventListener('step', (e: MessageEvent) => {
    const ev = JSON.parse(e.data)
    if (task.value) {
      task.value.current_step = ev.step
      task.value.step_title = ev.step_title
    }
    lines.value.push(`[${ev.time}] ==> 步骤 ${ev.step}/${ev.total_steps}: ${ev.step_title}`)
    scroll()
  })
  es.addEventListener('log', (e: MessageEvent) => {
    const ev = JSON.parse(e.data)
    lines.value.push(`[${ev.time}] ${ev.line}`)
    scroll()
  })
  const onEnd = (e: MessageEvent) => {
    const ev = JSON.parse(e.data)
    if (task.value) {
      task.value.status = ev.status
      task.value.message = ev.message
    }
    es?.close()
    es = null
    emit('done')
  }
  es.addEventListener('done', onEnd)
  es.addEventListener('error', (e: any) => { if (e?.data) onEnd(e) })
}

watch(() => props.taskId, (id) => {
  if (id) connect(id)
  else { es?.close(); es = null }
}, { immediate: true })

onBeforeUnmount(() => es?.close())
</script>
