import { describe, it, expect } from 'vitest'
import type { TodoAttachment } from '@/api/todo'

// 把你在 AttachmentPanel 里写的 computed 拆分出来测
function isImage(mime: string) {
  return mime?.startsWith('image/') || false
}

describe('Attachment 分类与重组', () => {
  it('能够正确拆分图片和非图片', () => {
    const attachments: TodoAttachment[] = [
      { ID: 1, MimeType: 'image/png', FileName: 'a.png' },
      { ID: 2, MimeType: 'application/pdf', FileName: 'b.pdf' },
      { ID: 3, MimeType: 'image/jpeg', FileName: 'c.jpg' },
    ] as TodoAttachment[]

    const images = attachments.filter((a) => isImage(a.MimeType))
    const nonImages = attachments.filter((a) => !isImage(a.MimeType))

    expect(images.length).toBe(2)
    expect(nonImages.length).toBe(1)
  })

  it('拖拽图片重排后，合并回主数组时应保持顺序', () => {
    let attachments: TodoAttachment[] = [
      { ID: 1, MimeType: 'image/png', FileName: 'a.png' },
      { ID: 2, MimeType: 'application/pdf', FileName: 'b.pdf' },
      { ID: 3, MimeType: 'image/jpeg', FileName: 'c.jpg' },
    ] as TodoAttachment[]

    // 模拟图片区拖拽：把 ID=3 移到了 ID=1 前面
    const newImages = [
      { ID: 3, MimeType: 'image/jpeg', FileName: 'c.jpg' },
      { ID: 1, MimeType: 'image/png', FileName: 'a.png' },
    ] as TodoAttachment[]

    const nonImages = attachments.filter((a) => !isImage(a.MimeType))

    // 重组
    attachments = [...newImages, ...nonImages]

    // 最终顺序应为：图片 3, 图片 1, PDF 2
    expect(attachments[0].ID).toBe(3)
    expect(attachments[1].ID).toBe(1)
    expect(attachments[2].ID).toBe(2)
  })
})
