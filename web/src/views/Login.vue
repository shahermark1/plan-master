<template>
  <div class="login-wrap">
    <div class="login-card">
      <h1>计划管理</h1>
      <p class="muted">标准工期 · 项目计划 · 审批 · 看板</p>
      <el-form :model="form" @submit.prevent="submit">
        <el-form-item>
          <el-input v-model="form.username" placeholder="用户名" size="large" :prefix-icon="User" />
        </el-form-item>
        <el-form-item>
          <el-input v-model="form.password" type="password" placeholder="密码" size="large" show-password :prefix-icon="Lock" @keyup.enter="submit" />
        </el-form-item>
        <el-button type="primary" size="large" style="width: 100%" :loading="loading" @click="submit">登 录</el-button>
      </el-form>
      <p class="muted tip">默认账号 admin / Admin@123</p>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { User, Lock } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import http from '../api'

const router = useRouter()
const loading = ref(false)
const form = reactive({ username: '', password: '' })

async function submit() {
  if (!form.username || !form.password) return ElMessage.warning('请输入用户名和密码')
  loading.value = true
  try {
    const res = await http.post('/auth/login', form)
    const d = res.data
    localStorage.setItem('pm_token', d.token)
    localStorage.setItem('pm_user', JSON.stringify({ user: d.user, perms: d.perms, all: d.all }))
    ElMessage.success('登录成功')
    router.push('/')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-wrap {
  height: 100%; display: flex; align-items: center; justify-content: center;
  background: linear-gradient(135deg, #1f2d3d 0%, #2b4a6f 100%);
}
.login-card {
  width: 380px; background: #fff; border-radius: 10px; padding: 40px 36px 28px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, .25);
}
.login-card h1 { margin: 0 0 6px; font-size: 24px; letter-spacing: 2px; }
.login-card > p { margin: 0 0 24px; font-size: 13px; }
.tip { font-size: 12px; text-align: center; margin: 18px 0 0 !important; }
</style>
