'use client'

import { useState, useEffect, useCallback } from 'react'
import Image from 'next/image'
import { Link, useRouter } from '@/i18n/navigation'
import { parseAmount } from '@/lib/format'
import { useTranslations, useLocale } from 'next-intl'
import { minerApi, rentalApi, cartApi, profitabilityApi, siteConfigApi } from '@/lib/api'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'
import { getFirstImage } from '@/lib/miner-utils'

// ===== 类型定义 =====
interface FeaturedMiner {
  id: number
  slug: string
  badge: string
  status: string
  price: number
  hosting_fee: string
  hosting_daily: string
  unit_price?: string
  available_qty: number
  estimated_delivery?: string
  miner: {
    id: number
    name: string
    hashrate: string
    power: string
    efficiency: string
    algorithm: string
    currency: string
    images: string
  } | null
}

// Trading market products
const tradingProducts = [
  { id: 1, name: 'VolcMiner D3', hashrate: '78 T', power: '3970 w', coins: ['LTC', 'Doge'], price: 6095.80, image: '/images/miners/d3.png' },
  { id: 2, name: 'VolcMiner D1 Hydro', hashrate: '180 T', power: '5980 w', coins: ['LTC', 'Doge'], price: 8958.80, image: '/images/miners/d1-pro.png' },
  { id: 3, name: 'VolcMiner D1 Hydro', hashrate: '180 T', power: '5980 w', coins: ['LTC', 'Doge'], price: 558.80, image: '/images/miners/d1-pro.png' },
  { id: 4, name: 'VolcMiner D1 Mini Pro', hashrate: '5.3 T', power: '900 w', coins: ['LTC', 'Doge'], price: 758.80, image: '/images/miners/d3.png' },
]

// News data
const newsItems = [
  { id: 1, title: 'North American mining farm', image: '/images/news/news-bg.png' },
  { id: 2, title: 'North American mining farm', image: '/images/news/farm1.jpg' },
  { id: 3, title: 'North American mining farm', image: '/images/news/farm2.jpg' },
  { id: 4, title: 'North American mining farm', image: '/images/news/farm3.jpg' },
]


// Badge 颜色映射
function getBadgeColor(badge: string): string {
  const lower = badge?.toLowerCase() || ''
  if (lower.includes('hot') || lower.includes('best')) return 'blue'
  if (lower.includes('new')) return 'green'
  if (lower.includes('sale') || lower.includes('futures')) return 'orange'
  return 'blue'
}

export default function HomePage() {
  const t = useTranslations('home')
  const tc = useTranslations('common')
  const router = useRouter()
  const locale = useLocale()
  // faq
  const [openFaqId, setOpenFaqId] = useState<number | null>(null)
  const [calcMiners, setCalcMiners] = useState<{id: number; name: string; hashrate: string; power: string}[]>([])
  const [selectedMinerId, setSelectedMinerId] = useState<number>(0)
  const [deviceCount, setDeviceCount] = useState(1)
  const [calcResult, setCalcResult] = useState<{
    daily_profit_usd: number
    daily_total_income_usd: number
    daily_income_usd: number
    daily_income_doge_usd: number
    daily_elec_cost: number
    coin_price: number
    doge_price: number
  } | null>(null)
  const [calcLoading, setCalcLoading] = useState(false)

  // Static Output Analysis
  interface AnalysisData {
    miner_price: number
    total_income_coin: number
    total_income_usd: number
    daily_income_doge: number
    daily_income_doge_usd: number
    coin_price: number
    doge_price: number
    days: number
    miner_name: string
  }
  const [analysisData, setAnalysisData] = useState<AnalysisData | null>(null)
  const [ltcSlider, setLtcSlider] = useState(100)
  const [dogeSlider, setDogeSlider] = useState(0.18)

  const fetchAnalysis = async (minerId: number) => {
    try {
      const r = await profitabilityApi.estimate({ miner_id: minerId, quantity: 1, elec_price: 0.078 })
      const d = r.data?.data
      if (d) {
        setAnalysisData(d)
        setLtcSlider(d.coin_price || 100)
        setDogeSlider(d.doge_price || 0.18)
      }
    } catch { /* JSON parse error, use fallback */ }
  }

  useEffect(() => {
    siteConfigApi.get('homepage_analysis_miner_id')
      .then(async (res) => {
        const minerId = Number(res.data?.data?.value)
        if (minerId) {
          fetchAnalysis(minerId)
        } else {
          const miners = await profitabilityApi.getMiners()
          const list = miners.data?.data || []
          if (list.length > 0) fetchAnalysis(list[0].id)
        }
      })
      .catch(async () => {
        try {
          const miners = await profitabilityApi.getMiners()
          const list = miners.data?.data || []
          if (list.length > 0) fetchAnalysis(list[0].id)
        } catch { /* JSON parse error, use fallback */ }
      })
  }, [])

  const analysisLtcUSD = analysisData ? analysisData.total_income_coin * ltcSlider : 0
  const analysisTotalDoge = analysisData ? analysisData.daily_income_doge * analysisData.days : 0
  const analysisDogeUSD = analysisTotalDoge * dogeSlider
  const analysisTotalUSD = analysisLtcUSD + analysisDogeUSD
  const analysisMinerPrice = analysisData?.miner_price || 0
  const analysisRate = analysisMinerPrice > 0 ? (analysisTotalUSD / analysisMinerPrice * 100) : 0
  const analysisInputBarH = analysisMinerPrice > 0 && analysisTotalUSD > 0 ? Math.min(100, (analysisMinerPrice / Math.max(analysisMinerPrice, analysisTotalUSD)) * 100) : 50
  const analysisOutputBarH = analysisTotalUSD > 0 ? Math.min(100, (analysisTotalUSD / Math.max(analysisMinerPrice, analysisTotalUSD)) * 100) : 50

  useEffect(() => {
    profitabilityApi.getMiners()
      .then(async (res) => {
        const list = res.data?.data || []
        setCalcMiners(list)
        if (list.length > 0) {
          const firstId = list[0].id
          setSelectedMinerId(firstId)
          try {
            const r = await profitabilityApi.estimate({ miner_id: firstId, quantity: 1, elec_price: 0.078 })
            setCalcResult(r.data?.data || null)
          } catch { /* JSON parse error, use fallback */ }
        }
      })
      .catch(() => { /* miners list unavailable */ })
  }, [])

  // 首页推荐矿机
  const [featuredMiners, setFeaturedMiners] = useState<FeaturedMiner[]>([])
  const [rentals, setRentals] = useState<any[]>([])
  const [minersLoading, setMinersLoading] = useState(true)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  const fetchFeaturedMiners = useCallback(async () => {
    try {
      const [hostedRes, rentalRes] = await Promise.all([
        minerApi.listFeaturedHosted(),
        rentalApi.list().catch(() => ({ data: { data: [] } })),
      ])
      const items = hostedRes.data?.hosted_miners || []
      setFeaturedMiners(items)
      setRentals(rentalRes.data?.data || rentalRes.data || [])
    } catch (err) {
      console.error('Failed to fetch featured miners:', err)
    } finally {
      setMinersLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchFeaturedMiners()
  }, [fetchFeaturedMiners])

  // 添加到购物车
  const handleAddToCart = async (minerId: number) => {
    try {
      const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null
      if (!token) {
        router.push(`/${locale}/login`)
        return
      }
      await cartApi.add('hosted', minerId, 1)
      setAlertInfo({ title: '', message: t('addedToCart') })
    } catch (err: any) {
      console.error('Failed to add to cart:', err)
      if (err.response?.status === 401) {
        router.push(`/${locale}/login`)
      } else {
        setAlertInfo({ title: '', message: err.response?.data?.error || t('addToCartFailed') })
      }
    }
  }

  const faqItems = [
    { id: 1, question: t('faq1'), answer: t('answer1') },
    { id: 2, question: t('faq2'), answer: t('answer2') },
    { id: 3, question: t('faq3'), answer: t('answer3') },
  ]

  const handleCalculate = async () => {
    if (!selectedMinerId || calcLoading) return
    setCalcLoading(true)
    try {
      const res = await profitabilityApi.estimate({
        miner_id: selectedMinerId,
        quantity: deviceCount,
        elec_price: 0.078,
      })
      setCalcResult(res.data?.data || null)
    } catch {
      setCalcResult(null)
    } finally {
      setCalcLoading(false)
    }
  }

  return (
    <div className={styles.page}>
      {/* Hero Section */}
      <section className={styles.hero}>
        <div className={styles.heroBackground}>
          <div className={styles.heroGlow1} />
          <div className={styles.heroGlow2} />
          <div className={styles.heroGlow3} />
        </div>
        
        <div className={styles.heroContent}>
          <div className={styles.heroLeft}>
            <div className={styles.heroHeader}>
              <div className={styles.heroLogo}>
                <img 
                  src="/images/hero/hero-logo-3d.png" 
                  alt="ABCHash Logo" 
                  className={styles.heroLogoImage}
                />
                <img 
                  src="/images/hero/hero-logo.png" 
                  alt="ABCHash Logo" 
                  className={styles.heroLogo2Image}
                />
              </div>
              <h1 className={styles.heroTitle}>ABCHash</h1>
            </div>
            <div className={styles.heroSubtitle}>
              <div className={styles.heroSubtitleLine} />
              <div className={styles.heroSubtitleContent}>
                <p className={styles.heroTagline}>{t('heroTagline')}</p>
                <p className={styles.heroSlogan}>{t('heroSlogan')}</p>
              </div>
            </div>
            <div className={styles.heroButtons}>
              <Link className={styles.primaryButton} href={`/${locale}/miners`}>{t('contactUs')}</Link>
              <Link className={styles.secondaryButton} href={`/${locale}/miners`}>{t('moreInfo')}</Link>
            </div>
          </div>
          
        </div>
        
        <div className={styles.heroRight}>
          <div className={styles.heroImage}>
            <Image 
              src="/images/hero/hero-miner.png" 
              alt="ABCHash Miner" 
              fill
              className={styles.heroMinerImage}
              priority
            />
          </div>
        </div>
      </section>

      <div className={styles.divider}>
        {/* About Us Section */}
        <section className={styles.about}>
          <h2 className={styles.sectionTitle}>{t('aboutUs')}</h2>
          <div className={styles.aboutContainer}>
            <div className={styles.aboutContent}>
              <div className={styles.aboutLeft}>
                <div className={styles.aboutBg1}>
                  <Image 
                    src="/images/about/about-bg2.png" 
                    alt="About Background 2" 
                    fill
                    style={{ objectFit: 'contain' }}
                  />
                </div>
                <div className={styles.aboutCard}>
                  <div className={styles.mainFeatureCard}>
                    <h3>{t('oneClickMining')}</h3>
                    <p>{t('oneClickMiningDesc')}</p>
                  </div>
                  <div className={styles.subFeatureCard}>
                    <div className={styles.subFeatureInner}>
                      <h3>{t('transparentEarnings')}</h3>
                      <p>{t('transparentEarningsDesc')}</p>
                    </div>
                  </div>
                </div>
              </div>
              <div className={styles.aboutRight}>
                <div className={styles.aboutBg2}>
                  <Image 
                    src="/images/about/about-bg1.png" 
                    alt="About Background 1" 
                    fill
                    style={{ objectFit: 'contain' }}
                  />
                </div>
                <div className={styles.aboutFeatures}>
                  <h3>{t('whyabc')}</h3>
                  <p>{t('whyabcDesc')}</p>
                  <img src='/images/about/about-from.png' alt='ABCHash From' />
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Easy to Mining Section */}
        <section className={styles.mining}>
          <h2 className={styles.sectionTitle}>{t('easyToMine')}</h2>
          <div className={styles.miningContent}>
            <div className={styles.miningSteps}>
              <div className={styles.stepItem}>
                <div className={styles.stepTitle}>{t('step1')}</div>
                <div className={styles.stepDotContainer}>
                  <div className={styles.stepDot} />
                  <div className={styles.stepLine} />
                </div>
                <div className={styles.stepDesc}>{t('step1Desc')}</div>
              </div>
              <div className={styles.stepItem}>
                <div className={styles.stepTitle}>{t('step2')}</div>
                <div className={styles.stepDotContainer}>
                  <div className={styles.stepDot} />
                  <div className={styles.stepLine} />
                </div>
                <div className={styles.stepDesc}>{t('step2Desc')}</div>
              </div>
              <div className={styles.stepItem}>
                <div className={styles.stepTitle}>{t('step3')}</div>
                <div className={styles.stepDotContainer}>
                  <div className={styles.stepDot} />
                  <div className={styles.stepLine} />
                </div>
                <div className={styles.stepDesc}>{t('step3Desc')}</div>
              </div>
              <div className={`${styles.stepItem} ${styles.stepItemWithBg}`}>
                <div className={styles.stepTitle}>{t('step4')}</div>
                <div className={styles.stepDotContainer}>
                  <div className={styles.stepDot} />
                  <div className={styles.stepLine} />
                </div>
                <div className={styles.stepDesc}>
                  {t('step4Desc')}
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Calculator hidden
        <div className={styles.calculator}>
          <h3>{t('profitabilityCalculator')}</h3>
          <div className={styles.calcForm}>
            <div className={styles.calcField}>
              <label>{t('device')}</label>
              <select 
                value={selectedDevice} 
                onChange={(e) => setSelectedDevice(e.target.value)}
                className={styles.calcSelect}
              >
                <option value="VolcMiner D3">VolcMiner D3</option>
                <option value="VolcMiner D1 Hydro">VolcMiner D1 Hydro</option>
                <option value="VolcMiner D1 Mini Pro">VolcMiner D1 Mini Pro</option>
              </select>
            </div>
            <div className={styles.calcField}>
              <label>{t('numberOfDevices')}</label>
              <div className={styles.calcCounter}>
                <button onClick={() => setDeviceCount(Math.max(1, deviceCount - 1))}>-</button>
                <span>{deviceCount}</span>
                <button onClick={() => setDeviceCount(deviceCount + 1)}>+</button>
              </div>
            </div>
            <button className={styles.calcButton} onClick={handleCalculate}>
              {t('calculate')}
            </button>
          </div>
          <div className={styles.calcResult}>
            <span>{t('estimatedProfitability')}</span>
            <div className={styles.calcProfit}>¥ {calculatedProfit.toFixed(2)}</div>
          </div>
          <div className={styles.calcImage}>
            <Image 
              src="/images/calculator/calculator-decoration.png" 
              alt="Calculator" 
              width={200} 
              height={200}
              className={styles.calcDecorationImage}
            />
          </div>
        </div>
        */}

        {/* Home Miner Section */}
        <section className={styles.miners}>
          <h2 className={styles.sectionTitle}>{t('homeMiner')}</h2>
          <div className={styles.minersGrid}>
            {minersLoading ? (
              // 加载骨架屏
              [1, 2, 3].map((i) => (
                <div key={i} className={`${styles.minerCard} ${styles.minerCardSkeleton}`}>
                  <div className={styles.skeletonHeader} />
                  <div className={styles.skeletonSpecs} />
                  <div className={styles.skeletonImage} />
                  <div className={styles.skeletonPrice} />
                  <div className={styles.skeletonButton} />
                </div>
              ))
            ) : featuredMiners.length > 0 ? (
              featuredMiners.map((item) => {
                const miner = item.miner
                const image = getFirstImage(miner?.images)
                const badgeColor = getBadgeColor(item.badge)
                return (
                  <div key={item.id} className={styles.minerCard}>
                    <Link href={`/${locale}/miners/hosted/${item.slug}`} className={styles.minerCardLink}>
                      <div className={styles.minerCardHeader}>
                        <h3>{miner?.name || item.slug}</h3>
                      </div>
                      <div className={styles.minerSpecsRow}>
                        <div className={styles.specItem}>
                          <span className={styles.specValue}>{miner?.hashrate || '-'}</span>
                          <span className={styles.specLabel}>{t('hashrate')}</span>
                        </div>
                        <div className={styles.specItem}>
                          <span className={styles.specValue}>{miner?.power || '-'}</span>
                          <span className={styles.specLabel}>{t('power')}</span>
                        </div>
                        <div className={styles.specItem}>
                          <span className={styles.specValue}>{miner?.efficiency || '-'}</span>
                          <span className={styles.specLabel}>{t('powerEfficiency')}</span>
                        </div>
                      </div>
                      <div className={styles.minerMainContent}>
                        <div className={styles.minerImageWrapper}>
                          <Image
                            src={image}
                            alt={miner?.name || ''}
                            width={160}
                            height={160}
                            className={styles.minerProductImage}
                          />
                        </div>
                        <div className={styles.minerPriceInfo}>
                          <div className={styles.priceRow}>
                            <span className={styles.priceLabel}>{t('machinePrice')}</span>
                            <div className={styles.priceAmount}>
                              <span className={styles.currencySymbol}>$</span>
                              <span className={styles.amountText}>{item.price.toLocaleString()}</span>
                              <span className={styles.unitText}>{t('perUnit')}</span>
                            </div>
                          </div>
                          <div className={styles.priceRow}>
                            <span className={styles.priceLabel}>{t('hostingFeeLabel')}</span>
                            <div className={styles.hostingPrice}>
                              <span className={styles.hostingAmount}>${parseAmount(item.hosting_fee).toFixed(4)}/kwh</span>
                            </div>
                            <div className={styles.hostingDaily}>
                              ${parseAmount(item.hosting_daily).toFixed(4)}{t('perDay')}{t('perUnit')}
                            </div>
                          </div>
                        </div>
                      </div>
                    </Link>
                  </div>
                )
              })
            ) : (
              <div className={styles.emptyMiners}>{t('noMiners')}</div>
            )}
          </div>
        </section>

      {/* Static Output Analysis — hidden
      <section className={styles.analysis}>
        <h2 className={styles.sectionTitle}>{t('staticOutputAnalysis')}</h2>
        <div className={styles.analysisContent}>
          <div className={styles.analysisChart}>
            <div className={styles.chartHeader}>
              <span className={styles.chartLabel}>
                {t('staticOutputRate')}{' '}
                <strong>{analysisRate.toFixed(2)}%</strong>
              </span>
            </div>
            <div className={styles.chartBars}>
              <div className={styles.chartBar}>
                <div className={styles.barValue}>${analysisMinerPrice.toFixed(0)}</div>
                <div className={styles.barFill} style={{ height: `${analysisInputBarH}%` }} />
                <span>{t('input')}</span>
              </div>
              <div className={styles.chartBar}>
                <div className={styles.barValue}>
                  {analysisData ? analysisData.total_income_coin.toFixed(6) : '0'} LTC
                </div>
                <div className={styles.barSubValue}>
                  + {analysisTotalDoge.toFixed(2)} DOGE
                </div>
                <div className={styles.barFill} style={{ height: `${analysisOutputBarH}%` }} />
                <span>{t('periodicOutput')}</span>
                <div className={styles.barSubValue}>
                  {t('equivalent')} ${analysisTotalUSD.toFixed(2)}
                </div>
              </div>
            </div>
            <p className={styles.chartNote}>
              {t('chartNote', { ltcPrice: ltcSlider.toFixed(2), dogePrice: dogeSlider.toFixed(4) })}
            </p>
          </div>
          <div className={styles.analysisSliders}>
            <h3>{t('slideToAdjust')}</h3>
            <div className={styles.sliderGroup}>
              <div className={styles.sliderCoin}>
                <span className={styles.coinIcon}>LTC</span>
              </div>
              <div className={styles.sliderControl}>
                <span className={styles.sliderPrice}>${ltcSlider.toFixed(0)}</span>
                <input
                  type="range"
                  min="20"
                  max="500"
                  step="1"
                  value={ltcSlider}
                  onChange={(e) => setLtcSlider(Number(e.target.value))}
                  className={styles.rangeSlider}
                />
              </div>
            </div>
            <div className={styles.sliderGroup}>
              <div className={styles.sliderCoin}>
                <span className={styles.coinIcon}>DOGE</span>
              </div>
              <div className={styles.sliderControl}>
                <span className={styles.sliderPrice}>${dogeSlider.toFixed(3)}</span>
                <input
                  type="range"
                  min="0.01"
                  max="2"
                  step="0.01"
                  value={dogeSlider}
                  onChange={(e) => setDogeSlider(Number(e.target.value))}
                  className={styles.rangeSlider}
                />
              </div>
            </div>
          </div>
        </div>
      </section>
      */}

      {/* Trading Market — hidden
      <section className={styles.trading}>
        <h2 className={styles.sectionTitle}>{t('tradingMarketTitle')}</h2>
        <div className={styles.tradingContent}>
          <div className={styles.tradingIntro}>
            <div className={styles.tradingLogo}>
              <span>Trading Market</span>
              <div className={styles.tradingBrand}>
                <svg width="24" height="24" viewBox="0 0 32 32" fill="none">
                  <path d="M16 2L4 9V23L16 30L28 23V9L16 2Z" fill="url(#tradingLogoGradient)" />
                  <defs>
                    <linearGradient id="tradingLogoGradient" x1="4" y1="2" x2="28" y2="30">
                      <stop stopColor="#3B82F6" />
                      <stop offset="1" stopColor="#8B5CF6" />
                    </linearGradient>
                  </defs>
                </svg>
                <span>ABCHash</span>
              </div>
            </div>
            <p>{t('tradingMarketDesc')}</p>
          </div>
          <div className={styles.tradingGrid}>
            {tradingProducts.map((product) => (
              <div key={product.id} className={styles.tradingCard}>
                <div className={styles.tradingCardImage}>
                  <Image 
                    src={product.image} 
                    alt={product.name} 
                    width={150} 
                    height={150}
                    className={styles.tradingProductImage}
                  />
                </div>
                <div className={styles.tradingCardInfo}>
                  <h4>{product.name}</h4>
                  <div className={styles.tradingSpecs}>
                    <span>{t('hashrate')}: {product.hashrate}</span>
                    <span>{t('power')}: {product.power}</span>
                    <span>{product.coins.join(' ')}</span>
                  </div>
                  <div className={styles.tradingPrice}>
                    <span className={styles.priceLabel}>{t('price')}</span>
                    <span className={styles.priceValue}>${product.price.toLocaleString()}</span>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>
      */}

        {/* Rental Miner Section */}
        <section className={styles.miners}>
          <h2 className={styles.sectionTitle}>{t('rentalTitle')}</h2>
          <div className={styles.minersGrid}>
            {minersLoading ? (
              [1, 2, 3].map((i) => (
                <div key={i} className={`${styles.minerCard} ${styles.minerCardSkeleton}`}>
                  <div className={styles.skeletonHeader} />
                  <div className={styles.skeletonSpecs} />
                  <div className={styles.skeletonImage} />
                  <div className={styles.skeletonPrice} />
                  <div className={styles.skeletonButton} />
                </div>
              ))
            ) : rentals.length > 0 ? (
              rentals.map((rental: any) => {
                const miner = rental.miner
                const image = getFirstImage(miner?.images)
                const isPackage = rental.rental_type === 'package'
                return (
                  <div key={rental.id} className={styles.minerCard}>
                    <Link href={`/${locale}/miners/rental/${rental.slug}`} className={styles.minerCardLink}>
                      <div className={styles.minerCardHeader}>
                        <h3>{miner?.name || rental.slug}</h3>
                      </div>
                      <div className={styles.minerSpecsRow}>
                        <div className={styles.specItem}>
                          <span className={styles.specValue}>{miner?.hashrate || '-'}</span>
                          <span className={styles.specLabel}>{t('hashrate')}</span>
                        </div>
                        <div className={styles.specItem}>
                          <span className={styles.specValue}>{miner?.power || '-'}</span>
                          <span className={styles.specLabel}>{t('power')}</span>
                        </div>
                        <div className={styles.specItem}>
                          <span className={styles.specValue}>{isPackage ? t('package') : t('daily')}</span>
                          <span className={styles.specLabel}>{t('rentalType')}</span>
                        </div>
                      </div>
                      <div className={styles.minerMainContent}>
                        <div className={styles.minerImageWrapper}>
                          <Image
                            src={image}
                            alt={miner?.name || ''}
                            width={160}
                            height={160}
                            className={styles.minerProductImage}
                          />
                        </div>
                        <div className={styles.minerPriceInfo}>
                          <div className={styles.priceRow}>
                            <span className={styles.priceLabel}>{isPackage ? t('packagePrice') : t('totalRent')}</span>
                            <div className={styles.priceAmount}>
                              <span className={styles.currencySymbol}>$</span>
                              <span className={styles.amountText}>{isPackage ? (rental.price || 0).toLocaleString() : (rental.total_rent || 0).toLocaleString()}</span>
                              <span className={styles.unitText}>{t('rentalDays', { days: rental.days || 1 })}</span>
                            </div>
                          </div>
                          <div className={styles.priceRow}>
                            <span className={styles.priceLabel}>{t('hostingFeeLabel')}</span>
                            <div className={styles.hostingPrice}>
                              <span className={styles.hostingAmount}>${parseAmount(rental.hosting_fee).toFixed(4)}/kWh</span>
                            </div>
                            <div className={styles.hostingDaily}>
                              ${parseAmount(rental.hosting_daily).toFixed(4)}{t('perDay')}{t('perUnit')}
                            </div>
                          </div>
                        </div>
                      </div>
                    </Link>
                  </div>
                )
              })
            ) : (
              <div className={styles.emptyMiners}>{t('noRentals')}</div>
            )}
          </div>
          <div className={styles.allMinersWrap}>
            <Link href={`/${locale}/miners`} className={styles.allMinersButton}>
              {t('allMiners')}
              <svg
                className={styles.allMinersArrow}
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="3"
                strokeLinecap="round"
                strokeLinejoin="round"
              >
                <line x1="7" y1="17" x2="17" y2="7"></line>
                <polyline points="7 7 17 7 17 17"></polyline>
              </svg>
            </Link>
          </div>
        </section>

        {/* Mine Information */}
        <section id="news-section" className={styles.news}>
          <div className={styles.newsTabs}>
            <button className={styles.newsTabActive}>{t('mineInformation')}</button>
            {/*
            <span>/</span>
            <button className={styles.newsTab}>{t('news')}</button>
            */}
          </div>
          <div className={styles.newsGrid}>
            {newsItems.map((item) => (
              <div key={item.id} className={styles.newsCard}>
                <div className={styles.newsImage}>
                  <Image 
                    src={item.image} 
                    alt={item.title} 
                    width={301} 
                    height={198}
                    className={styles.newsCardImage}
                  />
                </div>
                <p>{item.title}</p>
              </div>
            ))}
          </div>
        </section>

        {/* Q&A Section */}
        <section className={styles.faq}>
          <h2 className={styles.sectionTitle}>{t('qna')}</h2>
          <div className={styles.faqList}>
            {faqItems.map((item) => {
              const isOpen = openFaqId === item.id;
              return (
                <div 
                  key={item.id} 
                  className={`${styles.faqItem} ${isOpen ? styles.faqItemOpen : ''}`}
                  onClick={() => setOpenFaqId(isOpen ? null : item.id)}
                >
                  <div className={styles.faqHeader}>
                    <div className={styles.faqQuestion}>{item.question}</div>
                    <span className={`${styles.faqArrow} ${isOpen ? styles.faqArrowOpen : ''}`}>▼</span>
                  </div>
                  <div className={styles.faqAnswerWrapper}>
                    <div className={styles.faqAnswer}>{item.answer}</div>
                  </div>
                </div>
              );
            })}
          </div>
        </section>
      </div>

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
