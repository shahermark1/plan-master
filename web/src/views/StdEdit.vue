<template>
  <div class="page" v-if="detail">
    <div class="page-head">
      <div>
        <h2>{{ detail.template?.name }}</h2>
        <div class="muted" style="margin-top: 4px">{{ detail.template?.business_type }} · {{ detail.template?.note }}</div>
      </div>
      <div class="actions">
        <el-select v-model="versionId" style="width: 220px" @change="load">
          <el-option v-for="v in detail.versions" :key="v.id"
            :label="`V${v.version_no} ${stateText(v.state)}`" :value="v.id" />
        </el-select>
        <el-button @click="newDraft">新建草稿</el-button>
        <el-button :icon="Download" @click="exportStd">导出</el-button>
        <el-button :icon="Upload" :disabled="!detail.editable" @click="pickImport">导入</el-button>
        <el-button type="primary" :icon="Check" :disabled="!detail.editable" :loading="saving" @click="save">保存</el-button>
        <el-button type="success" :disabled="!detail.editable" @click="publish">发布</el-button>
      </div>
    </div>

    <el-alert v-if="detail.editable" type="info" :closable="false" style="margin-bottom: 12px"
      title="当前版本为草稿，可编辑节点与依赖；发布后生成新版本号，历史项目计划不受影响。" />

    <el-tabs v-model="tab" class="card">
      <el-tab-pane label="节点" name="nodes">
        <div class="toolbar">
          <span class="muted">共 {{ nodes.length }} 个节点，{{ milestones }} 个里程碑，标准总工期 {{ totalDays }} 个工作日</span>
          <el-button v-if="detail.editable" size="small" type="primary" :icon="Plus" @click="openNode">新增节点</el-button>
        </div>
        <el-table :data="nodes" size="small" border max-height="560">
          <el-table-column prop="code" label="编号" width="90" />
          <el-table-column prop="wbs" label="WBS" width="80" />
          <el-table-column prop="name" label="节点名称" min-width="220" show-overflow-tooltip />
          <el-table-column prop="parent_code" label="父节点" width="100" />
          <el-table-column label="里程碑" width="80" align="center">
            <template #default="{ row }">
              <el-switch v-if="detail.editable" v-model="row.is_milestone" :active-value="1" :inactive-value="0" size="small" @change="onMilestoneChange(row)" />
              <el-tag v-else-if="row.is_milestone" size="small" type="warning">是</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="工期(工作日)" width="130" align="center">
            <template #default="{ row }">
              <el-input-number v-if="detail.editable && !row.is_milestone" v-model="row.duration_days" :min="0" :max="999" size="small" style="width: 100%" @change="dirty = true" />
              <span v-else>{{ row.duration_days }}</span>
            </template>
          </el-table-column>
          <el-table-column label="责任部门" width="140">
            <template #default="{ row }">
              <el-input v-if="detail.editable" v-model="row.duty_role" size="small" @change="dirty = true" />
              <span v-else>{{ row.duty_role }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="sort" label="排序" width="80" align="center" />
          <el-table-column v-if="detail.editable" label="操作" width="80">
            <template #default="{ $index, row }">
              <el-button link type="danger" @click="removeNode($index, row.code)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="依赖" name="deps">
        <div class="toolbar">
          <span class="muted">强依赖参与推算，弱依赖仅提示；FS 的 lag=0 表示前驱完成后的下一个工作日。</span>
          <el-button v-if="detail.editable" size="small" type="primary" :icon="Plus" @click="addDep">添加依赖</el-button>
        </div>
        <el-table :data="deps" size="small" border max-height="480">
          <el-table-column label="前置" width="220">
            <template #default="{ row }">
              <el-select v-if="detail.editable" v-model="row.pred_code" filterable size="small" style="width: 100%" @change="dirty = true">
                <el-option v-for="n in nodes" :key="n.code" :label="`${n.code} ${n.name}`" :value="n.code" />
              </el-select>
              <span v-else>{{ row.pred_code }}</span>
            </template>
          </el-table-column>
          <el-table-column label="类型" width="110">
            <template #default="{ row }">
              <el-select v-if="detail.editable" v-model="row.dep_type" size="small" @change="dirty = true">
                <el-option v-for="t in ['FS', 'SS', 'FF', 'SF']" :key="t" :label="t" :value="t" />
              </el-select>
              <span v-else>{{ row.dep_type }}</span>
            </template>
          </el-table-column>
          <el-table-column label="后置" width="220">
            <template #default="{ row }">
              <el-select v-if="detail.editable" v-model="row.succ_code" filterable size="small" style="width: 100%" @change="dirty = true">
                <el-option v-for="n in nodes" :key="n.code" :label="`${n.code} ${n.name}`" :value="n.code" />
              </el-select>
              <span v-else>{{ row.succ_code }}</span>
            </template>
          </el-table-column>
          <el-table-column label="延后" width="130">
            <template #default="{ row }">
              <el-input-number v-if="detail.editable" v-model="row.lag_days" size="small" :min="-365" :max="365" style="width: 100%" @change="dirty = true" />
              <span v-else>{{ row.lag_days }}</span>
            </template>
          </el-table-column>
          <el-table-column label="强度" width="120">
            <template #default="{ row }">
              <el-select v-if="detail.editable" v-model="row.strength" size="small" @change="dirty = true">
                <el-option label="强依赖" value="strong" />
                <el-option label="弱依赖" value="weak" />
              </el-select>
              <span v-else>{{ row.strength === 'weak' ? '弱' : '强' }}</span>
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

    <el-dialog v-model="nodeVisible" title="新增节点" width="440px">
      <el-form label-width="90px">
        <el-form-item label="编号" required><el-input v-model="nodeForm.code" placeholder="如 N06" /></el-form-item>
        <el-form-item label="名称" required><el-input v-model="nodeForm.name" /></el-form-item>
        <el-form-item label="WBS"><el-input v-model="nodeForm.wbs" placeholder="如 1.6" /></el-form-item>
        <el-form-item label="父节点">
          <el-select v-model="nodeForm.parent_code" clearable style="width: 100%">
            <el-option v-for="n in nodes" :key="n.code" :label="`${n.code} ${n.name}`" :value="n.code" />
          </el-select>
        </el-form-item>
        <el-form-item label="里程碑"><el-switch v-model="nodeForm.is_milestone" :active-value="1" :inactive-value="0" @change="onFormMilestoneChange" /></el-form-item>
        <el-form-item label="工期">
          <el-input-number v-model="nodeForm.duration_days" :min="0" :max="999" :disabled="nodeForm.is_milestone === 1" />
          <span v-if="nodeForm.is_milestone === 1" class="muted" style="margin-left: 8px">里程碑工期固定为 0</span>
        </el-form-item>
        <el-form-item label="责任部门"><el-input v-model="nodeForm.duty_role" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="nodeVisible = false">取消</el-button>
        <el-button type="primary" @click="addNode">添加</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Check, Download, Plus, Upload } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import http, { downloadFile } from '../api'

const route = useRoute()
const detail = ref(null)
const nodes = ref([])
const deps = ref([])
const versionId = ref(0)
const tab = ref('nodes')
const dirty = ref(false)
const saving = ref(false)
const nodeVisible = ref(false)
const nodeForm = reactive({ code: '', name: '', wbs: '', parent_code: '', is_milestone: 0, duration_days: 5, duty_role: '工程部' })

const milestones = computed(() => nodes.value.filter((n) => n.is_milestone).length)
const totalDays = computed(() => nodes.value.reduce((s, n) => s + (n.is_milestone ? 0 : n.duration_days || 0), 0))

// 版本状态：后端 std_versions.state（draft/published/stopped）
const stateText = (s) => ({ draft: '草稿', published: '已发布', stopped: '已停用', archived: '已归档' }[s] || s || '-')

async function load() {
  const url = versionId.value ? `/std/versions/${versionId.value}` : `/std/${route.params.id}`
  const res = await http.get(url)
  detail.value = res.data
  nodes.value = (res.data.nodes || []).map((n) => ({ ...n }))
  deps.value = (res.data.deps || []).map((d) => ({ ...d }))
  versionId.value = res.data.version?.id || 0
  dirty.value = false
}

async function save() {
  saving.value = true
  try {
    // 后端约束「里程碑工期必为 0」：保存前统一归零，is_milestone 归一为 0/1
    const payloadNodes = nodes.value.map((n) => ({
      ...n,
      is_milestone: n.is_milestone ? 1 : 0,
      duration_days: n.is_milestone ? 0 : Number(n.duration_days) || 0,
    }))
    const codes = new Set(payloadNodes.map((n) => n.code))
    // 后端校验：依赖两端节点必须存在、不能自依赖、同 pred+succ+type 不可重复
    const seen = new Set()
    const valid = deps.value.filter((d) => {
      if (!d.pred_code || !d.succ_code || d.pred_code === d.succ_code) return false
      if (!codes.has(d.pred_code) || !codes.has(d.succ_code)) return false
      const key = `${d.pred_code}|${d.succ_code}|${d.dep_type || 'FS'}`
      if (seen.has(key)) return false
      seen.add(key)
      return true
    })
    await http.put(`/std/versions/${versionId.value}/content`, { nodes: payloadNodes, deps: valid })
    ElMessage.success('已保存')
    await load()
  } finally {
    saving.value = false
  }
}

async function publish() {
  await ElMessageBox.confirm('发布后当前草稿将被冻结并启用模板，历史项目计划不受影响，是否继续？', '发布标准工期')
  await save()
  await http.post(`/std/versions/${versionId.value}/publish`, { note: '' })
  ElMessage.success('已发布')
  await load()
}

async function newDraft() {
  // 后端 /std/:id/drafts 只返回 {ok:true}，新建后重置版本再重新加载以定位新草稿
  await http.post(`/std/${route.params.id}/drafts`, { note: '新建草稿' })
  ElMessage.success('已创建新草稿')
  versionId.value = 0
  await load()
}

function onMilestoneChange(row) {
  if (row.is_milestone) row.duration_days = 0
  dirty.value = true
}
function onFormMilestoneChange(val) {
  if (val === 1) nodeForm.duration_days = 0
}

function openNode() {
  Object.assign(nodeForm, { code: '', name: '', wbs: '', parent_code: '', is_milestone: 0, duration_days: 5, duty_role: '工程部' })
  nodeVisible.value = true
}
function addNode() {
  if (!nodeForm.code || !nodeForm.name) return ElMessage.warning('请填写编号和名称')
  if (nodes.value.some((n) => n.code === nodeForm.code)) return ElMessage.warning('编号已存在')
  nodes.value.push({
    ...nodeForm,
    is_milestone: nodeForm.is_milestone ? 1 : 0,
    duration_days: nodeForm.is_milestone ? 0 : Number(nodeForm.duration_days) || 0,
    sort: nodes.value.length + 1,
  })
  dirty.value = true
  nodeVisible.value = false
}
function removeNode(idx, code) {
  nodes.value.splice(idx, 1)
  // 依赖与子节点的父编码同步清理，避免保存时引用不存在的节点
  deps.value = deps.value.filter((d) => d.pred_code !== code && d.succ_code !== code)
  nodes.value.forEach((n) => {
    if (n.parent_code === code) n.parent_code = ''
  })
  dirty.value = true
}
function addDep() {
  deps.value.push({ pred_code: '', succ_code: '', dep_type: 'FS', lag_days: 0, strength: 'strong' })
  dirty.value = true
}

function exportStd() {
  downloadFile(`/std/versions/${versionId.value}/export`)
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
    const res = await http.post(`/std/versions/${versionId.value}/import`, fd)
    const errs = res.data.errors || []
    if (errs.length) ElMessage.warning(`导入完成，${errs.length} 行有问题`)
    else ElMessage.success('导入成功')
    await load()
  }
  input.click()
}

onMounted(load)
</script>

<style scoped>
.actions { display: flex; gap: 8px; flex-wrap: wrap; }
.toolbar { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
</style>
