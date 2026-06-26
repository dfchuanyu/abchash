'use client'

import { useState, useEffect, useMemo, useCallback } from 'react'
import Image from 'next/image'
import { useParams } from 'next/navigation'
import { useRouter } from '@/i18n/navigation'
import { useLocale,useTranslations } from 'next-intl'
import { CaretDownFilled } from '@ant-design/icons'
import { minerApi, profitabilityApi } from '@/lib/api'
import { useFieldTranslate } from '@/lib/use-field-translate'
import { parseAmount } from '@/lib/format'
import { parseJsonArray, parseFAQ, parseImages } from '@/lib/miner-utils'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'

// ===== 类型定义 =====

interface MinerBase {
  id: number
  slug: string
  name: string
  hashrate: string
  power: string
  efficiency: string
  algorithm: string
  currency: string
  cooling_method: string
  function_desc: string
  images: string
  model: string
  algorithm_detail: string
  hashrate_detail: string
  power_detail: string
  efficiency_detail: string
  power_supply: string
  voltage: string
  frequency: string
  amperage: string
  ethernet: string
  dimensions: string
  package_dimensions: string
  net_weight: string
  gross_weight: string
  noise_level: string
  notes: string
  purchase_guide: string
  shipping_details: string
  warranty: string
}

interface HostedMinerDetail {
  id: number
  miner_id: number
  slug: string
  badge: string
  status: string
  price: number
  price_unit: string
  unit_price: string
  deposit: string
  other_fee: string
  hosting_fee: string
  hosting_daily: string
  hosting_fee_unit: string
  batch_total: number
  available_qty: number
  sold_percentage: string
  total_sold: string
  pool: string
  effective_date: string
  list_date: string
  estimated_delivery: string
  location: string
  sale_status: string
  payment_method: string
  // 税费信息
  tax_rate: number
  tax_desc: string
  // 押金说明
  deposit_hint: string
  // 库存扩展信息
  warranty_period: string
  has_after_sale: string
  payback_period: string
  opex_ratio: string
  // 文本说明
  fee_description: string
  faq: string
  disclaimer: string
  miner: MinerBase
}

// ===== 收益走势折线图组件 =====

function EarningsChart({ data, currency }: { data: { date: string; earning_btc: number; earning_usd: number }[]; currency: string }) {
  const chartWidth = 1000
  const chartHeight = 140
  const padLeft = 90
  const padRight = 20
  const padTop = 10
  const padBottom = 30
  const innerW = chartWidth - padLeft - padRight
  const innerH = chartHeight - padTop - padBottom

  const values = data.map((d) => d.earning_btc)
  const minVal = Math.min(...values)
  const maxVal = Math.max(...values)
  const range = maxVal - minVal || 0.000001

  // Y 轴 5 格
  const yTicks = Array.from({ length: 5 }, (_, i) => minVal + (range * i) / 4)

  // 坐标点
  const points = data.map((d, i) => {
    const x = padLeft + (i / Math.max(data.length - 1, 1)) * innerW
    const y = padTop + innerH - ((d.earning_btc - minVal) / range) * innerH
    return { x, y, ...d }
  })

  const linePath = points.map((p, i) => `${i === 0 ? 'M' : 'L'}${p.x},${p.y}`).join(' ')
  const areaPath = `${linePath} L${points[points.length - 1].x},${padTop + innerH} L${points[0].x},${padTop + innerH} Z`

  return (
    <svg viewBox={`0 0 ${chartWidth} ${chartHeight}`} className={styles.earningsChartSvg} preserveAspectRatio="xMidYMid meet">
      <defs>
        <linearGradient id="lineGradient" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0%" stopColor="#4FC3F7" />
          <stop offset="100%" stopColor="#619EFF" />
        </linearGradient>
        <linearGradient id="areaGradient" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="rgba(97,158,255,0.35)" />
          <stop offset="100%" stopColor="rgba(97,158,255,0.02)" />
        </linearGradient>
      </defs>

      {/* 水平网格线 */}
      {yTicks.map((tick, i) => {
        const y = padTop + innerH - ((tick - minVal) / range) * innerH
        return (
          <g key={i}>
            <line x1={padLeft} y1={y} x2={chartWidth - padRight} y2={y} stroke="rgba(255,255,255,0.08)" strokeWidth="1" />
            <text x={padLeft - 8} y={y + 4} textAnchor="end" fill="#999" fontSize="11" fontFamily="monospace">
              {tick.toFixed(6)}{currency}
            </text>
          </g>
        )
      })}

      {/* 面积填充 */}
      <path d={areaPath} fill="url(#areaGradient)" />

      {/* 折线 */}
      <path d={linePath} fill="none" stroke="url(#lineGradient)" strokeWidth="2" strokeLinejoin="round" />

      {/* 数据点 */}
      {points.map((p, i) => (
        <circle key={i} cx={p.x} cy={p.y} r="3" fill="#619EFF" stroke="#0a1832" strokeWidth="1" />
      ))}

      {/* X 轴日期 */}
      {points.map((p, i) => (
        i % Math.max(1, Math.floor(data.length / 7)) === 0 || i === data.length - 1 ? (
          <text key={`x${i}`} x={p.x} y={chartHeight - 4} textAnchor="middle" fill="#999" fontSize="11" fontFamily="monospace">
            {p.date}
          </text>
        ) : null
      ))}
    </svg>
  )
}

export default function HostedMinerDetailPage() {
  const params = useParams()
  const router = useRouter()
  const locale = useLocale()
  const slug = params.id as string
  const tr = useTranslations('hosted')
  const tc = useTranslations('common')
  const tf = useFieldTranslate()

  const [detail, setDetail] = useState<HostedMinerDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [currentImageIndex, setCurrentImageIndex] = useState(0)
  const [machineQty, setMachineQty] = useState(1)
  const [electricityDays, setElectricityDays] = useState(10)
  const [addingToCart, setAddingToCart] = useState(false)
  const [earningsData, setEarningsData] = useState<{ date: string; earning_btc: number; earning_usd: number }[]>([])
  const [earningsLoading, setEarningsLoading] = useState(false)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  const fetchDetail = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await minerApi.getHosted(slug)
      setDetail(res.data.hosted_miner)
    } catch (err: any) {
      console.error('Failed to fetch hosted miner:', err)
      setError(err.response?.data?.error || tr('operationFailed'))
    } finally {
      setLoading(false)
    }
  }, [slug])

  useEffect(() => {
    fetchDetail()
  }, [fetchDetail])

  // 加载收益走势数据
  useEffect(() => {
    if (!detail) return
    setEarningsLoading(true)
    profitabilityApi
      .getEarnings({ hosted_miner_id: detail.id, days: 14 })
      .then((res) => {
        setEarningsData(res.data?.data?.earnings || [])
      })
      .catch((err) => {
        console.error('Failed to fetch earnings:', err)
      })
      .finally(() => {
        setEarningsLoading(false)
      })
  }, [detail])

  // 解析数据
  const images = useMemo(() => detail?.miner ? parseImages(detail.miner.images) : ['/images/miners/miner-d1.png'], [detail])
  const feeDescription = useMemo(() => detail ? parseJsonArray(detail.fee_description) : [], [detail])
  const faq = useMemo(() => detail ? parseFAQ(detail.faq) : [], [detail])
  const [expandedFaq, setExpandedFaq] = useState<Set<number>>(new Set())
  const [expandedStaticFaqId, setExpandedStaticFaqId] = useState<number | null>(null)
  const disclaimer = useMemo(() => detail ? parseJsonArray(detail.disclaimer) : [], [detail])

  // 计算价格
  const machineUnitPrice = useMemo(() => detail ? detail.price : 0, [detail])
  const taxRate = useMemo(() => detail?.tax_rate || 0, [detail])
  const hostingDaily = useMemo(() => detail ? parseAmount(detail.hosting_daily) : 0, [detail])
  const electricityDayOptions = [10, 20, 30, 60, 90]

  const totalMachinePrice = useMemo(() => machineUnitPrice * machineQty, [machineUnitPrice, machineQty])
  const electricitySubtotal = useMemo(() => hostingDaily * electricityDays * machineQty, [hostingDaily, electricityDays, machineQty])
  const subtotal = useMemo(() => totalMachinePrice + electricitySubtotal, [totalMachinePrice, electricitySubtotal])
  const grandTotal = useMemo(() => subtotal, [subtotal])

  // FAQ 展开/收起
  const toggleFaq = (index: number) => {
    setExpandedFaq((prev) => {
      const next = new Set(prev)
      if (next.has(index)) {
        next.delete(index)
      } else {
        next.add(index)
      }
      return next
    })
  }

  // 图片切换
  const handlePrevImage = () => {
    setCurrentImageIndex((prev) => (prev === 0 ? images.length - 1 : prev - 1))
  }
  const handleNextImage = () => {
    setCurrentImageIndex((prev) => (prev === images.length - 1 ? 0 : prev + 1))
  }

  // 立即购买 — 携带电费天数跳转结算页
  const handleBuyNow = () => {
    const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null
    if (!token) {
      router.push(`/${locale}/login`)
      return
    }
    if (!detail) return
    const params = new URLSearchParams({
      miner_id: String(detail.id),
      quantity: String(machineQty),
      electricity_days: String(electricityDays),
    })
    router.push(`/${locale}/checkout?${params.toString()}`)
  }

  // 加载状态
  if (loading) {
    return (
      <div className={styles.page}>
        <div className={styles.loadingContainer}>
          <div className={styles.loadingSpinner} />
          <p>{tr('loading')}</p>
        </div>
      </div>
    )
  }

  // 错误状态
  if (error || !detail) {
    return (
      <div className={styles.page}>
        <div className={styles.loadingContainer}>
          <p>{error || tr('notFound')}</p>
          <button className={styles.retryButton} onClick={fetchDetail}>{tr('retry')}</button>
        </div>
      </div>
    )
  }

  const miner = detail.miner
  const isSoldOut = detail.status === 'sold_out'

  return (
    <div className={styles.page}>
      {/* Product Hero */}
      <div className={styles.productHero}>
        {/* Image Gallery */}
        <div className={styles.imageGallery}>
          <div className={styles.mainImage}>
            <button className={`${styles.navButton} ${styles.prev}`} onClick={handlePrevImage}>‹</button>
            <Image
              src={images[currentImageIndex]}
              alt={miner?.name || ''}
              width={350}
              height={350}
              className={styles.mainImageInner}
            />
            <button className={`${styles.navButton} ${styles.next}`} onClick={handleNextImage}>›</button>
          </div>
          <div className={styles.thumbnails}>
            {images.map((img, index) => (
              <button
                key={index}
                className={`${styles.thumbnail} ${index === currentImageIndex ? styles.active : ''}`}
                onClick={() => setCurrentImageIndex(index)}
              >
                <Image src={img} alt={`${miner?.name || ''} ${index + 1}`} width={56} height={56} className={styles.thumbnailImage} />
              </button>
            ))}
          </div>
        </div>

        {/* Product Info */}
        <div className={styles.productInfo}>
          <div className={styles.productHeader}>
            <h1 className={styles.productName}>{miner?.name || detail.slug}</h1>
            {detail.badge && <span className={styles.productBadge}>{tf(detail.badge)}</span>}
          </div>

          {/* Price Card - Combined */}
          <div className={styles.priceCard}>
            {/* 机器信息 */}
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('machineUnitPrice')}</span>
              <span className={styles.priceValue}>{detail.unit_price || `$${detail.price}`}</span>
              <span className={styles.priceHint}>${detail.price.toLocaleString('en-US', { minimumFractionDigits: 2 })}</span>
            </div>
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('otherFeePrice')}</span>
              <span className={styles.priceValue}>{tf(detail.other_fee, '-')}</span>
            </div>
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('selectQuantity')}</span>
              <div className={styles.quantitySelector}>
                <button className={styles.quantityButton} onClick={() => setMachineQty(prev => Math.max(1, prev - 1))} disabled={machineQty <= 1}>
                  <svg width="14" height="2" viewBox="0 0 14 2" fill="none">
                    <rect width="14" height="2" rx="1" fill="#666" />
                  </svg>
                </button>
                <input
                  type="text"
                  className={styles.quantityInput}
                  value={machineQty}
                  onChange={(e) => {
                    const val = parseInt(e.target.value, 10)
                    if (!isNaN(val) && val >= 1) setMachineQty(Math.min(detail.available_qty || 999, val))
                  }}
                />
                <button className={styles.quantityButton} onClick={() => setMachineQty(prev => Math.min(detail.available_qty || 999, prev + 1))} disabled={machineQty >= (detail.available_qty || 999)}>
                  <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                    <rect x="0" y="6" width="14" height="2" rx="1" fill="#666" />
                    <rect x="6" y="0" width="2" height="14" rx="1" fill="#666" />
                  </svg>
                </button>
              </div>
              <span className={styles.priceHint}>{tr('batchRemainingInfo', { total: detail.batch_total, available: detail.available_qty })}</span>
            </div>
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('price')}</span>
              <span className={styles.priceHighlight}>${totalMachinePrice.toLocaleString('en-US', { minimumFractionDigits: 2 })}</span>
            </div>

            {/* 初始电费天数 */}
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('initialElecDays')}</span>
              <div className={styles.daySelector}>
                {electricityDayOptions.map((days) => (
                  <button
                    key={days}
                    className={`${styles.dayOption} ${electricityDays === days ? styles.dayOptionActive : ''}`}
                    onClick={() => setElectricityDays(days)}
                  >
                    {days}{tc('days')}
                  </button>
                ))}
              </div>
            </div>
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('elecPrepaidSubtotal')}</span>
              <span className={styles.priceValue}>
                ${electricitySubtotal.toLocaleString('en-US', { minimumFractionDigits: 2 })}
              </span>
              <span className={styles.priceHint}>
                ${hostingDaily.toFixed(4)}{tc('perDay')}{tc('perUnit')} × {machineQty}{tc('units')} × {electricityDays}{tc('days')}
              </span>
            </div>

            {/* 分割线 */}
            <div className={styles.priceDivider} />

            {/* 托管电费信息 */}
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('hostingFeeUnitPrice')}</span>
              <span className={styles.priceValue}>
                ${parseAmount(detail.hosting_fee).toFixed(4)}/kWh
              </span>
              <span className={styles.priceHint}>
                ${parseAmount(detail.hosting_daily).toFixed(4)}{tc('perDay')}{tc('perUnit')}
              </span>
            </div>

          </div>

          {/* Cost Breakdown */}
          <div className={styles.priceDivider} />
          <div className={styles.priceRow}>
            <span className={styles.priceLabel}>{tr('machineFee')}</span>
            <span className={styles.priceValue}>${totalMachinePrice.toLocaleString('en-US', { minimumFractionDigits: 2 })}</span>
          </div>
          <div className={styles.priceRow}>
            <span className={styles.priceLabel}>{tr('elecPrepaid')}</span>
            <span className={styles.priceValue}>${electricitySubtotal.toLocaleString('en-US', { minimumFractionDigits: 2 })}</span>
          </div>

                    <div className={styles.totalRow}>
            <span className={styles.totalLabel}>{tr('totalPrice')}</span>
            <span className={styles.totalPrice}>${grandTotal.toLocaleString('en-US', { minimumFractionDigits: 2 })}</span>
          </div>

          {/* Action Buttons */}
          <div className={styles.actionButtons}>
            <button className={styles.buyNowButton} onClick={handleBuyNow} disabled={isSoldOut || addingToCart}>
              {isSoldOut ? tr('soldOut') : tr('buyNow')}
            </button>
          </div>
        </div>
      </div>

      {/* Content Sections */}
      <div className={styles.contentContainer}>
        {/* 矿机参数 */}
        <div className={styles.paramsSection}>
          <h2 className={styles.sectionTitle}>{tr('minerParameters')}</h2>
          <div className={styles.paramsGrid}>
            <div className={styles.paramCard}>
              <div className={styles.iconHashrate}></div>
              <div className={styles.paramIcon} style={{ position: 'relative', zIndex: 1 }}>
                <Image src={'/images/miners/hashrate-icon.png'} width={72} height={47} alt="Icon" />
              </div>
              <p className={styles.paramValue}>16G</p>
              <p className={styles.paramLabel}>{tr('hashrate')}</p>
            </div>
            <div className={styles.paramCard}>
              <div className={styles.iconPower}></div>
              <div className={styles.paramIcon} style={{ position: 'relative', zIndex: 1 }}>
                <Image src={'/images/miners/power-icon.png'} width={47} height={47} alt="Icon" />
              </div>
              <p className={styles.paramValue}>{miner?.power || '-'}</p>
              <p className={styles.paramLabel}>{tr('consumption')}</p>
            </div>
            <div className={styles.paramCard}>
              <div className={styles.iconPe}></div>
              <div className={styles.paramIcon} style={{ position: 'relative', zIndex: 1 }}>
                <Image src={'/images/miners/pe-icon.png'} width={36} height={49} alt="Icon" />
              </div>
              <p className={styles.paramValue}>{miner?.efficiency || '-'}</p>
              <p className={styles.paramLabel}>{tr('efficiency')}</p>
            </div>
            <div className={styles.paramCard}>
              <div className={styles.iconAlgo}></div>
              <div className={styles.paramIcon} style={{ position: 'relative', zIndex: 1 }}>
                <Image src={'/images/miners/algo-icon.png'} width={49} height={49} alt="Icon" />
              </div>
              <p className={styles.paramValue}>{miner?.algorithm || '-'}</p>
              <p className={styles.paramLabel}>{tr('algorithm')}</p>
            </div>
          </div>
        </div>

        {/* 产品详情 */}
        <div className={styles.detailsSection}>
          <h2 className={styles.sectionTitle}>{tr('productDescription')}</h2>
          <div className={styles.detailsCard}>
            <div className={styles.detailsGrid}>
              <div className={styles.detailItem}>
                <p className={styles.detailLabel}>{tr('currency')}</p>
                <p className={styles.detailValue}>{miner?.currency || '-'}</p>
              </div>
              <div className={styles.detailItem}>
                <p className={styles.detailLabel}>{tr('hostingPool')}</p>
                <p className={styles.detailValue}>{detail.pool || '-'}</p>
              </div>
              <div className={styles.detailItem}>
                <p className={styles.detailLabel}>{tr('effectiveTime')}</p>
                <p className={styles.detailValue}>{new Date().toISOString().split('T')[0]}</p>
              </div>
              <div className={styles.detailItem}>
                <p className={styles.detailLabel}>{tr('machineUnitPrice')}</p>
                <p className={styles.detailValue}>{detail.unit_price || '-'}</p>
              </div>
              <div className={styles.detailsDivider} />
              <div className={styles.detailItem}>
                <p className={styles.detailLabel}>{tr('otherFeePrice')}</p>
                <p className={styles.detailValue}>{tf(detail.other_fee, '-')}</p>
              </div>
              <div className={styles.detailItem}>
                <p className={styles.detailLabel}>{tr('hostingFeeUnitPrice')}</p>
                <p className={styles.detailValue}>${parseAmount(detail.hosting_fee).toFixed(4)}/kWh</p>
              </div>
              <div className={styles.detailItem}>
                <p className={styles.detailLabel}>{tr('batchMachineQuantity')}</p>
                <p className={styles.detailValue}>{tr('unit')}</p>
              </div>
            </div>
          </div>
        </div>

        {/* 费用说明 */}
        <div className={styles.feesSection}>
          <h2 className={styles.sectionTitle}>{tr('feeDescription')}</h2>
          <div className={styles.feeCard}>
            <p className={styles.feeText}>{tr('machinePriceDesc', { price: detail.price || '0' })}</p>
            <p className={styles.feeText}>{tr('otherFeeDesc', { price: detail.other_fee || '0' })}</p>
            <p className={styles.feeText}>{tr('hostingFeeDesc', { price: '$' + parseAmount(detail.hosting_fee).toFixed(4) })}</p>
            <p className={styles.feeText}>{tr('repairFeeDesc')}</p>
            <p className={styles.feeText}>{tr('exitFeeDesc')}</p>
          </div>
        </div>

        {/* 常见问题 */}
        <div className={styles.feesSection}>
          <h2 className={styles.sectionTitle}>{tr('faq')}</h2>
          <div className={styles.qaList}>
            {[1, 2, 3].map((id) => (
              <div key={id} className={styles.qaItem}>
                <div 
                  className={styles.qaQuestion} 
                  onClick={() => setExpandedStaticFaqId(expandedStaticFaqId === id ? null : id)}
                >
                  <p className={styles.qaQuestionText}>{tr(`faq${id}`)}</p>
                  <CaretDownFilled 
                    className={`${styles.qaArrow} ${expandedStaticFaqId === id ? styles.qaArrowOpen : ''}`} 
                  />
                </div>
                <div className={`${styles.qaAnswer} ${expandedStaticFaqId === id ? styles.qaAnswerOpen : ''}`}>
                  <div className={styles.qaAnswerText}>
                    {tr(`answer${id}`).split('\n').map((line, index) => (
                      <p key={index}>{line}</p>
                    ))}
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* 免责 */}
        <div className={styles.feesSection}>
          <h2 className={styles.sectionTitle}>{tr('disclaimer')}</h2>
          <div className={styles.feeCard}>
            <p className={styles.feeText}>{tr('disclaimer1')}</p>
            <p className={styles.feeText}>{tr('disclaimer2')}</p>
            <p className={styles.feeText}>{tr('disclaimer3')}</p>
          </div>
        </div>

        {/* TODO 收益走势 + 可售库存明细 暂时隐藏:后台暂无可编辑字段,恢复时把下面 JSX 注释取消即可 */}
        {/*
        <div className={styles.chartSection}>
          <h2 className={styles.sectionTitle}>{tr('earningsTrend')}</h2>
          <div className={styles.chartCard}>
            {earningsLoading ? (
              <p className={styles.chartPlaceholder}>{tr('earningsLoading')}</p>
            ) : earningsData.length > 0 ? (
              <EarningsChart data={earningsData} currency={miner?.currency?.split(',')[0] || 'BTC'} />
            ) : (
              <p className={styles.chartPlaceholder}>{tr('noEarningsData')}</p>
            )}
          </div>
        </div>

        <div className={styles.inventorySection}>
          <h2 className={styles.sectionTitle}>{tr('specification')}</h2>
          <div className={styles.inventoryCard}>
            <div className={styles.inventoryGrid}>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '上架日期' : 'Listing Date'}</p>
                <p className={styles.inventoryValue}>{detail.list_date || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '可售数量' : 'Available Qty'}</p>
                <p className={styles.inventoryValue}>{detail.available_qty}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '交割期限' : 'Delivery Period'}</p>
                <p className={styles.inventoryValue}>{detail.estimated_delivery || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '矿机状态' : 'Miner Status'}</p>
                <p className={`${styles.inventoryValue} ${styles.inventoryHighlight}`}>{detail.sale_status || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '预购' : 'Pre-order'}</p>
                <button className={styles.buyNowButton} onClick={handleBuyNow} disabled={isSoldOut || addingToCart}>{tr('buyNow')}</button>
              </div>
            </div>
            <div style={{ height: '1px', background: 'rgba(255,255,255,0.1)', margin: '16px 0' }} />
            <div className={styles.inventoryGrid}>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '托管矿场' : 'Hosting Farm'}</p>
                <p className={styles.inventoryValue}>{detail.location || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '质保期限' : 'Warranty Period'}</p>
                <p className={styles.inventoryValue}>{detail.warranty_period || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '有无售后记录' : 'After-sale Record'}</p>
                <p className={styles.inventoryValue}>{detail.has_after_sale || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '静态回本周期' : 'Payback Period'}</p>
                <p className={styles.inventoryValue}>{detail.payback_period || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '运维电费占比' : 'Opex Ratio'}</p>
                <p className={styles.inventoryValue}>{detail.opex_ratio || '-'}</p>
              </div>
            </div>
            <div style={{ height: '1px', background: 'rgba(255,255,255,0.1)', margin: '16px 0' }} />
            <div className={styles.inventoryGrid}>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '历史销售记录' : 'Historical Sales'}</p>
                <p className={styles.inventoryValue}>{detail.total_sold || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '总销售百分比' : 'Sold Percentage'}</p>
                <p className={styles.inventoryValue}>{detail.sold_percentage || '-'}</p>
              </div>
              <div className={styles.inventoryItem}>
                <p className={styles.inventoryLabel}>{locale === 'zh' ? '接受固定金额' : 'Fixed Amount'}</p>
                <p className={styles.inventoryValue}>{detail.hosting_fee_unit || '-'}</p>
              </div>
            </div>
          </div>
        </div>
        */}

        {/* 常见问题 */}
        {faq.length > 0 && (
          <div className={styles.faqSection}>
            <h2 className={styles.sectionTitle}>{tr('faq')}</h2>
            {faq.map((item, index) => {
              const isOpen = expandedFaq.has(index)
              return (
                <div key={index} className={`${styles.faqItem} ${isOpen ? styles.faqItemOpen : ''}`}>
                  <div className={styles.faqHeader} onClick={() => toggleFaq(index)}>
                    <p className={styles.faqQuestion}>{item.question}</p>
                    <span className={`${styles.faqIcon} ${isOpen ? styles.faqIconOpen : ''}`}>
                      <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
                        <path d="M2 4L6 8L10 4" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
                      </svg>
                    </span>
                  </div>
                  {isOpen && item.answer && (
                    <div className={styles.faqAnswer}>
                      <p className={styles.faqAnswerText}>{item.answer}</p>
                    </div>
                  )}
                </div>
              )
            })}
          </div>
        )}

        {/* 免责声明 */}
        {disclaimer.length > 0 && (
          <div className={styles.disclaimerSection}>
            <h2 className={styles.sectionTitle}>{tr('disclaimer')}</h2>
            <div className={styles.disclaimerCard}>
              {disclaimer.map((text, index) => (
                <p key={index} className={styles.disclaimerText}>{text}</p>
              ))}
            </div>
          </div>
        )}

        {/* 弹窗 */}
        {alertInfo && (
          <Alert
            title={alertInfo.title}
            message={alertInfo.message}
            onClose={() => setAlertInfo(null)}
          />
        )}
      </div>
    </div>
  )
}
