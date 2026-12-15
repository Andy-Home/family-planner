// 自动加载所有装饰 PNG
const decorationModules = import.meta.glob('./decorations/*.png', { eager: true })

// 构建 map：{ 'hat_yellow': '/assets/hat_yellow.abc123.png' }
const decorationMap: Record<string, string> = {}
for (const [path, mod] of Object.entries(decorationModules)) {
  // path = './decorations/hat_yellow.png'
  const filename = path.split('/').pop()!.replace('.png', '')
  decorationMap[filename] = (mod as any).default
}

export function getDecorationUrl(key: string | undefined | null): string {
  if (!key) return ''
  const cleanKey = key.replace(/^\/pets\/decorations\//, '').replace(/\.png$/, '')
  return decorationMap[cleanKey] || ''
}

export function getAllDecorationKeys(): string[] {
  return Object.keys(decorationMap)
}
