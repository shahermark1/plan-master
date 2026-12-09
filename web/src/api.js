import axios from 'axios'
import { ElMessage } from 'element-plus'

const http = axios.create({ baseURL: '/api', timeout: 60000 })

http.interceptors.request.use((cfg) => {
  const token = localStorage.getItem('pm_token')
  if (token) cfg.headers.Authorization = 'Bearer ' + token
  return cfg
})

http.interceptors.response.use(
  (res) => res.data,
  (err) => {
    const status = err.response?.status
    const msg = err.response?.data?.msg || err.message || '请求失败'
    if (status === 403) {
      localStorage.removeItem('pm_token')
      localStorage.removeItem('pm_user')
      if (location.hash !== '#/login') location.hash = '#/login'
    }
    ElMessage.error(msg)
    return Promise.reject(err)
  },
)

export default http

// 带 token 的下载地址（浏览器直接打开）
export function downloadUrl(path) {
  const token = localStorage.getItem('pm_token') || ''
  const sep = path.includes('?') ? '&' : '?'
  return '/api' + path + sep + 'token=' + encodeURIComponent(token)
}

export function downloadFile(path) {
  const token = localStorage.getItem('pm_token') || ''
  const sep = path.includes('?') ? '&' : '?'
  fetch('/api' + path + sep + 'token=' + encodeURIComponent(token))
    .then(async (r) => {
      if (!r.ok) {
        const j = await r.json().catch(() => ({}))
        throw new Error(j.msg || '导出失败')
      }
      const blob = await r.blob()
      const cd = r.headers.get('Content-Disposition') || ''
      let name = 'export.xlsx'
      const m = cd.match(/filename\*=UTF-8''([^;]+)/i)
      if (m) name = decodeURIComponent(m[1])
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = name
      a.click()
      URL.revokeObjectURL(url)
    })
    .catch((e) => ElMessage.error(e.message))
}
