import request from './request'
import type { ApiResponse } from '../types'
import { tokenUtil } from '../utils/token'

export interface BackupFile {
  name: string
  size: number
  mod_time: string
}

export const adminApi = {
  listBackups: () =>
    request.get<unknown, ApiResponse<{ list: BackupFile[] }>>('/backups'),
  createBackup: () =>
    request.post<unknown, ApiResponse<BackupFile>>('/backups'),
}

// 备份下载需要 Authorization 头，不能用裸 <a href>，先 fetch 成 blob。
export async function downloadBackup(name: string): Promise<void> {
  const token = tokenUtil.get()
  const resp = await fetch(`/forum/api/backups/${encodeURIComponent(name)}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })
  if (!resp.ok) {
    let msg = '下载失败'
    try {
      const data = await resp.json()
      msg = data?.msg || msg
    } catch {
      /* ignore */
    }
    throw new Error(msg)
  }
  const blob = await resp.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = name
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
