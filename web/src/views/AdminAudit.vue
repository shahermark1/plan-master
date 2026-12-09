<template>
  <div class="page">
    <div class="page-head">
      <h2>审计日志</h2>
      <div>
        <el-input v-model="q" placeholder="搜索用户/动作/对象/详情" clearable style="width: 240px; margin-right: 10px" @keyup.enter="load(1)" @clear="load(1)" />
        <el-button :icon="Search" @click="load(1)">查询</el-button>
      </div>
    </div>
    <el-table :data="rows" border size="small" v-loading="loading">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="created_at" label="时间" width="160" />
      <el-table-column prop="username" label="用户" width="110" />
      <el-table-column prop="role_code" label="角色" width="100" />
      <el-table-column prop="action" label="动作" width="130" />
      <el-table-column prop="target" label="对象" min-width="160" show-overflow-tooltip />
      <el-table-column prop="detail" label="详情" min-width="240" show-overflow-tooltip />
      <el-table-column prop="ip" label="IP" width="130" />
    </el-table>
    <el-pagination style="margin-top: 12px; justify-content: flex-end" layout="total, prev, pager, next" :total="total" :page-size="size" v-model:current-page="page" @current-change="load()" />
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import http from '../api'

const rows = ref([])
const total = ref(0)
const page = ref(1)
const size = ref(50)
const q = ref('')
const loading = ref(false)

async function load(p) {
  if (p) page.value = p
  loading.value = true
  try {
    const res = await http.get('/audit', { params: { q: q.value, page: page.value, size: size.value } })
    const d = res.data || {}
    rows.value = d.logs || []
    total.value = d.total || 0
  } finally {
    loading.value = false
  }
}

onMounted(() => load(1))
</script>
