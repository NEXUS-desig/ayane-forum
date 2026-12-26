import axios, { AxiosError } from 'axios'
import toast from 'react-hot-toast'
import { tokenUtil } from '../utils/token'

const request = axios.create({
  baseURL: '/forum/api',
  timeout: 15000,
})

// 请求拦截：注入 token
request.interceptors.request.use((cfg) => {
  const token = tokenUtil.get()
  if (token) {
    cfg.headers.Authorization = `Bearer ${token}`
  }
  return cfg
})

// 响应拦截：解包 data + 统一错误
request.interceptors.response.use(
  (res) => res.data,
  (err: AxiosError<{ msg?: string; message?: string; code?: number }>) => {
    const status = err.response?.status
    const msg = err.response?.data?.msg || err.response?.data?.message || '请求失败，请稍后重试'

    if (status === 401) {
      // 登录/注册失败也返回 401：只有已持有 token 的会话过期才走强制登出
      const url = err.config?.url || ''
      const isAuthAttempt = url.includes('/login') || url.includes('/register')
      if (tokenUtil.get() && !isAuthAttempt) {
        tokenUtil.clear()
        toast.error('登录已过期，请重新登录')
        if (!window.location.pathname.endsWith('/login')) {
          window.location.href = '/forum/login'
        }
      } else {
        toast.error(msg)
      }
    } else {
      toast.error(msg)
    }
    return Promise.reject(err)
  },
)

export default request
