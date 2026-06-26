'use client'

import { useState, useEffect, useCallback } from 'react'
import Image from 'next/image'
import { Link, useRouter } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { minerApi, rentalApi, cartApi } from '@/lib/api'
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
  images: string // JSON array string
}

interface HostedMinerItem {
  id: number
  miner_id: number
  slug: string
  badge: string
  status: string
  price: number
  price_unit: string
  unit_price: string
  hosting_fee: string
  hosting_daily: string
  available_qty: number
  sold_percentage: string
  location: string
  miner: MinerBase
}

interface DirectMinerItem {
  id: number
  miner_id: number
  slug: string
  badge: string
  status: string
  price: number
  original_price: number
  price_unit: string
  price_per_g: string
  shipping_date: string
  payment_methods: string // JSON array string
  miner: MinerBase
}

interface RentalItem {
  id: number
  miner_id: number
  slug: string
  rental_type: string
  days: number
  price: number
  total_rent: number
  hosting_fee: string
  hosting_daily: string
  available_qty: number
  status: string
  pool: string
  location: string
  badge: string
  miner: MinerBase | null
}

// ===== 工具函数 =====

/** 从 JSON 数组字符串中取第一张图片 */
function getFirstImage(imagesJson: string, fallback: string = '/images/miners/miner-d1.png'): string {
  if (!imagesJson) return fallback
  try {
    const arr = JSON.parse(imagesJson)
    if (Array.isArray(arr) && arr.length > 0) return arr[0]
  } catch {
    // 不是 JSON，可能就是一个直接路径
    if (imagesJson.startsWith('/')) return imagesJson
  }
  return fallback
}

/** 解析托管费字符串，如 "$0.0780/kWh" → 0.0780 */
function parseHostingFee(feeStr: string): number {
  if (!feeStr) return 0
  const match = feeStr.match(/\$?([\d.]+)/)
  return match ? parseFloat(match[1]) : 0
}

/** 解析每日托管费字符串，如 "$10.06/台/天" → 10.06 */
function parseDailyFee(dailyStr: string): number {
  if (!dailyStr) return 0
  const match = dailyStr.match(/\$?([\d.]+)/)
  return match ? parseFloat(match[1]) : 0
}

/** 解析 price_per_g，如 "$425.45/G" → 425.45 */
function parsePricePerG(ppg: string): number {
  if (!ppg) return 0
  const match = ppg.match(/\$?([\d.]+)/)
  return match ? parseFloat(match[1]) : 0
}

/** 解析挖矿币种字符串，逗号分隔，统一转小写，最多展示6个 */
function parseCurrencies(currencyStr: string): string[] {
  if (!currencyStr) return []
  return currencyStr.split(',').map(c => c.trim().toLowerCase()).filter(Boolean).slice(0, 6)
}

// 有真实图标的币种（对应 /public/crypto-icons/{coin}.png）
const ICON_COINS = new Set([
  'btc','eth','ltc','doge','usdt','usdc','bnb','sol','xrp','ada',
  'dot','matic','shib','avax','trx','link','xlm','atom','near','algo',
  'bch','xmr','dash','zec','etc','eos','xtz',
])

// 无真实图标时的颜色兜底
const COIN_COLORS: Record<string, string> = {
  bells: '#E8A838', lky: '#4CAF50', pep: '#5AB552',
  jkc: '#7B5EA7', dingo: '#D4722A', shic: '#E84393',
  crc: '#2196F3', trmp: '#B71C1C',
}

function CoinIcon({ coin }: { coin: string }) {
  const [imgError, setImgError] = useState(false)
  if (ICON_COINS.has(coin) && !imgError) {
    return (
      <img
        src={`/crypto-icons/${coin}.png`}
        alt={coin.toUpperCase()}
        width={20}
        height={20}
        style={{ borderRadius: '50%' }}
        onError={() => setImgError(true)}
      />
    )
  }
  const bg = COIN_COLORS[coin] ?? '#4A6080'
  const label = coin.slice(0, 2).toUpperCase()
  return (
    <span style={{
      width: 20, height: 20, borderRadius: '50%',
      background: bg, color: '#fff',
      display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
      fontSize: 8, fontWeight: 700, flexShrink: 0,
    }}>
      {label}
    </span>
  )
}

export default function MinersPage() {
  const tr = useTranslations('miners')
  const tRental = useTranslations('rental')
  const tc = useTranslations('common')
  const router = useRouter()
  const locale = useLocale()

  const getInitialTab = (): 'hosted' | 'direct' | 'rental' => {
    if (typeof window !== 'undefined') {
      const params = new URLSearchParams(window.location.search)
      const tab = params.get('tab')
      if (tab === 'direct') return 'direct'
      if (tab === 'rental') return 'rental'
    }
    return 'hosted'
  }

  const [activeTab, setActiveTab] = useState<'hosted' | 'direct' | 'rental'>(getInitialTab())

  const [hostedMiners, setHostedMiners] = useState<HostedMinerItem[]>([])
  const [directMiners, setDirectMiners] = useState<DirectMinerItem[]>([])
  const [rentals, setRentals] = useState<RentalItem[]>([])
  const [loading, setLoading] = useState(true)
  const [rentalsLoading, setRentalsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [addingToCart, setAddingToCart] = useState<string | null>(null)
  //state 来管理弹窗
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  // 获取数据（托管 + 直购）
  const fetchData = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const [hostedRes, directRes] = await Promise.all([
        minerApi.listHosted({ page_size: 50 }),
        minerApi.listDirect({ page_size: 50 }),
      ])
      setHostedMiners(hostedRes.data.hosted_miners || [])
      setDirectMiners(directRes.data.direct_miners || [])
    } catch (err: any) {
      console.error('Failed to fetch miners:', err)
      setError(tr('loadingFailed'))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchData()
  }, [fetchData])

  // 获取租赁矿机数据
  useEffect(() => {
    if (activeTab === 'rental') {
      setRentalsLoading(true)
      rentalApi.list()
        .then(res => setRentals(res.data?.data || res.data || []))
        .catch(() => setRentals([]))
        .finally(() => setRentalsLoading(false))
    }
  }, [activeTab])

  // 加入购物车（仅直购使用）
  const handleAddToCart = async (
    e: React.MouseEvent,
    productType: 'hosted' | 'direct',
    productId: number,
    slug: string
  ) => {
    e.preventDefault()
    e.stopPropagation()
    const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null
    if (!token) {
      router.push(`/${locale}/login`)
      return
    }
    setAddingToCart(slug)
    try {
      await cartApi.add(productType, productId, 1)
      setAlertInfo({ title: tr('alert'), message: tr('addToCart') })
    } catch (err: any) {
      setAlertInfo({ title: tr('alert'), message: err.response?.data?.error || tr('addToCartFailed') })
    } finally {
      setAddingToCart(null)
    }
  }

  const formatPrice = (price: number) => {
    return price.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
  }

  // 加载骨架屏
  if (loading) {
    return (
      <div className={styles.page}>
        <div className={styles.banner}>
          <div className={styles.bannerContent}>
            <h1 className={styles.bannerTitle}>{tr('bannerTitle')}</h1>
            <p className={styles.bannerSubtitle}>{tr('bannerSubtitle')}</p>
          </div>
          <Image
            src="/images/miners/banner-miner.png"
            alt="Miner"
            width={445}
            height={280}
            className={styles.bannerImage}
            priority
          />
        </div>
        <section className={styles.section}>
          <h2 className={styles.sectionTitle}>{tr('hotMiners')}</h2>
          <div className={styles.minerGrid}>
            {[1, 2, 3].map((i) => (
              <div key={i} className={styles.skeletonCard}>
                <div className={styles.skeletonHeader} />
                <div className={styles.skeletonBody} />
              </div>
            ))}
          </div>
        </section>
      </div>
    )
  }

  // 错误提示
  if (error) {
    return (
      <div className={styles.page}>
        <div className={styles.banner}>
          <div className={styles.bannerContent}>
            <h1 className={styles.bannerTitle}>{tr('bannerTitle')}</h1>
            <p className={styles.bannerSubtitle}>{tr('bannerSubtitle')}</p>
          </div>
        </div>
        <section className={styles.section}>
          <div className={styles.errorMessage}>
            <p>{error}</p>
            <button className={styles.retryButton} onClick={fetchData}>{tc('retry')}</button>
          </div>
        </section>
      </div>
    )
  }

  return (
    <div className={styles.page}>
      {/* Banner */}
      <div className={styles.banner}>
        <div className={styles.bannerContent}>
          <h1 className={styles.bannerTitle}>{tr('bannerTitle')}</h1>
          <p className={styles.bannerSubtitle}>{tr('bannerSubtitle')}</p>
        </div>
        <Image
          src="/images/miners/banner-miner.png"
          alt="Miner"
          width={445}
          height={280}
          className={styles.bannerImage}
          priority
        />
      </div>

      {/* Tab 切换 */}
      <section className={styles.section}>
        <div className={styles.tabBar}>
          <button
            onClick={() => setActiveTab('hosted')}
            className={activeTab === 'hosted' ? styles.activeTab : styles.tab}
          >
            {tr('hotMiners')}
          </button>
          <button
            onClick={() => setActiveTab('direct')}
            className={activeTab === 'direct' ? styles.activeTab : styles.tab}
          >
            {tr('directPurchase')}
          </button>
          <button
            onClick={() => setActiveTab('rental')}
            className={activeTab === 'rental' ? styles.activeTab : styles.tab}
          >
            {tRental('title')}
          </button>
        </div>
      </section>

      {/* 在架矿机 Tab */}
      {activeTab === 'hosted' && (
        <>
          {hostedMiners.length > 0 ? (
            <section className={styles.section}>
              <div className={styles.minerGrid}>
                {hostedMiners.map((item) => {
                  const miner = item.miner
                  const image = miner ? getFirstImage(miner.images) : '/images/miners/miner-d1.png'
                  const isSoldOut = item.status === 'sold_out'
                  const hostingFeeNum = parseHostingFee(item.hosting_fee)
                  const dailyFeeNum = parseDailyFee(item.hosting_daily)

                  return (
                    <Link href={`/${locale}/miners/hosted/${item.slug}`} key={item.slug} className={styles.minerCard}>
                      {item.badge && (
                        <span className={`${styles.badge} ${styles[`badge${item.badge}`] || ''}`}>
                          {item.badge}
                        </span>
                      )}
                      <div className={styles.minerCardHeader}>
                        <h3 className={styles.minerName}>{miner?.name || item.slug}</h3>
                      </div>

                      <div className={styles.minerCardBody}>
                        <div className={styles.minerImageWrapper}>
                          <Image
                            src={image}
                            alt={miner?.name || ''}
                            width={160}
                            height={160}
                            className={styles.minerImage}
                          />
                        </div>

                        <div className={styles.minerInfo}>
                          <div className={styles.minerSpecs}>
                            <span className={styles.specItem}>{miner?.hashrate || '-'}</span>
                            <span className={styles.specItem}>{miner?.power || '-'}</span>
                            <span className={styles.specItem}>{miner?.efficiency || '-'}</span>
                          </div>
                          <div className={styles.priceSection}>
                            <p className={styles.priceLabel}>{tr('machinePrice')}</p>
                            <p className={styles.priceValue}>
                              ${formatPrice(item.price)}
                              <span className={styles.priceUnit}>{tc('perUnit')}</span>
                            </p>
                          </div>

                          <div className={styles.hostingSection}>
                            <p className={styles.hostingLabel}>{tr('hostingFeeUnit')}</p>
                            <p className={styles.hostingValue}>
                              {hostingFeeNum > 0 ? `$${hostingFeeNum.toFixed(4)}/kWh` : item.hosting_fee || '-'}
                            </p>
                            <p className={styles.hostingDaily}>
                              {dailyFeeNum > 0 ? `$${dailyFeeNum.toFixed(4)}` : item.hosting_daily || '-'}
                              {dailyFeeNum > 0 && tr('perDayPerUnit')}
                            </p>
                          </div>

                          <Link
                            href={`/${locale}/checkout?miner_id=${item.id}&quantity=1&electricity_days=10`}
                            className={styles.buyButton}
                            style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', textDecoration: 'none' }}
                          >
                            {isSoldOut ? (
                              <span className={styles.soldOut}>{tc('soldOut')}</span>
                            ) : (
                              <span style={{ color: '#fff', fontSize: 14, fontWeight: 600 }}>{tr('buyNow')}</span>
                            )}
                          </Link>
                        </div>
                      </div>
                    </Link>
                  )
                })}
              </div>
            </section>
          ) : (
            <section className={styles.section}>
              <div className={styles.emptyState}>
                <p>{tc('noMiners')}</p>
              </div>
            </section>
          )}
        </>
      )}

      {/* 矿机直购 Tab */}
      {activeTab === 'direct' && (
        <>
          {directMiners.length > 0 ? (
            <section className={styles.section}>
              <div className={styles.minerGridFull}>
                {directMiners.map((item) => {
                  const miner = item.miner
                  const image = miner ? getFirstImage(miner.images) : '/images/miners/miner-d1.png'
                  const pricePerG = parsePricePerG(item.price_per_g)
                  const currencies = parseCurrencies(miner?.currency || '')
                  const isSoldOut = item.status === 'sold_out'

                  return (
                    <Link href={`/${locale}/miners/${item.slug}`} key={item.slug} className={styles.directCard}>
                      {item.badge && (
                        <span className={`${styles.badge} ${styles[`badge${item.badge}`] || ''}`}>
                          {item.badge}
                        </span>
                      )}
                      <div className={styles.minerCardHeader}>
                        <h3 className={styles.minerName}>{miner?.name || item.slug}</h3>
                      </div>

                      <div className={styles.directCardBody}>
                        <div className={styles.directLeft}>
                          <div className={styles.directImageWrapper}>
                            <Image
                              src={image}
                              alt={miner?.name || ''}
                              width={160}
                              height={160}
                              className={styles.minerImage}
                            />
                          </div>
                          {currencies.length > 0 && (
                            <div className={styles.paymentIcons}>
                              {currencies.map((coin, index) => (
                                <CoinIcon key={index} coin={coin} />
                              ))}
                            </div>
                          )}
                        </div>

                        <div className={styles.directInfo}>
                          <div className={styles.minerSpecs}>
                            <span className={styles.specItem}>{miner?.hashrate || '-'}</span>
                            <span className={styles.specItem}>{miner?.power || '-'}</span>
                            <span className={styles.specItem}>{miner?.efficiency || '-'}</span>
                          </div>
                          <div className={styles.priceSection}>
                            <p className={styles.priceLabel}>{tr('machinePrice')}</p>
                            <p className={styles.priceValue}>
                              ${formatPrice(item.price)}
                              <span className={styles.priceUnit}>{tc('perUnit')}</span>
                            </p>
                            {pricePerG > 0 && (
                              <p className={styles.perGPrice}>${pricePerG}/G</p>
                            )}
                          </div>

                          <div className={styles.shippingInfo}>
                            <span className={styles.shippingLabel}>{tr('shippingDate')} </span>
                            <span className={styles.shippingValue}>{item.shipping_date || '-'}</span>
                          </div>

                          <button
                            className={styles.buyButton}
                            disabled={isSoldOut || addingToCart === item.slug}
                            onClick={(e) => handleAddToCart(e, 'direct', item.id, item.slug)}
                          >
                            {isSoldOut ? (
                              <span className={styles.soldOut}>{tc('soldOut')}</span>
                            ) : addingToCart === item.slug ? (
                              <span>{tc('adding')}</span>
                            ) : (
                              <Image src="/images/miners/buy.png" alt="Cart" width={24} height={20} className={styles.cartIconImage} />
                            )}
                          </button>
                        </div>
                      </div>
                    </Link>
                  )
                })}
              </div>
            </section>
          ) : (
            <section className={styles.section}>
              <div className={styles.emptyState}>
                <p>{tc('noMiners')}</p>
              </div>
            </section>
          )}
        </>
      )}

      {/* 租赁矿机 Tab */}
      {activeTab === 'rental' && (
        <>
          {rentalsLoading ? (
            <section className={styles.section}>
              <div className={styles.minerGrid}>
                {[1, 2, 3].map((i) => (
                  <div key={i} className={styles.skeletonCard}>
                    <div className={styles.skeletonHeader} />
                    <div className={styles.skeletonBody} />
                  </div>
                ))}
              </div>
            </section>
          ) : rentals.length > 0 ? (
            <section className={styles.section}>
              <div className={styles.minerGridFull}>
                {rentals.map((rental) => {
                  const miner = rental.miner
                  const image = miner ? getFirstImage(miner.images) : '/images/miners/miner-d1.png'
                  const isSoldOut = rental.status === 'sold_out'
                  const isPackage = rental.rental_type === 'package'
                  const hostingFeeNum = parseHostingFee(rental.hosting_fee)
                  const dailyFeeNum = parseDailyFee(rental.hosting_daily)

                  return (
                    <Link
                      href={`/${locale}/miners/rental/${rental.slug}`}
                      key={rental.slug}
                      className={styles.minerCard}
                    >
                      {rental.badge && (
                        <span className={`${styles.badge} ${styles[`badge${rental.badge}`] || ''}`}>
                          {rental.badge}
                        </span>
                      )}
                      <div className={styles.minerCardHeader}>
                        <h3 className={styles.minerName}>{miner?.name || rental.slug}</h3>
                      </div>

                      <div className={styles.minerCardBody}>
                        <div className={styles.minerImageWrapper}>
                          <Image
                            src={image}
                            alt={miner?.name || ''}
                            width={160}
                            height={160}
                            className={styles.minerImage}
                          />
                        </div>

                        <div className={styles.minerInfo}>
                          <div className={styles.minerSpecs}>
                            <span className={styles.specItem}>{miner?.hashrate || '-'}</span>
                            <span className={styles.specItem}>{miner?.power || '-'}</span>
                            <span className={styles.specItem}>{miner?.efficiency || '-'}</span>
                          </div>

                          <div style={{ marginBottom: 12 }}>
                            <span className={`${styles.badge} ${isPackage ? styles.badgeHOT : styles.badgeSALE}`}>
                              {isPackage ? tRental('packageBadge') : tRental('dailyBadge')}
                            </span>
                          </div>

                          <p className={styles.hostingDaily}>
                            {tRental('daysLabel', { days: rental.days })}
                          </p>

                          <div className={styles.priceSection}>
                            {isPackage ? (
                              <>
                                <p className={styles.priceLabel}>{tRental('packagePrice')}</p>
                                <p className={styles.priceValue}>
                                  ${formatPrice(rental.price)}
                                </p>
                              </>
                            ) : (
                            <div className={styles.hostingSection}>
                                <p className={styles.priceLabel}>{tRental('totalRent')}</p>
                                <p className={styles.priceValue}>
                                  ${formatPrice(rental.total_rent)}
                                </p>
                                <p className={styles.hostingLabel}>{tRental('elecPrice')}</p>
                                <p className={styles.hostingValue}>
                                  {hostingFeeNum > 0 ? `$${hostingFeeNum.toFixed(4)}/kWh` : rental.hosting_fee || '-'}
                                </p>
                                <p className={styles.hostingDaily}>
                                  {dailyFeeNum > 0 ? `$${dailyFeeNum.toFixed(4)}` : rental.hosting_daily || '-'}
                                  {dailyFeeNum > 0 && tc('perDay')}
                                </p>
                              </div>
                            )}
                          </div>

                          <button
                            className={styles.buyButton}
                            disabled={isSoldOut}
                          >
                            {isSoldOut ? (
                              <span className={styles.soldOut}>{tRental('soldOut')}</span>
                            ) : (
                              <span style={{ color: '#fff' }}>{tRental('buyNow')}</span>
                            )}
                          </button>
                        </div>
                      </div>
                    </Link>
                  )
                })}
              </div>
            </section>
          ) : (
            <section className={styles.section}>
              <div className={styles.emptyState}>
                <p>{tc('noMiners')}</p>
              </div>
            </section>
          )}
        </>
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
  )
}
