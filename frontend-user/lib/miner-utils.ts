// 矿机数据解析工具 — 从 detail 页提取，可在列表/卡片等位置复用

export interface FAQItem {
  question: string
  answer: string
}

export function parseJsonArray(jsonStr: string): string[] {
  if (!jsonStr) return []
  try {
    const arr = JSON.parse(jsonStr)
    if (Array.isArray(arr)) return arr
  } catch { /* invalid JSON, use fallback */ }
  return []
}

export function parseFAQ(jsonStr: string): FAQItem[] {
  if (!jsonStr) return []
  try {
    const arr = JSON.parse(jsonStr)
    if (!Array.isArray(arr)) return []
    return arr.map((item: any) => {
      if (typeof item === 'string') return { question: item, answer: '' }
      if (item && typeof item === 'object') {
        return { question: item.question || item.q || '', answer: item.answer || item.a || '' }
      }
      return { question: String(item), answer: '' }
    })
  } catch { /* invalid JSON */ }
  return []
}

export function parseImages(imagesJson: string): string[] {
  const arr = parseJsonArray(imagesJson)
  return arr.length > 0 ? arr : ['/images/miners/miner-d1.png']
}

/** 矿机图片 JSON 取第一张 */
export function getFirstImage(imagesJson: string | undefined): string {
  if (!imagesJson) return '/images/miners/miner-d1.png'
  try {
    const arr = JSON.parse(imagesJson)
    if (Array.isArray(arr) && arr.length > 0) return arr[0]
  } catch { /* parse error */ }
  return '/images/miners/miner-d1.png'
}
