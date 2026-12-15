const thumbModules = import.meta.glob('./thumbs/*.png', { eager: true })

const thumbMap: Record<string, string> = {}
for (const [path, mod] of Object.entries(thumbModules)) {
  const filename = path.split('/').pop()!.replace('.png', '')
  thumbMap[filename] = (mod as any).default
}

export function getThumbUrl(key: string | undefined | null): string {
  if (!key) return ''
  const cleanKey = key
    .replace(/^\/pets\//, '')
    .replace(/\/thumb\.png$/, '')
    .replace(/\.png$/, '')
  return thumbMap[cleanKey] || ''
}
