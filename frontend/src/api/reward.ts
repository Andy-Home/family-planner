import api from './index'

export const uploadRewardImage = (file: File) => {
  const formData = new FormData()
  formData.append('file', file)
  return api.post<{ URL: string }>('/reward-images/upload', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}