import api from './client'

export const uploadRewardImage = (file: File) => {
  const formData = new FormData()
  formData.append('file', file)
  // 不要手动设 Content-Type，浏览器会自动添加 multipart boundary
  return api.post<{ URL: string }>('/reward-images/upload', formData)
}
