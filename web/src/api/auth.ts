import request from './request'
import type { ApiResponse, LoginResult, User } from '../types'

// 图形验证码响应
export interface CaptchaData {
  captcha_id: string
  image: string // base64 PNG
}

export const authApi = {
  // 获取图形验证码
  getCaptcha: () =>
    request.get<unknown, ApiResponse<CaptchaData>>('/captcha'),

  register: (data: {
    username: string
    password: string
    nickname?: string
    captcha_id: string
    captcha_code: string
  }) => request.post<unknown, ApiResponse<User>>('/register', data),

  registerByEmail: (data: {
    username: string
    email: string
    password: string
    code: string
    nickname?: string
  }) => request.post<unknown, ApiResponse<User>>('/register/email', data),

  // 发送邮箱验证码（需先通过图形验证码人机验证，防邮件轰炸）
  sendCode: (data: { email: string; captcha_id: string; captcha_code: string }) =>
    request.post<unknown, ApiResponse<null>>('/auth/send-code', data),

  login: (data: {
    username: string
    password: string
    captcha_id: string
    captcha_code: string
  }) => request.post<unknown, ApiResponse<LoginResult>>('/login', data),

  logout: () => request.post<unknown, ApiResponse<null>>('/auth/logout'),
}
