import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
  { path: '/login', component: () => import('./views/Login.vue') },
  {
    path: '/',
    component: () => import('./views/Layout.vue'),
    children: [
      { path: '', redirect: '/project-plans' },
      { path: 'project-plans', component: () => import('./views/PlanList.vue'), meta: { title: '项目计划', perm: 'plan.read' } },
      { path: 'plans/:id', component: () => import('./views/PlanDetail.vue'), meta: { title: '计划详情', perm: 'plan.read' } },
      { path: 'plans/:id/flows', component: () => import('./views/Flows.vue'), meta: { title: '计划审批', perm: 'plan.read' } },
      { path: 'plans/:id/compare', component: () => import('./views/PlanCompare.vue'), meta: { title: '版本对比', perm: 'plan.read' } },
      { path: 'std', component: () => import('./views/StdList.vue'), meta: { title: '标准工期', perm: 'std.read' } },
      { path: 'std/:id', component: () => import('./views/StdEdit.vue'), meta: { title: '标准工期详情', perm: 'std.read' } },
      { path: 'boards', component: () => import('./views/Boards.vue'), meta: { title: '计划看板', perm: 'board.project' } },
      { path: 'flows', component: () => import('./views/Flows.vue'), meta: { title: '审批中心', perm: 'plan.read' } },
      { path: 'admin/users', component: () => import('./views/AdminUsers.vue'), meta: { title: '用户管理', perm: 'admin.user' } },
      { path: 'admin/roles', component: () => import('./views/AdminRoles.vue'), meta: { title: '角色权限', perm: 'admin.role' } },
      { path: 'admin/base', component: () => import('./views/AdminBase.vue'), meta: { title: '组织/项目/日历', perm: 'admin.org' } },
      { path: 'admin/audit', component: () => import('./views/AdminAudit.vue'), meta: { title: '审计日志', perm: 'admin.audit' } },
    ],
  },
]

const router = createRouter({ history: createWebHashHistory(), routes })

router.beforeEach((to) => {
  const token = localStorage.getItem('pm_token')
  if (!token && to.path !== '/login') return '/login'
  if (token && to.path === '/login') return '/'
  if (to.meta?.perm) {
    const u = JSON.parse(localStorage.getItem('pm_user') || '{}')
    const perms = u.perms || []
    if (!perms.includes('*') && !perms.includes(to.meta.perm)) {
      return '/project-plans'
    }
  }
  return true
})

export default router

