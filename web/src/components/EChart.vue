<template>
  <div ref="elRef" :style="{ height: height }" class="w-full"></div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts'

const props = withDefaults(defineProps<{
  option: any
  height?: string
}>(), {
  height: '280px',
})

const elRef = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null
let ro: ResizeObserver | null = null

function render() {
  if (!elRef.value) return
  if (!chart) {
    chart = echarts.init(elRef.value)
  }
  if (props.option) {
    chart.setOption(props.option, true)
  }
}

onMounted(() => {
  render()
  if (elRef.value && typeof ResizeObserver !== 'undefined') {
    ro = new ResizeObserver(() => chart?.resize())
    ro.observe(elRef.value)
  }
})

watch(() => props.option, () => render(), { deep: true })

onBeforeUnmount(() => {
  ro?.disconnect()
  chart?.dispose()
  chart = null
})
</script>
