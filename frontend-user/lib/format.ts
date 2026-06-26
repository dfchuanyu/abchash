/**
 * 格式化价格为 USD 字符串
 * - >= 1000: 取整 (e.g. $6,538)
 * - >= 1: 2 位小数 (e.g. $968.00)
 * - < 1: 4 位小数 (e.g. $0.0721)
 */
export function formatPrice(price: number | undefined | null): string {
  if (price == null || !Number.isFinite(price)) return '-'
  if (price >= 1000) return `$${price.toLocaleString('en-US', { maximumFractionDigits: 0 })}`
  if (price >= 1) return `$${price.toFixed(2)}`
  return `$${price.toFixed(4)}`
}

/**
 * 格式化纯 dollar 金额（固定 2 位小数，不带 $）
 */
export function formatDollar(amount: number): string {
  return amount.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

/**
 * 安全解析浮点数
 */
export function parseAmount(val: string | undefined | null): number {
  if (!val) return 0
  // Strip leading $ and trailing units like /kWh, /unit/day etc.
  const cleaned = val.replace(/^\$/, '').split('/')[0]
  return parseFloat(cleaned) || 0
}
