<template>
  <el-container class="layout">
    <el-aside width="220px" class="aside">
      <div class="brand">计划管理</div>
      <el-menu :default-active="activeMenu" router background-color="#1f2d3d" text-color="#c0c8d2" active-text-color="#ffffff">
        <el-menu-item v-for="m in menus" :key="m.path" :index="m.path">
          <el-icon><component :is="m.icon" /></el-icon>
          <span>{{ m.title }}</span>
        </el-menu-item>
      </el-menu>
      <div class="aside-foot">plan-master v1.0</div>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div class="crumbs">{{ currentTitle }}</div>
        <div class="right">
          <el-dropdown @command="onCommand">
            <span class="user">
              {{ user.display_name || user.username }}
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="pwd">修改密码</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>

  <el-dialog v-model="pwdVisible" title="修改密码" width="400px">
    <el-form label-width="90px">
      <el-form-item label="原密码"><el-input v-model="pwd.old" type="password" show-password /></el-form-item>
      <el-form-item label="新密码"><el-input v-model="pwd.new1" type="password" show-password /></el-form-item>
      <el-form-item label="确认新密码"><el-input v-model="pwd.new2" type="password" show-password /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="pwdVisible = false">取消</el-button>
      <el-button type="primary" @click="changePwd">确定</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import http from '../api'

const route = useRoute()
const router = useRouter()
const me = reactive(JSON.parse(localStorage.getItem('pm_user') || '{}'))
const user = computed(() => me.user || {})
const perms = computed(() => me.perms || [])
const all = computed(() => me.all)

function can(code) {
  return all.value || perms.value.includes(code) || perms.value.includes('*')
}

const allMenus = [
  { path: '/project-plans', title: '项目计划', icon: 'Calendar', perm: 'plan.read' },
  { path: '/std', title: '标准工期', icon: 'Files', perm: 'std.read' },
  { path: '/boards', title: '计划看板', icon: 'DataBoard', perm: 'board.project' },
  { path: '/flows', title: '审批中心', icon: 'Checked', perm: 'plan.read' },
  { path: '/admin/users', title: '用户管理', icon: 'User', perm: 'admin.user' },
  { path: '/admin/roles', title: '角色权限', icon: 'Key', perm: 'admin.role' },
  { path: '/admin/base', title: '组织/项目/日历', icon: 'OfficeBuilding', perm: 'admin.org' },
  { path: '/admin/audit', title: '审计日志', icon: 'Document', perm: 'admin.audit' },
]
const menus = computed(() => allMenus.filter((m) => can(m.perm)))

const activeMenu = computed(() => {
  if (route.path.startsWith('/plans/')) return '/project-plans'
  if (route.path.startsWith('/std/')) return '/std'
  return route.path
})
const currentTitle = computed(() => route.meta?.title || '')

const pwdVisible = ref(false)
const pwd = reactive({ old: '', new1: '', new2: '' })

async function onCommand(cmd) {
  if (cmd === 'pwd') {
    pwd.old = ''; pwd.new1 = ''; pwd.new2 = ''
    pwdVisible.value = true
  } else if (cmd === 'logout') {
    try {
      await http.post('/auth/logout')
    } catch (e) { /* ignore */ }
    localStorage.removeItem('pm_token')
    localStorage.removeItem('pm_user')
    router.push('/login')
  }
}

async function changePwd() {
  if (!pwd.new1 || pwd.new1 !== pwd.new2) return ElMessage.warning('两次输入的新密码不一致')
  if (pwd.new1.length < 6) return ElMessage.warning('新密码至少 6 位')
  await http.put('/auth/password', { old_password: pwd.old, new_password: pwd.new1 })
  ElMessage.success('密码已修改，请重新登录')
  pwdVisible.value = false
  localStorage.removeItem('pm_token')
  localStorage.removeItem('pm_user')
  router.push('/login')
}

onMounted(async () => {
  try {
    const res = await http.get('/auth/me')
    const d = res.data
    me.user = d.user
    me.perms = d.perms
    me.all = d.all
    localStorage.setItem('pm_user', JSON.stringify({ user: d.user, perms: d.perms, all: d.all }))
  } catch (e) { /* ignore */ }
})
</script>

<style scoped>
.layout { height: 100%; }
.aside { background: #1f2d3d; display: flex; flex-direction: column; }
.brand { color: #fff; font-size: 17px; font-weight: 600; letter-spacing: 3px; padding: 20px 20px 16px; }
.aside .el-menu { border-right: none; flex: 1; }
.aside :deep(.el-menu-item.is-active) { background: #2b4a6f; }
.aside-foot { color: #5a6b7f; font-size: 12px; padding: 12px 20px; }
.header {
  background: #fff; border-bottom: 1px solid #ebeef5;
  display: flex; align-items: center; justify-content: space-between; height: 52px;
}
.crumbs { font-size: 15px; font-weight: 500; }
.user { cursor: pointer; display: inline-flex; align-items: center; gap: 4px; color: #303133; }
.main { padding: 0; overflow: auto; }
:deep(.el-dialog__body) { padding-bottom: 6px; }
</style>
