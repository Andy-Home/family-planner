import { ref } from 'vue'
import { uploadRewardImage } from '@/api/reward'
import { toast } from '@/composables/useToast'

export function useRewardImageUpload() {
  const inputRef = ref<HTMLInputElement>()
  const uploading = ref(false)

  function trigger() {
    inputRef.value?.click()
  }

  async function upload(file: File): Promise<string | null> {
    uploading.value = true
    try {
      const res = await uploadRewardImage(file)
      toast.success('图片已上传')
      return res.URL
    } catch (e: any) {
      toast.error('上传失败：' + (e.message || '未知错误'))
      return null
    } finally {
      uploading.value = false
    }
  }

  /** 给 input 的 @change 直接用，返回上传后的 URL 或 null */
  async function handleChange(e: Event): Promise<string | null> {
    const target = e.target as HTMLInputElement
    const file = target.files?.[0]
    if (!file) return null
    const url = await upload(file)
    target.value = '' // 允许连续选同一文件
    return url
  }

  return { inputRef, uploading, trigger, upload, handleChange }
}
