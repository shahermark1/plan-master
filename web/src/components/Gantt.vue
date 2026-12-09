<template>
  <div class="gantt-box">
    <div class="gantt-toolbar">
      <el-radio-group v-model="zoom" size="small">
        <el-radio-button label="fit">适应</el-radio-button>
        <el-radio-button label="day">日</el-radio-button>
        <el-radio-button label="week">周</el-radio-button>
        <el-radio-button label="month">月</el-radio-button>
      </el-radio-group>
      <span class="legend">
        <i style="background:#f56c6c"></i>红 <i style="background:#e6a23c"></i>黄
        <i style="background:#67c23a"></i>绿 <i style="background:#909399"></i>灰
      </span>
    </div>
    <div class="gantt-wrap" ref="wrap">
      <div class="gantt" :style="{ width: totalWidth + 'px' }">
        <svg :width="totalWidth" :height="totalHeight">
          <g>
            <rect :x="0" :y="0" :width="totalWidth" :height="headH" fill="#f5f7fa" />
            <g v-for="m in months" :key="m.key">
              <line :x1="m.x" :y1="0" :x2="m.x" :y2="totalHeight" stroke="#e4e7ed" stroke-width="1" />
              <text :x="m.x + 6" y="18" font-size="12" fill="#606266">{{ m.label }}</text>
            </g>
            <line :x1="0" :y1="headH" :x2="totalWidth" :y2="headH" stroke="#dcdfe6" />
          </g>
          <g v-for="(row, i) in rows" :key="row.code">
            <rect :x="0" :y="row.y" :width="totalWidth" :height="rowH" :fill="i % 2 ? '#fafbfc' : '#fff'" />
            <line :x1="0" :y1="row.y + rowH" :x2="totalWidth" :y2="row.y + rowH" stroke="#f0f2f5" />
          </g>
          <g v-for="(a, i) in arrows" :key="'a' + i">
            <polyline :points="a.points" fill="none" :stroke="a.color" stroke-width="1" marker-end="url(#arrow)" />
          </g>
          <defs>
            <marker id="arrow" markerWidth="8" markerHeight="8" refX="7" refY="3" orient="auto">
              <path d="M0,0 L7,3 L0,6 z" fill="#909399" />
            </marker>
          </defs>
          <g v-for="row in rows" :key="'b' + row.code" style="cursor: pointer" @click="$emit('select', row.item)">
            <title>{{ row.item.name }} {{ row.item.start_date }} ~ {{ row.item.finish_date }}（进度 {{ row.item.actual_progress }}%）</title>
            <template v-if="row.item.is_milestone">
              <path :d="diamond(row.barX, row.centerY, 7)" :fill="lightColor(row.item)" stroke="#fff" stroke-width="1" />
            </template>
            <template v-else>
              <rect :x="row.barX" :y="row.barY" :width="row.barW" :height="barH" rx="3"
                    :fill="lightColor(row.item)" :fill-opacity="0.28"
                    :stroke="row.item.critical ? '#f56c6c' : '#c0c4cc'" :stroke-width="row.item.critical ? 2 : 1" />
              <rect v-if="row.doneW > 0" :x="row.barX" :y="row.barY + barH - 5" :width="row.doneW" :height="5" rx="2" :fill="lightColor(row.item)" />
              <text :x="row.barX + row.barW + 6" :y="row.centerY + 4" font-size="11" fill="#909399">{{ row.item.actual_progress }}%</text>
            </template>
          </g>
        </svg>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
  deps: { type: Array, default: () => [] },
  showDeps: { type: Boolean, default: true },
})
defineEmits(['select'])

const headH = 30
const rowH = 34
const barH = 16
const zoom = ref('fit')
const wrap = ref(null)
const boxWidth = ref(900)

const rowHMap = { day: 7, week: 3, month: 1.2 }

function measure() {
  if (wrap.value) boxWidth.value = Math.max(320, wrap.value.clientWidth - 8)
}
onMounted(() => {
  measure()
  window.addEventListener('resize', measure)
})
onUnmounted(() => window.removeEventListener('resize', measure))

const dates = computed(() => {
  const ds = []
  for (const it of props.items) {
    ds.push(it.start_date || it.es, it.finish_date || it.ef)
  }
  return ds.filter(Boolean).sort()
})

function parse(s) {
  return s ? new Date(s + 'T00:00:00') : null
}

const minDate = computed(() => {
  const ds = dates.value
  if (!ds.length) return new Date()
  const d = parse(ds[0])
  d.setDate(d.getDate() - 2)
  return d
})
const maxDate = computed(() => {
  const ds = dates.value
  if (!ds.length) return new Date()
  const d = parse(ds[ds.length - 1])
  d.setDate(d.getDate() + 4)
  return d
})
const totalDays = computed(() => Math.max(30, Math.round((maxDate.value - minDate.value) / 86400000)))
const dayW = computed(() => {
  if (zoom.value === 'fit') return Math.max(0.35, (boxWidth.value - 10) / totalDays.value)
  return rowHMap[zoom.value] || 7
})
const totalWidth = computed(() => Math.max(boxWidth.value, Math.round(totalDays.value * dayW.value) + 40))
const totalHeight = computed(() => headH + props.items.length * rowH + 10)

const months = computed(() => {
  const out = []
  const d = new Date(minDate.value)
  d.setDate(1)
  while (d <= maxDate.value) {
    const x = Math.round((d - minDate.value) / 86400000) * dayW.value
    out.push({
      key: d.getFullYear() + '-' + (d.getMonth() + 1),
      x,
      label: dayW.value > 2 ? `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}` : (d.getMonth() === 0 ? String(d.getFullYear()) : `${d.getMonth() + 1}月`),
    })
    d.setMonth(d.getMonth() + 1)
  }
  return out
})

function dayOffset(s) {
  const d = parse(s)
  if (!d) return 0
  return Math.round((d - minDate.value) / 86400000)
}

const rows = computed(() => {
  const list = props.items.map((it, i) => {
    const start = it.start_date || it.es
    const finish = it.finish_date || it.ef
    const x1 = dayOffset(start) * dayW.value
    const x2 = (dayOffset(finish) + 1) * dayW.value
    const y = headH + i * rowH
    return {
      item: it,
      code: it.code,
      y,
      centerY: y + rowH / 2,
      barX: x1,
      barY: y + (rowH - barH) / 2,
      barW: Math.max(2, x2 - x1),
      doneW: 0,
      index: i,
    }
  })
  for (const r of list) {
    r.doneW = Math.round((r.barW * (r.item.actual_progress || 0)) / 100)
  }
  return list
})

const arrows = computed(() => {
  if (!props.showDeps) return []
  const byCode = {}
  for (const r of rows.value) byCode[r.code] = r
  const out = []
  for (const d of props.deps) {
    const pred = byCode[d.pred_code]
    const succ = byCode[d.succ_code]
    if (!pred || !succ) continue
    const x1 = pred.barX + pred.barW
    const y1 = pred.centerY
    const x2 = succ.barX
    const y2 = succ.centerY
    const mid = x2 - 12
    const color = d.strength === 'weak' ? '#c0c4cc' : '#909399'
    out.push({ points: `${x1},${y1} ${mid},${y1} ${mid},${y2} ${x2},${y2}`, color })
  }
  return out
})

function diamond(cx, cy, r) {
  return `M${cx},${cy - r} L${cx + r},${cy} L${cx},${cy + r} L${cx - r},${cy} Z`
}

function lightColor(it) {
  if (it.light === 'red') return '#f56c6c'
  if (it.light === 'yellow') return '#e6a23c'
  if (it.light === 'green') return '#67c23a'
  return '#909399'
}
</script>

<style scoped>
.gantt-toolbar { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; gap: 12px; }
.legend { color: #909399; font-size: 12px; display: inline-flex; align-items: center; gap: 4px; }
.legend i { display: inline-block; width: 10px; height: 10px; border-radius: 2px; margin-left: 8px; }
.gantt-wrap { overflow: auto; background: #fff; border: 1px solid #ebeef5; border-radius: 6px; max-height: 520px; }
.gantt { position: relative; }
</style>
