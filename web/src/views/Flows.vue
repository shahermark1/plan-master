<template>
  <div class="page">
    <div class="page-head">
      <h2>{{ planId ? '计划审批记录' : '审批中心' }}</h2>
      <el-button :icon="Refresh" @click="load">刷新</el-button>
    </div>

    <el-alert type="info" :closable="false" style="margin-bottom: 12px"
      title="审批链：区域/城市公司提交 → 项目总复核 → 集团计划主管终审；集团直管项目直接进入集团审批。审批通过后计划版本自动生效。" />

    <el-table :data="rows" stripe border v-loading="loading">
      <el-table-column prop="project_name" label="项目" min-width="150" show-overflow-tooltip />
      <el-table-column prop="plan_name" label="计划" min-width="130" show-overflow-tooltip />
      <el-table-column label="版本" width="70" align="center">
        <template #default="{ row }">V{{ row.version_no }}</template>
      </el-table-column>
      <el-table-column label="业务类型" width="105">
        <template #default="{ row }">{{ bizText(row.biz_type) }}</template>
      </el-table-column>
      <el-table-column label="环节" width="70" align="center">
        <template #default="{ row }">{{ row.current_step }}/{{ row.step_count }}</template>
      </el-table-column>
      <el-table-column prop="reason" label="说明" min-width="130" show-overflow-tooltip />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag size="small" :type="flowTag(row.state)">{{ flowStatus(row.state) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_by" label="提交人" width="95" />
      <el-table-column prop="created_at" label="提交时间" width="150" />
      <el-table-column label="操作" width="90" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="open(row)">处理</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-drawer v-model="drawer" title="审批详情" size="480px">
      <template v-if="current">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="项目">{{ current.project_name }}</el-descriptions-item>
          <el-descriptions-item label="计划">{{ current.plan_name }}</el-descriptions-item>
          <el-descriptions-item label="版本">V{{ current.version_no }}</el-descriptions-item>
          <el-descriptions-item label="业务">{{ bizText(current.biz_type) }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag size="small" :type="flowTag(current.state)">{{ flowStatus(current.state) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="当前环节">{{ current.current_step }}/{{ current.step_count }}</el-descriptions-item>
          <el-descriptions-item label="提交人">{{ current.created_by || '-' }}</el-descriptions-item>
          <el-descriptions-item label="说明">{{ current.reason || '-' }}</el-descriptions-item>
          <el-descriptions-item label="提交时间">{{ current.created_at }}</el-descriptions-item>
          <el-descriptions-item v-if="current.closed_at" label="结束时间">{{ current.closed_at }}</el-descriptions-item>
        </el-descriptions>

        <h4 style="margin: 18px 0 8px">审批进度</h4>
        <el-timeline>
          <el-timeline-item v-for="s in steps" :key="s.id"
            :type="stepType(s)"
            :timestamp="s.acted_at || ''">
            {{ s.seq }}. {{ roleName(s.approver_role) }} · {{ stepStatus(s) }}
            <div v-if="s.comment" class="muted">意见：{{ s.comment }}</div>
            <div v-if="s.approver_user_id" class="muted">处理人 ID：{{ s.approver_user_id }}</div>
          </el-timeline-item>
        </el-timeline>

        <el-input v-if="canApprove && current.state === 'pending'" v-model="comment" type="textarea" :rows="3"
          placeholder="审批意见（可选）" style="margin-top: 10px" />
        <div class="drawer-actions">
          <el-button v-if="canApprove && current.state === 'pending'" type="success" @click="act('approve')">通 过</el-button>
          <el-button v-if="canApprove && current.state === 'pending'" type="danger" @click="act('reject')">退 回</el-button>
          <el-button v-if="canCancel" @click="act('cancel')">撤回</el-button>
          <el-button @click="$router.push(`/plans/${current.plan_id}`)">查看计划</el-button>
        </div>
      </template>
    </el-drawer>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Refresh } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import http from '../api'

const rows = ref([])
const loading = ref(false)
const drawer = ref(false)
const current = ref(null)
const steps = ref([])
const comment = ref('')

const route = useRoute()
const planId = computed(() => Number(route.params.id) || 0)

const me = JSON.parse(localStorage.getItem('pm_user') || '{}')
const perms = me.perms || []
const canApprove = computed(() => me.all || perms.includes('plan.approve'))
const canCancel = computed(() => {
  const f = current.value
  if (!f || f.state !== 'pending') return false
  return f.created_by === me.user?.username || me.all || me.user?.role_code === 'admin'
})

const bizText = (b) => ({ plan_submit: '计划提交', plan_adjust: '计划调整' }[b] || b)
const flowStatus = (s) => ({ pending: '审批中', approved: '已通过', rejected: '已退回', cancelled: '已撤回', withdrawn: '已撤回' }[s] || s)
const flowTag = (s) => ({ pending: 'warning', approved: 'success', rejected: 'danger', cancelled: 'info', withdrawn: 'info' }[s] || 'info')
const roleName = (r) => ({ admin: '系统管理员', group: '集团计划主管', region: '区域计划专员', city: '城市公司计划专员', pm: '项目总', viewer: '只读查看' }[r] || r || '-')

// 步骤状态由 action + 流程当前环节推导（后端步骤只有 action: pending/approve/reject）
function stepStatus(s) {
  if (s.action === 'approve') return '已通过'
  if (s.action === 'reject') return '已退回'
  const f = current.value
  if (f && f.state === 'pending' && s.seq === f.current_step) return '待处理'
  return '未开始'
}
function stepType(s) {
  const t = stepStatus(s)
  if (t === '已通过') return 'success'
  if (t === '已退回') return 'danger'
  if (t === '待处理') return 'warning'
  return 'info'
}

async function load() {
  loading.value = true
  try {
    const res = await http.get(planId.value ? `/plans/${planId.value}/flows` : '/flows/pending')
    rows.value = res.data || []
  } finally {
    loading.value = false
  }
}

async function open(row) {
  const res = await http.get(`/flows/${row.id}`)
  current.value = res.data.flow || row
  steps.value = res.data.steps || []
  comment.value = ''
  drawer.value = true
}

async function act(action) {
  const id = current.value.id
  if (action === 'cancel') {
    await http.post(`/flows/${id}/cancel`)
  } else {
    await http.post(`/flows/${id}/${action}`, { comment: comment.value })
  }
  ElMessage.success('已处理')
  drawer.value = false
  await load()
}

onMounted(load)
</script>

<style scoped>
.drawer-actions { display: flex; gap: 8px; margin-top: 16px; flex-wrap: wrap; }
</style>


