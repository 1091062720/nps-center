<template>
  <svg :viewBox="`0 0 ${w} ${h}`" class="w-full h-10 overflow-visible" preserveAspectRatio="none">
    <defs>
      <linearGradient :id="gradId" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" :stop-color="color" stop-opacity="0.28" />
        <stop offset="100%" :stop-color="color" stop-opacity="0.01" />
      </linearGradient>
    </defs>
    <path v-if="areaPath" :d="areaPath" :fill="`url(#${gradId})`" />
    <path v-if="linePath" :d="linePath" fill="none" :stroke="color" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  data?: number[]
  color?: string
  idKey?: string | number
}>(), {
  data: () => [],
  color: '#4f6ef7',
  idKey: 'sp',
})

const w = 160
const h = 36
const gradId = computed(() => `spark-${props.idKey}`)

const points = computed(() => {
  const arr = props.data && props.data.length >= 2 ? props.data : [0, 0]
  const max = Math.max(...arr, 1)
  const min = Math.min(...arr, 0)
  const span = Math.max(max - min, 1)
  return arr.map((v, i) => ({
    x: (i / (arr.length - 1)) * w,
    y: h - 3 - ((v - min) / span) * (h - 6),
  }))
})

const linePath = computed(() => {
  const pts = points.value
  if (!pts.length) return ''
  return pts.map((p, i) => `${i === 0 ? 'M' : 'L'}${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ')
})

const areaPath = computed(() => {
  const pts = points.value
  if (!pts.length) return ''
  return `${linePath.value} L${w},${h} L0,${h} Z`
})
</script>
