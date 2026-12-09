<template>
  <div class="page">
    <div class="page-head">
      <h2>版本对比</h2>
      <div>
        <el-button @click="$router.back()">返回</el-button>
        <el-select v-model="a" placeholder="版本 A" style="width: 160px; margin: 0 8px" @change="load">
          <el-option v-for="v in versions" :key="v.id" :label="`V${v.version_no} ${kind(v.kind)}`" :value="v.id" />
        </el-select>
        <span class="muted">对比</span>
        <el-select v-model="b" placeholder="版本 B" style="width: 160px; margin-left: 8px" @change="load">
          <el-option v-for="v in versions" :key="v.id" :label="`V${v.version_no} ${kind(v.kind)}`" :value="v.id" />
        </el-select>
      </div>
    </div>

    <div class="card">
      <el-table :data="rows" size="small" border max-height="600">
        <el-table-column prop="code" label="编号" width="90" fixed />
        <el-table-column prop="name" label="节点名称" min-width="190" show-overflow-tooltip />
        <el-table-column label="变化" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="stateType(row.state)">{{ stateText(row.state) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="a_start" label="A 开始" width="105" />
        <el-table-column prop="a_finish" label="A 完成" width="105" />
        <el-table-column prop="b_start" label="B 开始" width="105" />
        <el-table-column prop="b_finish" label="B 完成" width="105" />
        <el-table-column label="完成日偏差" width="110" align="center">
          <template #default="{ row }">
            <span v-if="row.delta_days > 0" class="danger">+{{ row.delta_days }} 天</span>
            <span v-else-if="row.delta_days < 0" class="ok">{{ row.delta_days }} 天</span>
            <span v-else>0</span>
          </template>
        </el-table-column>
        <el-table-column label="A 进度" width="80" align="center">
          <template #default="{ row }">{{ pct(row.a_progress) }}</template>
        </el-table-column>
        <el-table-column label="B 进度" width="80" align="center">
          <template #default="{ row }">{{ pct(row.b_progress) }}</template>
        </el-table-column>
      </el-table>
      <div class="muted" style="margin-top: 8px">偏差为正表示 B 版本完成日期比 A 晚（延期）。</div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import http from '../api'

const route = useRoute()
const versions = ref([])
const rows = ref([])
const a = ref(null)
const b = ref(null)

// 版本种类：后端 plan_versions.kind（draft/baseline/adjustment）
const kind = (k) => ({ draft: '草稿版', baseline: '基线版', adjustment: '调整版', adjust: '调整版' }[k] || k)
const stateText = (s) => ({ same: '未变', added: '新增', removed: '删除', changed: '变化' }[s] || s)
const stateType = (s) => ({ added: 'success', removed: 'danger', changed: 'warning' }[s] || 'info')
// a_progress/b_progress 后端直接给 0-100 的百分数
const pct = (v) => `${Number(v || 0).toFixed(Number(v || 0) % 1 ? 1 : 0)}%`

async function load() {
  if (!a.value) return
  const res = await http.get(`/plans/${route.params.id}/compare`, { params: { a: a.value, b: b.value || a.value } })
  rows.value = res.data || []
}

onMounted(async () => {
  const res = await http.get(`/plans/${route.params.id}`)
  versions.value = res.data.versions || []
  if (versions.value.length >= 2) {
    a.value = versions.value[1].id
    b.value = versions.value[0].id
  } else if (versions.value.length === 1) {
    a.value = versions.value[0].id
    b.value = versions.value[0].id
  }
  await load()
})
</script>
