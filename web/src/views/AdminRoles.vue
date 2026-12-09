<template>
  <div class="page">
    <div class="page-head">
      <h2>角色权限</h2>
    </div>
    <el-table :data="roles" border stripe>
      <el-table-column prop="name" label="角色" width="160" />
      <el-table-column prop="code" label="编码" width="110" />
      <el-table-column label="数据范围" width="120">
        <template #default="{ row }">
          {{ row.data_scope === 'all' ? '全部' : row.data_scope === 'org' ? '本组织' : '授权项目' }}
        </template>
      </el-table-column>
      <el-table-column label="权限" min-width="360">
        <template #default="{ row }">
          <el-tag v-for="p in row.perms" :key="p" size="small" effect="plain" style="margin: 2px">{{ permName(p) }}</el-tag>
          <span v-if="!row.perms?.length" class="muted">无</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="110" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">配置权限</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="visible" :title="`配置权限 · ${current?.name || ''}`" width="620px">
      <el-checkbox-group v-model="checked">
        <div v-for="g in groups" :key="g.name" style="margin-bottom: 14px">
          <div style="font-weight: 600; margin-bottom: 6px">{{ g.name }}</div>
          <el-checkbox v-for="p in g.items" :key="p.code" :value="p.code" style="width: 47%; margin-right: 0">
            {{ p.name }}
          </el-checkbox>
        </div>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import http from '../api'

const roles = ref([])
const perms = ref([])
const visible = ref(false)
const current = ref(null)
const checked = ref([])

const groups = computed(() => {
  const order = ['std', 'project', 'plan', 'board', 'admin']
  const names = { std: '标准工期', project: '项目', plan: '项目计划', board: '看板', admin: '系统管理' }
  const map = {}
  for (const p of perms.value) {
    const prefix = p.code.split('.')[0]
    if (!map[prefix]) map[prefix] = []
    map[prefix].push(p)
  }
  return order.filter((k) => map[k]).map((k) => ({ name: names[k] || k, items: map[k] }))
})

const permName = (code) => {
  if (code === '*') return '全部权限'
  return perms.value.find((p) => p.code === code)?.name || code
}

async function load() {
  const res = await http.get('/roles')
  roles.value = res.data || []
  const p = await http.get('/perms')
  perms.value = p.data || []
}

function openEdit(row) {
  current.value = row
  checked.value = (row.perms || []).filter((p) => p !== '*')
  visible.value = true
}

async function save() {
  await http.put(`/roles/${current.value.code}`, { perms: checked.value })
  visible.value = false
  ElMessage.success('权限已更新，相关用户重新登录后生效')
  await load()
}

onMounted(load)
</script>
