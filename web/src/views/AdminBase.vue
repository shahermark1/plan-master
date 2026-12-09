<template>
  <div class="page">
    <div class="page-head">
      <h2>基础数据</h2>
    </div>
    <el-tabs v-model="tab">
      <el-tab-pane label="组织架构" name="orgs">
        <div style="margin-bottom: 10px; text-align: right">
          <el-button type="primary" :icon="Plus" @click="openOrg()">新增组织</el-button>
        </div>
        <el-table :data="orgs" border size="small">
          <el-table-column label="名称" min-width="200">
            <template #default="{ row }">{{ '　'.repeat(row.level - 1) }}{{ row.name }}</template>
          </el-table-column>
          <el-table-column prop="code" label="编码" width="140" />
          <el-table-column prop="level" label="层级" width="70" align="center" />
          <el-table-column prop="parent_id" label="上级 ID" width="90" align="center" />
          <el-table-column label="状态" width="80">
            <template #default="{ row }">{{ row.status === 'active' ? '启用' : '停用' }}</template>
          </el-table-column>
          <el-table-column label="操作" width="150">
            <template #default="{ row }">
              <el-button link type="primary" @click="openOrg(row)">编辑</el-button>
              <el-button link type="danger" @click="delOrg(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="项目" name="projects">
        <div style="margin-bottom: 10px; text-align: right">
          <el-button type="primary" :icon="Plus" @click="openProject()">新增项目</el-button>
        </div>
        <el-table :data="projects" border size="small">
          <el-table-column prop="code" label="项目编码" width="130" />
          <el-table-column prop="name" label="项目名称" min-width="200" />
          <el-table-column prop="org_name" label="城市公司" width="130" />
          <el-table-column prop="business_type" label="业务类型" width="100" />
          <el-table-column prop="planned_start" label="计划开始" width="105" />
          <el-table-column prop="planned_end" label="计划完成" width="105" />
          <el-table-column label="状态" width="90">
            <template #default="{ row }">{{ row.status || '-' }}</template>
          </el-table-column>
          <el-table-column label="操作" width="150">
            <template #default="{ row }">
              <el-button link type="primary" @click="openProject(row)">编辑</el-button>
              <el-button link type="danger" @click="delProject(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="工作日历" name="calendars">
        <el-table :data="calendars" border size="small">
          <el-table-column prop="name" label="名称" width="160" />
          <el-table-column label="工作日" min-width="220">
            <template #default="{ row }">
              <el-tag v-for="i in workdayOf(row)" :key="i" size="small" effect="plain" style="margin: 2px">{{ weekNames[i] }}</el-tag>
              <span v-if="!workdayOf(row).length" class="muted">未设置</span>
            </template>
          </el-table-column>
          <el-table-column label="节假日数" width="100" align="center">
            <template #default="{ row }">{{ holidayList(row).length }}</template>
          </el-table-column>
          <el-table-column label="操作" width="90">
            <template #default="{ row }">
              <el-button link type="primary" @click="openCalendar(row)">设置</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="orgVisible" :title="orgForm.id ? '编辑组织' : '新增组织'" width="440px">
      <el-form label-width="90px">
        <el-form-item label="名称" required><el-input v-model="orgForm.name" /></el-form-item>
        <el-form-item label="编码"><el-input v-model="orgForm.code" /></el-form-item>
        <el-form-item label="上级组织">
          <el-select v-model="orgForm.parent_id" clearable style="width: 100%">
            <el-option v-for="o in orgs" :key="o.id" :label="o.name" :value="o.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="层级"><el-input-number v-model="orgForm.level" :min="1" :max="3" /></el-form-item>
        <el-form-item label="状态">
          <el-select v-model="orgForm.status" style="width: 100%">
            <el-option label="启用" value="active" />
            <el-option label="停用" value="disabled" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="orgVisible = false">取消</el-button>
        <el-button type="primary" @click="saveOrg">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="projectVisible" :title="projectForm.id ? '编辑项目' : '新增项目'" width="480px">
      <el-form label-width="90px">
        <el-form-item label="名称" required><el-input v-model="projectForm.name" /></el-form-item>
        <el-form-item label="编码"><el-input v-model="projectForm.code" /></el-form-item>
        <el-form-item label="所属组织">
          <el-select v-model="projectForm.org_id" style="width: 100%" filterable>
            <el-option v-for="o in cityOrgs" :key="o.id" :label="o.name" :value="o.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="业务类型">
          <el-select v-model="projectForm.business_type" style="width: 100%">
            <el-option v-for="t in ['住宅', '商业', '写字楼', '产业园']" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item label="计划开始"><el-date-picker v-model="projectForm.planned_start" type="date" value-format="YYYY-MM-DD" style="width: 100%" /></el-form-item>
        <el-form-item label="计划完成"><el-date-picker v-model="projectForm.planned_end" type="date" value-format="YYYY-MM-DD" style="width: 100%" /></el-form-item>
        <el-form-item label="地址"><el-input v-model="projectForm.address" /></el-form-item>
        <el-form-item label="说明"><el-input v-model="projectForm.note" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="projectVisible = false">取消</el-button>
        <el-button type="primary" @click="saveProject">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="calendarVisible" title="设置工作日历" width="520px">
      <el-form label-width="90px">
        <el-form-item label="名称"><el-input v-model="calendarForm.name" /></el-form-item>
        <el-form-item label="工作日">
          <el-checkbox-group v-model="calendarForm.workdays">
            <el-checkbox v-for="(d, i) in weekNames" :key="i" :value="i">{{ d }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="节假日">
          <el-input v-model="calendarForm.holidays" type="textarea" :rows="6" placeholder="每行一个日期，如 2026-10-01" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="calendarVisible = false">取消</el-button>
        <el-button type="primary" @click="saveCalendar">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import http from '../api'

const tab = ref('orgs')
const orgs = ref([])
const projects = ref([])
const calendars = ref([])
// 后端 workdays 为 7 位 0/1 逗号串，下标 0=周一 … 6=周日
const weekNames = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']

const orgVisible = ref(false)
const projectVisible = ref(false)
const calendarVisible = ref(false)
const orgForm = reactive({ id: 0, name: '', code: '', parent_id: null, level: 1, status: 'active', sort: 0 })
const projectForm = reactive({ id: 0, name: '', code: '', org_id: null, business_type: '住宅', planned_start: '', planned_end: '', address: '', note: '', status: 'active' })
const calendarForm = reactive({ id: 0, name: '', workdays: [], holidays: '' })

const cityOrgs = computed(() => orgs.value.filter((o) => o.level >= 3))

// holidays 是逗号分隔日期串，不是 JSON
const holidayList = (row) => (row.holidays || '').split(',').map((s) => s.trim()).filter(Boolean)
// workdays 是 7 个 0/1 逗号串 → 返回被勾选的下标（0=周一 … 6=周日）
const workdayOf = (row) => {
  const parts = String(row.workdays || '').split(',').map((s) => s.trim())
  if (parts.length !== 7) return [0, 1, 2, 3, 4]
  return parts.reduce((acc, v, i) => (v === '1' ? acc.concat(i) : acc), [])
}

async function load() {
  const [o, p, c] = await Promise.all([http.get('/orgs'), http.get('/projects'), http.get('/calendars')])
  orgs.value = o.data || []
  projects.value = p.data || []
  calendars.value = c.data || []
}

function openOrg(row) {
  if (row) Object.assign(orgForm, row)
  else Object.assign(orgForm, { id: 0, name: '', code: '', parent_id: null, level: 1, status: 'active', sort: 0 })
  orgVisible.value = true
}
async function saveOrg() {
  if (!orgForm.name) return ElMessage.warning('请填写名称')
  if (orgForm.id) await http.put(`/orgs/${orgForm.id}`, orgForm)
  else await http.post('/orgs', orgForm)
  orgVisible.value = false
  ElMessage.success('已保存')
  await load()
}
async function delOrg(row) {
  await ElMessageBox.confirm(`确认删除组织 ${row.name}？`, '删除', { type: 'warning' })
  await http.delete(`/orgs/${row.id}`)
  ElMessage.success('已删除')
  await load()
}

function openProject(row) {
  if (row) Object.assign(projectForm, row)
  else Object.assign(projectForm, { id: 0, name: '', code: '', org_id: cityOrgs.value[0]?.id || null, business_type: '住宅', planned_start: '', planned_end: '', address: '', note: '', status: 'active' })
  projectVisible.value = true
}
async function saveProject() {
  if (!projectForm.name) return ElMessage.warning('请填写项目名称')
  if (projectForm.id) await http.put(`/projects/${projectForm.id}`, projectForm)
  else await http.post('/projects', projectForm)
  projectVisible.value = false
  ElMessage.success('已保存')
  await load()
}
async function delProject(row) {
  await ElMessageBox.confirm(`确认删除项目 ${row.name}？`, '删除', { type: 'warning' })
  await http.delete(`/projects/${row.id}`)
  ElMessage.success('已删除')
  await load()
}

function openCalendar(row) {
  calendarForm.id = row.id
  calendarForm.name = row.name
  calendarForm.workdays = workdayOf(row)
  calendarForm.holidays = holidayList(row).join('\n')
  calendarVisible.value = true
}
async function saveCalendar() {
  // 7 位 0/1 串（周一…周日，必须补齐 7 位）与逗号串日期
  const workdays = Array.from({ length: 7 }, (_, i) => (calendarForm.workdays.includes(i) ? '1' : '0')).join(',')
  const holidays = calendarForm.holidays.split('\n').map((s) => s.trim()).filter(Boolean).join(',')
  await http.put(`/calendars/${calendarForm.id}`, {
    id: calendarForm.id,
    name: calendarForm.name,
    workdays,
    holidays,
  })
  calendarVisible.value = false
  ElMessage.success('已保存')
  await load()
}

onMounted(load)
</script>
