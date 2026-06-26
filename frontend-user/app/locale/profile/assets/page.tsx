'use client'

import { type MouseEvent, useMemo, useRef, useState, useEffect } from 'react'
import { Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { contractApi, profitabilityApi } from '@/lib/api'
import styles from './page.module.css'

import { formatPrice } from '@/lib/format'
interface NetworkStats {
  coin: string
  algorithm: string
  difficulty: number
  difficulty_display: string
  hash_rate: number
  hash_rate_display: string
  coin_price: number
  block_reward: number
  updated_at: string
}

interface MinerOption {
  id: number
  name: string
  currency: string
}

interface DailyEarning {
  date: string
  earning_coin: number
  earning_usd: number
  difficulty?: number
  coin_price?: number
}

interface EarningsResponse {
  miner_name: string
  coin: string
  days: number
  earnings: DailyEarning[]
}


function formatUsdValue(value: number): string {
  if (!Number.isFinite(value)) return '--'
  const abs = Math.abs(value)
  const decimals = abs >= 1 ? 2 : abs >= 0.1 ? 3 : 4
  return `$${value.toFixed(decimals)}`
}

type ChartPoint = { x: number; y: number }

function buildSmoothPath(points: ChartPoint[]): string {
  if (points.length === 0) return ''
  if (points.length === 1) {
    return `M ${points[0].x} ${points[0].y}`
  }
  const path = [`M ${points[0].x} ${points[0].y}`]
  for (let i = 0; i < points.length - 1; i += 1) {
    const p0 = i === 0 ? points[i] : points[i - 1]
    const p1 = points[i]
    const p2 = points[i + 1]
    const p3 = i + 2 < points.length ? points[i + 2] : p2
    const c1x = p1.x + (p2.x - p0.x) / 6
    const c1y = p1.y + (p2.y - p0.y) / 6
    const c2x = p2.x - (p3.x - p1.x) / 6
    const c2y = p2.y - (p3.y - p1.y) / 6
    path.push(`C ${c1x} ${c1y} ${c2x} ${c2y} ${p2.x} ${p2.y}`)
  }
  return path.join(' ')
}

export default function AssetsPage() {
  const t = useTranslations('assets')
  const tc = useTranslations('common')
  const locale = useLocale()
  const [selectedPeriod, setSelectedPeriod] = useState('30')
  const [networkData, setNetworkData] = useState<Record<string, NetworkStats> | null>(null)
  const [loading, setLoading] = useState(true)
  const [minerCount, setMinerCount] = useState<number | null>(null)
  const [miners, setMiners] = useState<MinerOption[]>([])
  const [selectedMinerId, setSelectedMinerId] = useState<number | null>(null)
  const [earnings, setEarnings] = useState<DailyEarning[]>([])
  const [earningsInfo, setEarningsInfo] = useState<EarningsResponse | null>(null)
  const [earningsLoading, setEarningsLoading] = useState(false)
  const [hoverIndex, setHoverIndex] = useState<number | null>(null)
  const chartRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    profitabilityApi.getNetworkAll()
      .then(res => {
        setNetworkData(res.data?.data || null)
      })
      .catch(() => { /* network data unavailable */ })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    contractApi.list({ page: 1, page_size: 1 })
      .then(res => {
        const total = res.data?.total
        setMinerCount(typeof total === 'number' ? total : 0)
      })
      .catch(() => setMinerCount(0))
  }, [])

  useEffect(() => {
    profitabilityApi.getMiners()
      .then(res => {
        const list = res.data?.data || []
        setMiners(list)
        if (list.length > 0) {
          setSelectedMinerId(list[0].id)
        }
      })
      .catch(() => { /* network data unavailable */ })
  }, [])

  useEffect(() => {
    if (!selectedMinerId) return
    setEarningsLoading(true)
    profitabilityApi.getEarnings({ miner_id: selectedMinerId, days: 30, unit: 'usd' })
      .then(res => {
        const data = res.data?.data || null
        setEarningsInfo(data)
        setEarnings(data?.earnings || [])
      })
      .catch(() => {
        setEarningsInfo(null)
        setEarnings([])
      })
      .finally(() => setEarningsLoading(false))
  }, [selectedMinerId])

  const ltcStats = networkData?.LTC
  const btcStats = networkData?.BTC
  const selectedMiner = miners.find((item) => item.id === selectedMinerId) || null
  const chartUnit = earningsInfo?.unit === 'usd' ? 'USD' : 'USD'
  const chartValues = useMemo(() => earnings.map((item) => item.earning_usd), [earnings])
  const chartConfig = useMemo(() => {
    if (chartValues.length === 0) {
      return {
        yLabels: Array.from({ length: 5 }, () => '--'),
        linePath: '',
        areaPath: '',
        points: [] as ChartPoint[],
      }
    }
    const min = Math.min(...chartValues)
    const max = Math.max(...chartValues)
    const range = max - min || Math.max(max, 0.000001)
    const padding = range * 0.1
    const minValue = Math.max(0, min - padding)
    const maxValue = max + padding
    const yTop = 5
    const yBottom = 95
    const yRange = maxValue - minValue || 1
    const points = chartValues.map((value, index) => {
      const x = chartValues.length === 1 ? 50 : (index / (chartValues.length - 1)) * 100
      const y = yBottom - ((value - minValue) / yRange) * (yBottom - yTop)
      return {
        x: Number(x.toFixed(2)),
        y: Number(y.toFixed(2)),
      }
    })
    const linePath = buildSmoothPath(points)
    const firstPoint = points[0]
    const lastPoint = points[points.length - 1]
    const areaPath = linePath
      ? `${linePath} L ${lastPoint.x} ${yBottom} L ${firstPoint.x} ${yBottom} Z`
      : ''
    const yLabels = Array.from({ length: 5 }, (_, i) => {
      const val = maxValue - ((maxValue - minValue) / 4) * i
      return formatUsdValue(val)
    })
    return {
      yLabels,
      linePath,
      areaPath,
      points,
    }
  }, [chartValues])
  const xLabelStep = Math.max(1, Math.ceil(earnings.length / 8))
  const activeIndex = hoverIndex !== null ? hoverIndex : (earnings.length ? earnings.length - 1 : null)
  const activeEarning = activeIndex !== null ? earnings[activeIndex] : null
  const activePoint = activeIndex !== null ? chartConfig.points[activeIndex] : null
  const tooltipX = activePoint ? Math.min(92, Math.max(8, activePoint.x)) : 0


  const handleChartMove = (event: MouseEvent<HTMLDivElement>) => {
    if (!chartRef.current || chartConfig.points.length === 0) return
    const rect = chartRef.current.getBoundingClientRect()
    const ratio = (event.clientX - rect.left) / rect.width
    const rawIndex = Math.round(ratio * (chartConfig.points.length - 1))
    const nextIndex = Math.min(chartConfig.points.length - 1, Math.max(0, rawIndex))
    setHoverIndex(nextIndex)
  }

  const handleChartLeave = () => {
    setHoverIndex(null)
  }

  const platformStats = [
    {
      label: t('networkHashrate'),
      value: loading ? '...' : (ltcStats?.hash_rate_display || '--'),
      sub: 'LTC / Scrypt',
      icon: '🌐',
    },
    {
      label: t('networkDifficulty'),
      value: loading ? '...' : (ltcStats?.difficulty_display || '--'),
      sub: 'LTC',
      icon: '📊',
    },
    {
      label: t('ltcPrice'),
      value: loading ? '...' : formatPrice(ltcStats?.coin_price || 0),
      icon: 'Ł',
    },
    {
      label: t('btcPrice'),
      value: loading ? '...' : formatPrice(btcStats?.coin_price || 0),
      icon: '₿',
    },
  ]

  return (
    <div className={styles.page}>
      {/* Breadcrumb */}
      <div className={styles.breadcrumb}>
        <span className={styles.breadcrumbLink}>{t('breadcrumb')}</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbCurrent')}</span>
      </div>

      {/* 平台实时数据 */}
      <h2 className={styles.sectionTitle}>{t('platformData')}</h2>
      <div className={styles.statsGrid}>
        {platformStats.map((stat, index) => (
          <div key={index} className={styles.statCard}>
            <p className={styles.statLabel}>{stat.label}</p>
            <p className={styles.statValue}>
              {stat.value}
            </p>
            {stat.sub && <p className={styles.statSub}>{stat.sub}</p>}
            <span className={styles.statIcon}>{stat.icon}</span>
          </div>
        ))}
      </div>

      {/* 挖矿收益 */}
      <div className={styles.chartSection}>
        <div className={styles.chartHeader}>
          <h2 className={styles.sectionTitle} style={{ margin: 0 }}>{t('miningProfit')}</h2>
          <div className={styles.minerSelect}>
            <span className={styles.minerSelectLabel}>{t('minerSelect')}</span>
            <div className={styles.minerSelectControl}>
              <select
                className={styles.minerSelectInput}
                value={selectedMinerId ?? ''}
                onChange={(e) => setSelectedMinerId(Number(e.target.value))}
              >
                <option value="" disabled>{t('selectMiner')}</option>
                {miners.map((item) => (
                  <option key={item.id} value={item.id}>{item.name}</option>
                ))}
              </select>
            </div>
          </div>
        </div>

        <div className={styles.chartContainer}>
          <div className={styles.chartPlaceholder}>
            <div className={styles.chartYAxis}>
              {chartConfig.yLabels.map((label, i) => (
                <span key={i} className={styles.chartYLabel}>{label}</span>
              ))}
            </div>
            <div className={styles.chartArea}>
              {chartConfig.yLabels.map((_, i) => (
                <div key={i} className={styles.chartGridLine} />
              ))}
            </div>
            {!earningsLoading && chartConfig.linePath && (
              <div
                className={styles.chartPlot}
                ref={chartRef}
                onMouseMove={handleChartMove}
                onMouseLeave={handleChartLeave}
              >
                <svg className={styles.chartSvg} viewBox="0 0 100 100" preserveAspectRatio="none">
                  <defs>
                    <linearGradient id="lineGrad" x1="0" y1="0" x2="1" y2="0">
                      <stop offset="0%" stopColor="#45B8FF" stopOpacity="0.6" />
                      <stop offset="50%" stopColor="#45B8FF" stopOpacity="1" />
                      <stop offset="100%" stopColor="#45B8FF" stopOpacity="0.6" />
                    </linearGradient>
                    <linearGradient id="fillGrad" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor="rgba(69,184,255,0.22)" />
                      <stop offset="100%" stopColor="rgba(69,184,255,0)" />
                    </linearGradient>
                  </defs>
                  <path
                    d={chartConfig.linePath}
                    className={styles.chartLinePath}
                    fill="none"
                    stroke="#6fb9ff"
                    strokeOpacity="0.9"
                    strokeWidth="0.4"
                    vectorEffect="non-scaling-stroke"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
                {activePoint && (
                  <>
                    <div className={styles.chartHoverLine} style={{ left: `${activePoint.x}%` }} />
                    <div
                      className={styles.chartHoverDot}
                      style={{ left: `calc(${activePoint.x}% - 4px)`, top: `calc(${activePoint.y}% - 4px)` }}
                    />
                    {activeEarning && (
                      <div
                        className={styles.chartTooltip}
                        style={{ left: `${tooltipX}%`, top: `calc(${activePoint.y}% - 12px)` }}
                      >
                        <p className={styles.tooltipTitle}>{earningsInfo?.miner_name || selectedMiner?.name || '--'}</p>
                        <p className={styles.tooltipDate}>{activeEarning.date}</p>
                <p className={styles.tooltipValue}>+{formatUsdValue(activeEarning.earning_usd)} {chartUnit}</p>
                      </div>
                    )}
                  </>
                )}
              </div>
            )}
            {earningsLoading && (
              <div className={styles.chartEmpty}>{tc('loading')}</div>
            )}
            {!earningsLoading && !chartConfig.linePath && (
              <div className={styles.chartEmpty}>{t('noChartData')}</div>
            )}
            <div className={styles.chartXAxis}>
              {earnings.map((item, i) => (
                <span
                  key={`${item.date}-${i}`}
                  className={`${styles.chartXLabel} ${i % xLabelStep === 0 ? '' : styles.chartXLabelHidden}`}
                >
                  {i % xLabelStep === 0 ? item.date : ''}
                </span>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* 资产概览 */}
      <div className={styles.overviewSection}>
        <div className={styles.overviewHeader}>
          <h2 className={styles.sectionTitle} style={{ margin: 0 }}>{t('assetOverview')}</h2>
        </div>


        <div className={styles.overviewCard}>
          <div className={styles.overviewTopRow}>
            <div className={styles.overviewItem}>
              <span className={styles.overviewLabel}>{t('holdMiners')}</span>
              <span className={styles.overviewValue}>
                {(minerCount ?? '--')}{t('unitMiners')}
              </span>
            </div>
            <div className={styles.overviewItem}>
              <span className={styles.overviewLabel}>{t('runningStatus')}</span>
              <span className={styles.statusDot} />
              <span className={styles.overviewValue}>{minerCount ? t('allNormal') : t('noMiner')}</span>
            </div>
          </div>

          {/* 暂时隐藏收益汇总 */}


          <Link href={`/${locale}/miners`}>
            <button className={styles.addPositionBtn}>{t('addPosition')}</button>
          </Link>
        </div>
      </div>
    </div>
  )
}
