<template>
  <div class="page" v-if="detail">
    <div class="page-head">
      <div>
        <h2>{{ detail.project?.name }} · {{ detail.plan?.name }}</h2>
        <div class="muted" style="margin-top: 4px">
          {{ detail.project?.org_name }} · {{ detail.project?.business_type }} ·
          计划 {{ detail.project_start }} ~ {{ detail.project_finish }} ·
          日历 {{ detail.plan?.calendar_id }}
        </div>
      </div>
      <div class="actions">
        <el-select v-model="versionId" style="width: 200px" @change="load">
          <el-option v-for="v in detail.versions" :key="v.id" :label="`V${v.version_no} ${kindText(v.kind)} ${stateText(v.state)}`" :value="v.id" />
        </el-select>
        <el-button :icon="Download" @click="exportPlan">导出</el-button>
        <el-button :icon="Upload" :disabled="!detail.editable" @click="pickImport">导入</el-button>
        <el-button :disabled="!detail.editable" @click="openNewVersion">新增版本</el-button>
        <el-button :disabled="!canAdjust || detail.version?.state !== 'approved'" @click="setBaseline">设为基线</el-button>
        <el-button type="primary" :disabled="!canSubmit || !detail.editable || detail.version?.state !== 'draft'" @click="openSubmit">提交审批</el-button>
        <el-button type="primary" :icon="Check" :disabled="!detail.editable || !dirty" :loading="saving" @click="save">保存</el-button>
      </div>
    </div>

    <el-alert v-if="detail.warnings?.length" type="warning" :closable="false" style="margin-bottom: 10px">
      <template #title>
        <span v-for="(w, i) in detail.warnings" :key="i" style="margin-right: 14px">{{ w }}</span>
      </template>
    </el-alert>
    <el-alert v-if="detail.conflicts?.length" type="error" :closable="false" style="margin-bottom: 10px"
      :title="detail.conflicts.map((c) => (typeof c === 'string' ? c : c.Msg || c.msg || '依赖冲突')).join('；')" />

    <div class="summary">
      <el-tag type="info" effect="plain">节点 {{ detail.items.length }}</el-tag>
      <el-tag type="success" effect="plain">里程碑 {{ milestones }}</el-tag>
      <el-tag type="danger" effect="plain">关键节点 {{ criticalCount }}</el-tag>
      <span class="legend"><i class="dot green" />绿灯</span>
      <span class="legend"><i class="dot yellow" />黄灯</span>
      <span class="legend"><i class="dot red" />红灯</span>
      <span class="legend"><i class="dot gray" />灰灯</span>
      <el-tag v-if="detail.version" size="small" :type="stateTag(detail.version.state)">{{ stateText(detail.version.state) }}</el-tag>
      <el-tag v-if="detail.flow" size="small" :type="flowTag(detail.flow.state)">审批：{{ flowText(detail.flow.state) }}</el-tag>
    </div>

    <el-tabs v-model="tab" class="card" style="margin-top: 12px">
      <el-tab-pane label="甘特图" name="gantt">
        <Gantt :items="detail.items" :deps="detail.deps" @select="onSelect" />
      </el-tab-pane>
      <el-tab-pane label="节点表" name="table">
        <el-table :data="detail.items" size="small" border max-height="520" @row-click="onSelect">
          <el-table-column prop="code" label="编号" width="90" fixed />
          <el-table-column prop="wbs" label="WBS" width="80" />
          <el-table-column prop="name" label="节点名称" min-width="200" show-overflow-tooltip />
          <el-table-column label="里程碑" width="70" align="center">
            <template #default="{ row }"><el-tag v-if="row.is_milestone" size="small" type="warning">是</el-tag></template>
          </el-table-column>
          <el-table-column label="工期" width="90" align="center">
            <template #default="{ row }">
              <el-input-number v-if="detail.editable" v-model="row.duration_days" :min="0" :max="999" size="small" controls-position="right" style="width: 74px" @change="dirty = true" />
              <span v-else>{{ row.duration_days }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="start_date" label="计划开始" width="105" />
          <el-table-column prop="finish_date" label="计划完成" width="105" />
          <el-table-column label="关键" width="60" align="center">
            <template #default="{ row }"><span v-if="row.critical" class="danger">●</span></template>
          </el-table-column>
          <el-table-column prop="float_days" label="总时差" width="70" align="center" />
          <el-table-column label="亮灯" width="80" align="center">
            <template #default="{ row }"><el-tag size="small" :type="lightTag(row.light)">{{ row.light_text }}</el-tag></template>
          </el-table-column>
          <el-table-column label="计划进度" width="90" align="center">
            <template #default="{ row }">{{ row.planned_progress }}%</template>
          </el-table-column>
          <el-table-column label="实际进度" width="120" align="center">
            <template #default="{ row }">
              <el-input-number v-if="editableActual" v-model="row.actual_progress" :min="0" :max="100" :step="5"
                size="small" controls-position="right" style="width: 96px" @change="dirty = true" />
              <span v-else>{{ row.actual_progress }}%</span>
            </template>
          </el-table-column>
          <el-table-column label="实际开始" width="120">
            <template #default="{ row }">
              <el-date-picker v-if="editableActual" v-model="row.actual_start" type="date" value-format="YYYY-MM-DD" size="small" style="width: 108px" />
              <span v-else>{{ row.actual_start }}</span>
            </template>
          </el-table-column>
          <el-table-column label="实际完成" width="120">
            <template #default="{ row }">
              <el-date-picker v-if="editableActual" v-model="row.actual_finish" type="date" value-format="YYYY-MM-DD" size="small" style="width: 108px" />
              <span v-else>{{ row.actual_finish }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="owner" label="负责人" width="90" />
          <el-table-column prop="duty_role" label="责任部门" width="110" />
          <el-table-column label="操作" width="100" fixed="right">
            <template #default="{ row }">
              <el-button v-if="editableActual" link type="primary" @click.stop="saveActual(row)">保存实际</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
      <el-tab-pane label="依赖关系" name="deps">
        <div class="deps-head">
          <span class="muted">强依赖参与推算；弱依赖只提示冲突。FS 的 lag=0 表示紧接前驱完成后的下一个工作日。</span>
          <el-button v-if="detail.editable" size="small" type="primary" :icon="Plus" @click="addDep">添加依赖</el-button>
        </div>
        <el-table :data="deps" size="small" border max-height="440">
          <el-table-column label="前置" width="180">
            <template #default="{ row }">
              <el-select v-if="detail.editable" v-model="row.pred_code" filterable size="small" style="width: 100%" @change="dirty = true">
                <el-option v-for="it in detail.items" :key="it.code" :label="`${it.code} ${it.name}`" :value="it.code" />
              </el-select>
              <span v-else>{{ row.pred_code }}</span>
            </template>
          </el-table-column>
          <el-table-column label="类型" width="100">
            <template #default="{ row }">
              <el-select v-if="detail.editable" v-model="row.dep_type" size="small" @change="dirty = true">
                <el-option v-for="t in ['FS', 'SS', 'FF', 'SF']" :key="t" :label="t" :value="t" />
              </el-select>
              <span v-else>{{ row.dep_type }}</span>
            </template>
          </el-table-column>
          <el-table-column label="后置" width="180">
            <template #default="{ row }">
              <el-select v-if="detail.editable" v-model="row.succ_code" filterable size="small" style="width: 100%" @change="dirty = true">
                <el-option v-for="it in detail.items" :key="it.code" :label="`${it.code} ${it.name}`" :value="it.code" />
              </el-select>
              <span v-else>{{ row.succ_code }}</span>
            </template>
          </el-table-column>
          <el-table-column label="延后天数" width="130">
            <template #default="{ row }">
              <el-input-number v-if="detail.editable" v-model="row.lag_days" size="small" :min="-365" :max="365" style="width: 100%" @change="dirty = true" />
              <span v-else>{{ row.lag_days }}</span>
            </template>
          </el-table-column>
          <el-table-column label="强度" width="110">
            <template #default="{ row }">
              <el-select v-if="detail.editable" v-model="row.strength" size="small" @change="dirty = true">
                <el-option label="强依赖" value="strong" />
                <el-option label="弱依赖" value="weak" />
              </el-select>
              <span v-else>{{ row.strength === 'weak' ? '弱依赖' : '强依赖' }}</span>
            </template>
          </el-table-column>
          <el-table-column v-if="detail.editable" label="操作" width="80">
            <template #default="{ $index }">
              <el-button link type="danger" @click="deps.splice($index, 1); dirty = true">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="versionVisible" title="新增计划版本" width="440px">
      <el-form label-width="90px">
        <el-form-item label="类型">
          <el-select v-model="newVer.kind" style="width: 100%">
            <el-option label="调整版（计划变更）" value="adjustment" />
            <el-option label="基线版" value="baseline" />
          </el-select>
        </el-form-item>
        <el-form-item label="变更分类">
          <el-select v-model="newVer.category" style="width: 100%">
            <el-option v-for="c in ['进度调整', '范围变更', '资源变化', '其他']" :key="c" :label="c" :value="c" />
          </el-select>
        </el-form-item>
        <el-form-item label="原因"><el-input v-model="newVer.reason" type="textarea" :rows="3" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="versionVisible = false">取消</el-button>
        <el-button type="primary" @click="createVersion">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="submitVisible" title="提交审批" width="440px">
      <el-form label-width="90px">
        <el-form-item label="业务类型">
          <el-select v-model="submitForm.biz_type" style="width: 100%">
            <el-option label="计划提交" value="plan_submit" />
            <el-option label="计划调整（仅调整版本）" value="plan_adjust" :disabled="detail.version?.kind !== 'adjustment'" />
          </el-select>
        </el-form-item>
        <el-form-item label="说明"><el-input v-model="submitForm.reason" type="textarea" :rows="3" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="submitVisible = false">取消</el-button>
        <el-button type="primary" @click="submitPlan">提交</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="selectVisible" title="节点信息" width="420px">
      <el-descriptions :column="1" border v-if="selected">
        <el-descriptions-item label="编号">{{ selected.code }}</el-descriptions-item>
        <el-descriptions-item label="名称">{{ selected.name }}</el-descriptions-item>
        <el-descriptions-item label="WBS">{{ selected.wbs }}</el-descriptions-item>
        <el-descriptions-item label="计划">{{ selected.start_date }} ~ {{ selected.finish_date }}</el-descriptions-item>
        <el-descriptions-item label="最早">{{ selected.es }} ~ {{ selected.ef }}</el-descriptions-item>
        <el-descriptions-item label="最晚">{{ selected.ls }} ~ {{ selected.lf }}</el-descriptions-item>
        <el-descriptions-item label="总时差">{{ selected.float_days }} 天</el-descriptions-item>
        <el-descriptions-item label="关键节点">{{ selected.critical ? '是' : '否' }}</el-descriptions-item>
        <el-descriptions-item label="进度">{{ selected.actual_progress }}% / 计划 {{ selected.planned_progress }}%</el-descriptions-item>
        <el-descriptions-item label="亮灯">{{ selected.light_text }}（逾期 {{ selected.overdue_days }} 天）</el-descriptions-item>
        <el-descriptions-item label="负责人">{{ selected.owner || '-' }} / {{ selected.duty_role || '-' }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Check, Download, Plus, Upload } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import http, { downloadFile } from '../api'
import Gantt from '../components/Gantt.vue'

const route = useRoute()
const detail = ref(null)
const versionId = ref(0)
const tab = ref('gantt')
const dirty = ref(false)
const saving = ref(false)
const selectVisible = ref(false)
const selected = ref(null)
const versionVisible = ref(false)
const submitVisible = ref(false)
const newVer = reactive({ kind: 'adjustment', reason: '', category: '进度调整' })
const submitForm = reactive({ biz_type: 'plan_submit', reason: '' })
const deps = ref([])

const planId = computed(() => route.params.id)
const me = JSON.parse(localStorage.getItem('pm_user') || '{}')
const perms = me.perms || []
const can = (code) => me.all || perms.includes(code)
const editableActual = computed(() => can('plan.write') && detail.value?.editable)
const canAdjust = computed(() => can('plan.adjust'))
const canSubmit = computed(() => can('plan.submit'))

const milestones = computed(() => detail.value?.items.filter((x) => x.is_milestone).length || 0)
const criticalCount = computed(() => detail.value?.items.filter((x) => x.critical).length || 0)

async function load() {
  const url = versionId.value
    ? `/plans/${planId.value}/versions/${versionId.value}`
    : `/plans/${planId.value}`
  const res = await http.get(url)
  detail.value = res.data
  versionId.value = res.data.version?.id || 0
  deps.value = (res.data.deps || []).map((d) => ({ ...d }))
  dirty.value = false
}

// 版本种类：后端 plan_versions.kind（draft/baseline/adjustment）
const kindText = (k) => ({ draft: '草稿版', baseline: '基线版', adjustment: '调整版', adjust: '调整版' }[k] || k || '')
// 版本状态：后端 plan_versions.state（draft/in_review/approved/rejected/superseded）
const stateText = (s) => ({
  draft: '草稿', in_review: '审批中', approved: '已批准', rejected: '已退回',
  superseded: '已替代', stopped: '已停用', baselined: '已基线',
}[s] || s || '')
const stateTag = (s) => ({
  approved: 'success', baselined: 'success', in_review: 'warning', rejected: 'danger',
}[s] || 'info')
// 审批流状态：后端 flows.state（pending/approved/rejected/cancelled）
const flowText = (s) => ({ pending: '审批中', approved: '已通过', rejected: '已驳回', cancelled: '已撤回' }[s] || s || '')
const flowTag = (s) => ({ approved: 'success', rejected: 'danger', cancelled: 'info' }[s] || 'warning')
function lightTag(l) {
  return { green: 'success', yellow: 'warning', red: 'danger' }[l] || 'info'
}

function onSelect(row) {
  selected.value = row
  selectVisible.value = true
}

function addDep() {
  deps.value.push({ pred_code: '', succ_code: '', dep_type: 'FS', lag_days: 0, strength: 'strong' })
  dirty.value = true
}

async function save() {
  saving.value = true
  try {
    const codeSet = new Set(detail.value.items.map((it) => it.code))
    // 后端要求依赖两端节点必须存在，保存前剔除失效依赖并去重
    const seen = new Set()
    const valid = deps.value.filter((d) => {
      if (!d.pred_code || !d.succ_code || d.pred_code === d.succ_code) return false
      if (!codeSet.has(d.pred_code) || !codeSet.has(d.succ_code)) return false
      const key = `${d.pred_code}|${d.succ_code}|${d.dep_type || 'FS'}`
      if (seen.has(key)) return false
      seen.add(key)
      return true
    })
    // 后端 content 接口以 deps[] 为准；同时按 succ_code 反推 pred_codes 一并携带，保持兼容
    const predsOf = (code) => valid.filter((d) => d.succ_code === code).map((d) => d.pred_code)
    const items = detail.value.items.map((it) => ({
      id: it.id, version_id: it.version_id, parent_code: it.parent_code, code: it.code,
      name: it.name, wbs: it.wbs, is_milestone: it.is_milestone, duration_days: it.duration_days,
      start_date: it.start_date, finish_date: it.finish_date, constraint_start: it.constraint_start,
      actual_start: it.actual_start, actual_finish: it.actual_finish,
      planned_progress: it.planned_progress, actual_progress: it.actual_progress,
      duty_role: it.duty_role, owner: it.owner, source_std_code: it.source_std_code,
      sort: it.sort, pred_codes: predsOf(it.code),
    }))
    await http.put(`/plans/${planId.value}/versions/${versionId.value}/content`, { items, deps: valid })
    ElMessage.success('已保存并重新推算')
    await load()
  } finally {
    saving.value = false
  }
}

async function saveActual(row) {
  await http.put(`/plans/${planId.value}/versions/${versionId.value}/items/${row.code}`, {
    actual_start: row.actual_start || '',
    actual_finish: row.actual_finish || '',
    progress: Math.min(100, Math.max(0, Number(row.actual_progress) || 0)),
  })
  ElMessage.success('实际进度已更新')
  await load()
}

function exportPlan() {
  downloadFile(`/plans/${planId.value}/versions/${versionId.value}/export`)
}

function pickImport() {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = '.xlsx'
  input.onchange = async () => {
    const f = input.files[0]
    if (!f) return
    const fd = new FormData()
    fd.append('file', f)
    await ElMessageBox.confirm('导入将覆盖当前草稿的节点内容（依赖保留），是否继续？', '导入 Excel')
    const res = await http.post(`/plans/${planId.value}/versions/${versionId.value}/import`, fd)
    const errs = res.data.errors || []
    if (errs.length) {
      ElMessage.warning(`导入完成，${errs.length} 行有问题`)
    } else {
      ElMessage.success('导入成功')
    }
    await load()
  }
  input.click()
}

function openNewVersion() {
  versionVisible.value = true
}
async function createVersion() {
  const res = await http.post(`/plans/${planId.value}/versions`, {
    from_version_id: versionId.value, kind: newVer.kind, reason: newVer.reason, category: newVer.category,
  })
  versionVisible.value = false
  versionId.value = res.data.version_id
  ElMessage.success('已创建新版本')
  await load()
}

async function setBaseline() {
  await ElMessageBox.confirm('设为基线后，该版本将用于偏差对比，是否继续？', '设为基线')
  await http.post(`/plans/${planId.value}/versions/${versionId.value}/baseline`)
  ElMessage.success('已设为基线')
  await load()
}

function openSubmit() {
  submitForm.biz_type = detail.value?.version?.kind === 'adjustment' ? 'plan_adjust' : 'plan_submit'
  submitVisible.value = true
}
async function submitPlan() {
  const res = await http.post(`/plans/${planId.value}/versions/${versionId.value}/submit`, submitForm)
  submitVisible.value = false
  ElMessage.success(res.data?.flow_id ? `已提交，审批单号 ${res.data.flow_id}` : '已提交，进入审批流程')
  await load()
}

onMounted(load)
</script>

<style scoped>
.actions { display: flex; gap: 8px; flex-wrap: wrap; }
.summary { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.deps-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
</style>
