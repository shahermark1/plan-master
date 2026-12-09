<template>
  <div class="page">
    <div class="page-head">
      <h2>计划看板</h2>
      <el-button :icon="Download" @click="exportBoard">导出当前看板</el-button>
    </div>

    <el-tabs v-model="tab" @tab-change="load">
      <el-tab-pane label="项目计划看板" name="project" />
      <el-tab-pane label="节点看板" name="node" />
      <el-tab-pane label="标准工期看板" name="std" />
      <el-tab-pane label="城市公司看板" name="org" />
    </el-tabs>

    <div class="card">
      <div v-if="tab === 'node'" style="margin-bottom: 10px; display: flex; gap: 12px; align-items: center">
        <el-checkbox v-model="onlyMilestone" @change="load">只看里程碑</el-checkbox>
        <el-select v-model="light" clearable placeholder="亮灯筛选" style="width: 140px" @change="load">
          <el-option label="红灯" value="red" />
          <el-option label="黄灯" value="yellow" />
          <el-option label="绿灯" value="green" />
          <el-option label="灰灯" value="gray" />
        </el-select>
      </div>

      <el-table v-if="tab === 'project'" :data="rows" size="small" border max-height="600" v-loading="loading">
        <el-table-column prop="project_name" label="项目" min-width="180" show-overflow-tooltip />
        <el-table-column prop="org_name" label="城市公司" width="130" />
        <el-table-column prop="business_type" label="业务" width="90" />
        <el-table-column label="版本" width="130">
          <template #default="{ row }">
            <span v-if="row.version_no">V{{ row.version_no }}</span>
            <span v-else class="muted">-</span>
            <el-tag v-if="row.version_state" size="small" :type="versionTag(row.version_state)" style="margin-left: 4px">{{ versionState(row.version_state) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="计划状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag size="small" :type="planTag(row.plan_state)">{{ planState(row.plan_state) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="节点" width="90" align="center">
          <template #default="{ row }">{{ row.done }}/{{ row.total }}</template>
        </el-table-column>
        <el-table-column label="里程碑" width="90" align="center">
          <template #default="{ row }">{{ row.milestones_done }}/{{ row.milestones }}</template>
        </el-table-column>
        <el-table-column label="计划/实际进度" width="150" align="center">
          <template #default="{ row }">{{ row.planned_progress }}% / {{ row.actual_progress }}%</template>
        </el-table-column>
        <el-table-column label="红/黄/绿/灰" width="130" align="center">
          <template #default="{ row }">
            <span class="danger">{{ row.red }}</span> /
            <span class="warn">{{ row.yellow }}</span> /
            <span class="ok">{{ row.green }}</span> /
            <span class="muted">{{ row.gray }}</span>
          </template>
        </el-table-column>
        <el-table-column label="最大逾期" width="90" align="center">
          <template #default="{ row }">
            <span :class="row.max_overdue > 0 ? 'danger' : ''">{{ row.max_overdue > 0 ? '+' + row.max_overdue : '0' }} 天</span>
          </template>
        </el-table-column>
        <el-table-column label="亮灯" width="80" align="center">
          <template #default="{ row }">
            <el-tag size="small" :type="lightTag(row.light)">{{ lightText(row.light) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="project_start" label="计划开始" width="105" />
        <el-table-column prop="project_finish" label="计划完成" width="105" />
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="!row.plan_id" @click="$router.push(`/plans/${row.plan_id}`)">查看</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-table v-else-if="tab === 'node'" :data="rows" size="small" border max-height="600" v-loading="loading">
        <el-table-column prop="project_name" label="项目" min-width="170" show-overflow-tooltip />
        <el-table-column prop="org_name" label="城市公司" width="120" />
        <el-table-column prop="code" label="编号" width="80" />
        <el-table-column prop="name" label="节点" min-width="180" show-overflow-tooltip />
        <el-table-column label="里程碑" width="80" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.is_milestone" size="small" type="warning" effect="plain">里程碑</el-tag>
            <span v-else class="muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="es" label="计划开始" width="105" />
        <el-table-column prop="ef" label="计划完成" width="105" />
        <el-table-column prop="actual_start" label="实际开始" width="105" />
        <el-table-column prop="actual_finish" label="实际完成" width="105" />
        <el-table-column label="计划/实际" width="110" align="center">
          <template #default="{ row }">{{ row.planned_progress }}% / {{ row.actual_progress }}%</template>
        </el-table-column>
        <el-table-column label="亮灯" width="80" align="center">
          <template #default="{ row }">
            <el-tag size="small" :type="lightTag(row.light)">{{ row.light_text || lightText(row.light) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="逾期" width="80" align="center">
          <template #default="{ row }">{{ row.overdue_days > 0 ? '+' + row.overdue_days : 0 }} 天</template>
        </el-table-column>
        <el-table-column prop="owner" label="负责人" width="90" />
      </el-table>

      <el-table v-else-if="tab === 'std'" :data="rows" size="small" border max-height="600" v-loading="loading">
        <el-table-column prop="name" label="标准名称" min-width="200" />
        <el-table-column prop="business_type" label="业务类型" width="110" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="stdTag(row.state)">{{ stdState(row.state) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="版本" width="90" align="center">
          <template #default="{ row }">V{{ row.version_no }}</template>
        </el-table-column>
        <el-table-column prop="node_count" label="节点" width="80" align="center" />
        <el-table-column prop="milestones" label="里程碑" width="90" align="center" />
        <el-table-column prop="total_days" label="总工期" width="90" align="center" />
        <el-table-column prop="used_projects" label="引用项目" width="90" align="center" />
        <el-table-column label="平均偏差" width="100" align="center">
          <template #default="{ row }">
            <span :class="row.avg_deviation > 0 ? 'danger' : ''">{{ row.avg_deviation > 0 ? '+' : '' }}{{ row.avg_deviation }} 天</span>
          </template>
        </el-table-column>
        <el-table-column prop="published_at" label="发布时间" width="160" />
      </el-table>

      <el-table v-else :data="rows" size="small" border max-height="600" v-loading="loading">
        <el-table-column prop="org_name" label="城市公司" min-width="160" />
        <el-table-column prop="level" label="层级" width="70" align="center" />
        <el-table-column prop="projects" label="项目数" width="90" align="center" />
        <el-table-column prop="with_plan" label="有计划的" width="100" align="center" />
        <el-table-column label="覆盖率" width="90" align="center">
          <template #default="{ row }">{{ row.coverage }}%</template>
        </el-table-column>
        <el-table-column label="节点完成" width="120" align="center">
          <template #default="{ row }">{{ row.done_nodes }}/{{ row.total_nodes }}</template>
        </el-table-column>
        <el-table-column label="计划/实际进度" width="150" align="center">
          <template #default="{ row }">{{ row.avg_planned }}% / {{ row.avg_actual }}%</template>
        </el-table-column>
        <el-table-column prop="red_nodes" label="红灯节点" width="100" align="center" />
        <el-table-column prop="overdue_nodes" label="逾期节点" width="100" align="center" />
        <el-table-column prop="risk_projects" label="风险项目" width="100" align="center" />
      </el-table>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { Download } from '@element-plus/icons-vue'
import http, { downloadFile } from '../api'

const tab = ref('project')
const rows = ref([])
const loading = ref(false)
const onlyMilestone = ref(false)
const light = ref('')

function lightTag(l) {
  return { green: 'success', yellow: 'warning', red: 'danger' }[l] || 'info'
}
// 亮灯文案与后端 board_export 保持一致
const lightText = (l) => ({ green: '绿灯', yellow: '黄灯', red: '红灯', gray: '灰灯' }[l] || '-')
const planState = (s) => ({ none: '未建计划', draft: '草稿', in_review: '审批中', baselined: '已生效', archived: '已归档' }[s] || s || '-')
const planTag = (s) => ({ none: 'info', draft: 'info', in_review: 'warning', baselined: 'success', archived: 'info' }[s] || 'info')
const versionState = (s) => ({ draft: '草稿', in_review: '审批中', approved: '已生效', rejected: '已退回' }[s] || s || '-')
const versionTag = (s) => ({ draft: 'info', in_review: 'warning', approved: 'success', rejected: 'danger' }[s] || 'info')
const stdState = (s) => ({ published: '已发布', draft: '草稿', disabled: '停用' }[s] || s || '-')
const stdTag = (s) => ({ published: 'success', draft: 'info', disabled: 'danger' }[s] || 'info')

async function load() {
  loading.value = true
  try {
    if (tab.value === 'node') {
      const res = await http.get('/boards/node', {
        params: { milestone: onlyMilestone.value ? 1 : 0, light: light.value || undefined },
      })
      rows.value = res.data || []
    } else {
      const res = await http.get(`/boards/${tab.value}`)
      rows.value = res.data || []
    }
  } finally {
    loading.value = false
  }
}

function exportBoard() {
  downloadFile(`/boards/${tab.value}/export`)
}

onMounted(load)
</script>
