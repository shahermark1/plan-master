<template>
  <div class="page">
    <div class="page-head">
      <h2>用户管理</h2>
      <div>
        <el-input v-model="q" placeholder="搜索用户名/姓名" clearable style="width: 200px; margin-right: 10px" @keyup.enter="load" @clear="load" />
        <el-button type="primary" :icon="Plus" @click="openCreate">新建用户</el-button>
      </div>
    </div>

    <el-table :data="shown" stripe border v-loading="loading">
      <el-table-column prop="username" label="用户名" width="130" />
      <el-table-column prop="display_name" label="姓名" width="120" />
      <el-table-column label="角色" width="140">
        <template #default="{ row }">{{ roleName(row.role_code) }}</template>
      </el-table-column>
      <el-table-column prop="org_name" label="所属组织" width="140" />
      <el-table-column label="数据范围" width="110">
        <template #default="{ row }">{{ scopeText(row.role_code) }}</template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag size="small" :type="row.status === 'enabled' ? 'success' : 'danger'">{{ row.status === 'enabled' ? '启用' : '停用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="项目授权" min-width="180">
        <template #default="{ row }">
          <template v-if="projectOf(row.id).length">
            <el-tag v-for="pid in projectOf(row.id)" :key="pid" size="small" effect="plain" style="margin-right: 4px">{{ projectName(pid) }}</el-tag>
          </template>
          <span v-else class="muted">-</span>
        </template>
      </el-table-column>
      <el-table-column prop="last_login" label="最后登录" width="160" />
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link @click="resetPwd(row)">重置密码</el-button>
          <el-button link type="danger" :disabled="row.username === 'admin'" @click="removeUser(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="visible" :title="form.id ? '编辑用户' : '新建用户'" width="480px">
      <el-form label-width="90px">
        <el-form-item label="用户名" required><el-input v-model="form.username" :disabled="!!form.id" /></el-form-item>
        <el-form-item label="姓名"><el-input v-model="form.display_name" /></el-form-item>
        <el-form-item label="角色">
          <el-select v-model="form.role_code" style="width: 100%">
            <el-option v-for="r in roles" :key="r.code" :label="r.name" :value="r.code" />
          </el-select>
        </el-form-item>
        <el-form-item label="组织">
          <el-select v-model="form.org_id" style="width: 100%" filterable>
            <el-option v-for="o in orgs" :key="o.id" :label="'　'.repeat(o.level - 1) + o.name" :value="o.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="!form.id" label="初始密码"><el-input v-model="form.password" placeholder="默认 Pass@123" /></el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio value="enabled">启用</el-radio>
            <el-radio value="disabled">停用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="项目授权">
          <el-select v-model="form.project_ids" multiple filterable style="width: 100%" placeholder="数据范围=授权项目时生效">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import http from '../api'

const users = ref([])
const projects = ref([])
const orgs = ref([])
const roles = ref([])
const projectMap = ref({})
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const q = ref('')
const form = reactive({ id: 0, username: '', display_name: '', role_code: 'pm', org_id: null, password: '', status: 'enabled', project_ids: [] })

// 后端 users 行只有 role_code，角色名/数据范围需按 /roles 映射
const roleOf = (code) => roles.value.find((r) => r.code === code)
const roleName = (code) => roleOf(code)?.name || code || '-'
const scopeText = (code) => ({ all: '全部', org: '本组织', project: '授权项目' }[roleOf(code)?.data_scope] || '-')

// 项目授权映射里值可能是 null，统一按空数组处理
const projectOf = (uid) => projectMap.value[uid] || []
const projectName = (pid) => projects.value.find((p) => p.id === pid)?.name || pid

const shown = computed(() => {
  const k = q.value.trim().toLowerCase()
  if (!k) return users.value
  return users.value.filter((u) =>
    (u.username || '').toLowerCase().includes(k) || (u.display_name || '').toLowerCase().includes(k))
})

async function load() {
  loading.value = true
  try {
    const res = await http.get('/users')
    const d = res.data || {}
    users.value = d.users || []
    projectMap.value = d.projects || {}
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, { id: 0, username: '', display_name: '', role_code: 'pm', org_id: orgs.value.find((o) => o.level === 3)?.id || null, password: '', status: 'enabled', project_ids: [] })
  visible.value = true
}
function openEdit(row) {
  Object.assign(form, {
    id: row.id, username: row.username, display_name: row.display_name,
    role_code: row.role_code, org_id: row.org_id, password: '', status: row.status || 'enabled',
    project_ids: [...projectOf(row.id)],
  })
  visible.value = true
}

async function save() {
  if (!form.username) return ElMessage.warning('请填写用户名')
  saving.value = true
  try {
    if (form.id) {
      await http.put(`/users/${form.id}`, {
        display_name: form.display_name, role_code: form.role_code, org_id: form.org_id,
        status: form.status, project_ids: form.project_ids,
      })
    } else {
      await http.post('/users', {
        username: form.username, display_name: form.display_name, role_code: form.role_code,
        org_id: form.org_id, password: form.password || 'Pass@123', status: form.status,
        project_ids: form.project_ids,
      })
    }
    visible.value = false
    ElMessage.success('已保存')
    await load()
  } finally {
    saving.value = false
  }
}

async function resetPwd(row) {
  const { value } = await ElMessageBox.prompt(`为 ${row.username} 设置新密码（至少 6 位）`, '重置密码', { inputValue: 'Pass@123' })
  if (!value) return
  await http.post(`/users/${row.id}/reset`, { password: value })
  ElMessage.success('密码已重置')
}

async function removeUser(row) {
  await ElMessageBox.confirm(`确认删除用户 ${row.username}？`, '删除用户', { type: 'warning' })
  await http.delete(`/users/${row.id}`)
  ElMessage.success('已删除')
  await load()
}

onMounted(async () => {
  const [p, o, r] = await Promise.all([http.get('/projects'), http.get('/orgs'), http.get('/roles')])
  projects.value = p.data || []
  orgs.value = o.data || []
  roles.value = r.data || []
  await load()
})
</script>
