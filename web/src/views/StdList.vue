<template>
  <div class="page">
    <div class="page-head">
      <h2>标准工期</h2>
      <el-button type="primary" :icon="Plus" @click="openCreate">新建标准</el-button>
    </div>

    <el-table :data="rows" stripe border v-loading="loading">
      <el-table-column label="名称" min-width="200">
        <template #default="{ row }">
          <el-link type="primary" @click="$router.push(`/std/${row.id}`)">{{ row.name }}</el-link>
        </template>
      </el-table-column>
      <el-table-column prop="business_type" label="业务类型" width="110" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag size="small" :type="stateTag(row.state)">{{ stateText(row.state) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="version_no" label="当前版本" width="100" align="center">
        <template #default="{ row }">V{{ row.version_no }}</template>
      </el-table-column>
      <el-table-column prop="node_count" label="节点数" width="90" align="center" />
      <el-table-column prop="version_count" label="版本数" width="90" align="center" />
      <el-table-column prop="published_at" label="发布时间" width="160" />
      <el-table-column prop="note" label="说明" min-width="160" show-overflow-tooltip />
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="$router.push(`/std/${row.id}`)">编辑</el-button>
          <el-button link @click="toggleState(row)"
            :disabled="row.state !== 'published' && !row.published_at">{{ row.state === 'published' ? '停用' : '启用' }}</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="visible" title="新建标准工期" width="460px">
      <el-form label-width="90px">
        <el-form-item label="名称" required><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="业务类型">
          <el-select v-model="form.business_type" style="width: 100%">
            <el-option v-for="t in types" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item label="说明"><el-input v-model="form.note" type="textarea" :rows="3" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" @click="create">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import http from '../api'

const rows = ref([])
const loading = ref(false)
const visible = ref(false)
const types = ['住宅', '商业', '写字楼', '产业园']
const form = reactive({ name: '', business_type: '住宅', note: '' })

// 模板状态：后端 std_templates.state（draft/published/archived）
const stateText = (s) => ({ published: '已发布', draft: '草稿', archived: '已归档' }[s] || s || '-')
const stateTag = (s) => ({ published: 'success', draft: 'warning', archived: 'info' }[s] || 'info')

async function load() {
  loading.value = true
  try {
    const res = await http.get('/std')
    rows.value = res.data || []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.name = ''
  form.business_type = '住宅'
  form.note = ''
  visible.value = true
}

async function create() {
  if (!form.name) return ElMessage.warning('请填写名称')
  await http.post('/std', form)
  visible.value = false
  ElMessage.success('已创建，并生成草稿版本')
  await load()
}

async function toggleState(row) {
  // 后端 state 取值：published / archived / draft；「停用」用 archived
  const target = row.state === 'published' ? 'archived' : 'published'
  await http.post(`/std/${row.id}/state`, { state: target })
  ElMessage.success(target === 'published' ? '已启用' : '已停用')
  await load()
}

onMounted(load)
</script>
