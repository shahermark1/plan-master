<template>
  <div class="page">
    <div class="page-head">
      <h2>项目计划</h2>
      <div>
        <el-select v-model="projectId" placeholder="全部项目" clearable filterable style="width: 220px; margin-right: 10px" @change="load">
          <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
        <el-button type="primary" :icon="Plus" @click="openCreate">新建计划</el-button>
      </div>
    </div>

    <el-table :data="plans" stripe border v-loading="loading">
      <el-table-column prop="project_name" label="项目" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">
          <el-link type="primary" @click="$router.push(`/plans/${row.id}`)">{{ row.project_name }}</el-link>
        </template>
      </el-table-column>
      <el-table-column prop="org_name" label="城市公司" width="105" show-overflow-tooltip />
      <el-table-column prop="project_code" label="项目编号" width="105" show-overflow-tooltip />
      <el-table-column prop="name" label="计划名称" min-width="130" show-overflow-tooltip />
      <el-table-column label="版本" width="110">
        <template #default="{ row }">V{{ row.version_no }} · {{ kindText(row.version_kind) }}</template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="stateTag(row.state)" size="small">{{ stateText(row.state) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="item_count" label="节点数" width="75" align="center" />
      <el-table-column prop="project_start" label="计划开始" width="100" show-overflow-tooltip />
      <el-table-column prop="project_finish" label="计划完成" width="100" show-overflow-tooltip />
      <el-table-column label="操作" width="190" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="$router.push(`/plans/${row.id}`)">详情</el-button>
          <el-button link @click="$router.push(`/plans/${row.id}/compare`)">版本对比</el-button>
          <el-button link @click="$router.push(`/plans/${row.id}/flows`)">流程</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="createVisible" title="新建项目计划" width="460px">
      <el-form label-width="100px">
        <el-form-item label="项目" required>
          <el-select v-model="form.project_id" filterable placeholder="选择项目" style="width: 100%">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="标准工期" required>
          <el-select v-model="form.std_version_id" filterable placeholder="选择已发布的标准" style="width: 100%">
            <el-option v-for="s in stds" :key="s.id" :label="`${s.name}（V${s.version_no}）`" :value="s.current_version_id" />
          </el-select>
        </el-form-item>
        <el-form-item label="日历">
          <el-select v-model="form.calendar_id" style="width: 100%">
            <el-option v-for="c in calendars" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="计划名称">
          <el-input v-model="form.name" placeholder="默认取项目名" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="create">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import http from '../api'

const router = useRouter()
const loading = ref(false)
const saving = ref(false)
const plans = ref([])
const projects = ref([])
const stds = ref([])
const calendars = ref([])
const projectId = ref(null)
const createVisible = ref(false)
const form = reactive({ project_id: null, std_version_id: null, calendar_id: 1, name: '' })

// 计划状态：后端 plans.state（draft/in_review/baselined/adjusting/closed）
const states = {
  draft: ['草稿', 'info'], in_review: ['审批中', 'warning'], baselined: ['已基线', 'success'],
  adjusting: ['调整中', 'warning'], closed: ['已关闭', 'info'],
}
// 版本种类：后端 plan_versions.kind（draft/baseline/adjustment）
const kinds = { draft: '草稿', baseline: '基线版', adjustment: '调整版', adjust: '调整版', published: '已发布' }
const stateText = (s) => states[s]?.[0] || s || '-'
const stateTag = (s) => states[s]?.[1] || 'info'
const kindText = (k) => kinds[k] || k || '-'

async function load() {
  loading.value = true
  try {
    const res = await http.get('/plans', { params: projectId.value ? { project_id: projectId.value } : {} })
    plans.value = res.data || []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.project_id = null
  form.std_version_id = null
  form.calendar_id = calendars.value[0]?.id || 1
  form.name = ''
  createVisible.value = true
}

async function create() {
  if (!form.project_id) return ElMessage.warning('请选择项目')
  if (!form.std_version_id) return ElMessage.warning('请选择标准工期')
  saving.value = true
  try {
    const res = await http.post('/plans', { ...form, name: form.name || undefined })
    ElMessage.success('计划已创建')
    createVisible.value = false
    router.push(`/plans/${res.data.id}`)
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
  const [p, s, c] = await Promise.all([http.get('/projects'), http.get('/std'), http.get('/calendars')])
  projects.value = p.data || []
  stds.value = (s.data || []).filter((x) => x.current_version_id)
  calendars.value = c.data || []
})
</script>



