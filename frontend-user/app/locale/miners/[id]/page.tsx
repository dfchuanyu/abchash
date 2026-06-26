'use client'

import { useState, useEffect, useMemo, useCallback } from 'react'
import Image from 'next/image'
import { useParams } from 'next/navigation'
import { useRouter } from '@/i18n/navigation'
import { useLocale, useTranslations } from 'next-intl'
import { minerApi, cartApi } from '@/lib/api'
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

interface DirectMinerDetail {
  id: number
  miner_id: number
  slug: string
  badge: string
  status: string
  price: number
  original_price: number
  price_unit: string
  price_per_g: string
  batch_total: number
  available_qty: number
  specification: string
  shipping_date: string
  payment_methods: string
  miner: MinerBase
}

// ===== 工具函数 =====

function parseJsonArray(jsonStr: string): string[] {
  if (!jsonStr) return []
  try {
    const arr = JSON.parse(jsonStr)
    if (Array.isArray(arr)) return arr
  } catch { /* ignore */ }
  return []
}

function parseImages(imagesJson: string): string[] {
  const arr = parseJsonArray(imagesJson)
  return arr.length > 0 ? arr : ['/images/miners/miner-d1.png']
}

export default function MinerDetailPage() {
  const tr = useTranslations('direct')
  const tc = useTranslations('common')
  const params = useParams()
  const router = useRouter()
  const locale = useLocale()
  const slug = params.id as string

  const [detail, setDetail] = useState<DirectMinerDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [currentImageIndex, setCurrentImageIndex] = useState(0)
  const [quantity, setQuantity] = useState(1)
  const [activeTab, setActiveTab] = useState('product-glance')
  const [addingToCart, setAddingToCart] = useState(false)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  const fetchDetail = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await minerApi.getDirect(slug)
      setDetail(res.data.direct_miner)
    } catch (err: any) {
      console.error('Failed to fetch direct miner:', err)
      setError(err.response?.data?.error || tr('loadDetailFailed'))
    } finally {
      setLoading(false)
    }
  }, [slug, tr])

  useEffect(() => {
    fetchDetail()
  }, [fetchDetail])

  // 解析数据
  const miner = detail?.miner
  const images = useMemo(() => miner ? parseImages(miner.images) : ['/images/miners/miner-d1.png'], [miner])
  const paymentMethods = useMemo(() => detail ? parseJsonArray(detail.payment_methods) : [], [detail])
  const notes = useMemo(() => miner ? parseJsonArray(miner.notes) : [], [miner])
  const purchaseGuide = useMemo(() => miner ? parseJsonArray(miner.purchase_guide) : [], [miner])
  const shippingDetails = useMemo(() => miner ? parseJsonArray(miner.shipping_details) : [], [miner])
  const warranty = useMemo(() => miner ? parseJsonArray(miner.warranty) : [], [miner])

  const handleTabClick = (tabId: string) => {
    setActiveTab(tabId)
    const element = document.getElementById(tabId)
    if (element) {
      element.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  }

  const handlePrevImage = () => {
    setCurrentImageIndex((prev) => (prev === 0 ? images.length - 1 : prev - 1))
  }

  const handleNextImage = () => {
    setCurrentImageIndex((prev) => (prev === images.length - 1 ? 0 : prev + 1))
  }

  const maxQty = detail?.available_qty || 999
  const handleQuantityChange = (delta: number) => {
    setQuantity((prev) => Math.max(1, Math.min(maxQty, prev + delta)))
  }

  // 加入购物车
  const handleAddToCart = async () => {
    const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null
    if (!token) {
      router.push(`/${locale}/login`)
      return
    }
    if (!detail) return
    setAddingToCart(true)
    try {
      await cartApi.add('direct', detail.id, quantity)
      setAlertInfo({ title: tr('alert'), message: tr('addToCart') })
    } catch (err: any) {
      setAlertInfo({ title: tr('alert'), message: err.response?.data?.error || tr('addToCartFailed') })
    } finally {
      setAddingToCart(false)
    }
  }

  // 立即购买
  const handleBuyNow = async () => {
    const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null
    if (!token) {
      router.push(`/${locale}/login`)
      return
    }
    if (!detail) return
    setAddingToCart(true)
    try {
      await cartApi.add('direct', detail.id, quantity)
      router.push(`/${locale}/cart`)
    } catch (err: any) {
      setAlertInfo({ title: tr('alert'), message: err.response?.data?.error || tr('operationFailed') })
    } finally {
      setAddingToCart(false)
    }
  }

  const tabs = [
    { id: 'product-glance', label: tr('productGlance') },
    { id: 'detailed-characteristics', label: tr('detailedCharacteristics') },
    { id: 'hardware-configuration', label: tr('hardwareConfiguration') },
    { id: 'note', label: tr('note') },
    { id: 'purchasing-guidelines', label: tr('purchasingGuidelines') },
    { id: 'shipping-details', label: tr('shippingDetails') },
    { id: 'warranty', label: tr('warranty') },
  ]

  // 加载状态
  if (loading) {
    return (
      <div className={styles.page}>
        <div className={styles.loadingContainer}>
          <div className={styles.loadingSpinner} />
          <p>{tc('loading')}</p>
        </div>
      </div>
    )
  }

  // 错误状态
  if (error || !detail) {
    return (
      <div className={styles.page}>
        <div className={styles.loadingContainer}>
          <p>{error || tc('minerNotFound')}</p>
          <button className={styles.retryButton} onClick={fetchDetail}>{tc('retry')}</button>
        </div>
      </div>
    )
  }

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
              width={310}
              height={310}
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
                <Image src={img} alt={`${miner?.name || ''} ${index + 1}`} width={48} height={48} className={styles.thumbnailImage} />
              </button>
            ))}
          </div>
        </div>

        {/* Product Info */}
        <div className={styles.productInfo}>
          {detail.badge && <span className={styles.productBadge}>{detail.badge}</span>}
          <h1 className={styles.productName}>{miner?.name || detail.slug}</h1>

          <div className={styles.priceRow}>
            <span className={styles.currentPrice}>${detail.price.toLocaleString('en-US', { minimumFractionDigits: 2 })}</span>
            {detail.original_price > 0 && detail.original_price !== detail.price && (
              <span className={styles.originalPrice}>${detail.original_price.toLocaleString('en-US', { minimumFractionDigits: 2 })}</span>
            )}
          </div>

          <div className={styles.specsTable}>
            <div className={styles.specRow}>
              <span className={styles.specLabel}>{tr('function')}</span>
              <span className={styles.specValue}>{miner?.function_desc || '-'}</span>
            </div>
            <div className={styles.specRow}>
              <span className={styles.specLabel}>{tr('specifications')}</span>
              <span className={styles.specValue}>{detail.specification || miner?.hashrate_detail || '-'}</span>
            </div>
            <div className={styles.specRow}>
              <span className={styles.specLabel}>{tr('paymentMethod')}</span>
              <span className={styles.specValue}>
                {paymentMethods.length > 0
                  ? paymentMethods.map((method, i) => (
                      <span key={i} className={styles.specHighlight}>
                        {method}{i < paymentMethods.length - 1 ? '  ' : ''}
                      </span>
                    ))
                  : '-'}
              </span>
            </div>
            <div className={styles.specRow}>
              <span className={styles.specLabel}>{tr('coolingMethod')}</span>
              <span className={styles.specValue}>{miner?.cooling_method || '-'}</span>
            </div>
            <div className={styles.specRow}>
              <span className={styles.specLabel}>{tr('netWeight')}</span>
              <span className={styles.specValue}>{miner?.net_weight || '-'}</span>
            </div>
            <div className={styles.specRow}>
              <span className={styles.specLabel}>{tr('grossWeight')}</span>
              <span className={styles.specValue}>{miner?.gross_weight || '-'}</span>
            </div>
            <div className={styles.specRow}>
              <span className={styles.specLabel}>{tr('shippingDate')}</span>
              <span className={`${styles.specValue} ${styles.specHighlight}`}>{detail.shipping_date || '-'}</span>
            </div>
          </div>

          <div className={styles.quantityRow}>
            <div className={styles.quantitySelector}>
              <button className={styles.quantityButton} onClick={() => handleQuantityChange(-1)} disabled={quantity <= 1}>−</button>
              <input
                type="text"
                className={styles.quantityInput}
                value={quantity}
                onChange={(e) => {
                  const val = parseInt(e.target.value, 10)
                  if (!isNaN(val) && val >= 1) setQuantity(Math.min(maxQty, val))
                }}
              />
              <button className={styles.quantityButton} onClick={() => handleQuantityChange(1)} disabled={quantity >= maxQty}>+</button>
            </div>
            <div className={styles.actionButtons}>
              <button className={styles.addToCartButton} onClick={handleAddToCart} disabled={isSoldOut || addingToCart}>
                {addingToCart ? tr('processing') : tr('addCart')}
              </button>
              <button className={styles.buyNowButton} onClick={handleBuyNow} disabled={isSoldOut || addingToCart}>
                {isSoldOut ? tr('soldOut') : tr('buyNow')}
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Tabs */}
      <div className={styles.tabsContainer}>
        <div className={styles.tabs}>
          {tabs.map((tab) => (
            <button
              key={tab.id}
              className={`${styles.tab} ${activeTab === tab.id ? styles.active : ''}`}
              onClick={() => handleTabClick(tab.id)}
            >
              {tab.label}
            </button>
          ))}
        </div>

        {/* Product Glance */}
        <div id="product-glance" className={styles.contentSection}>
          <h2 className={styles.sectionTitle}>{tr('productGlance')}</h2>
          <div className={styles.glanceCard}>
            <div className={styles.glanceGrid}>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.model || '-'}</p>
                <p className={styles.glanceLabel}>{tr('model')}</p>
              </div>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue} style={{ fontSize: '16px' }}>{miner?.algorithm_detail || miner?.algorithm || '-'}</p>
                <p className={styles.glanceLabel}>{tr('algorithm')}</p>
              </div>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.hashrate_detail || miner?.hashrate || '-'}</p>
                <p className={styles.glanceLabel}>{tr('hashrate')}</p>
              </div>
            </div>
            <div className={styles.glanceGrid} style={{ marginTop: '24px' }}>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.power_detail || miner?.power || '-'}</p>
                <p className={styles.glanceLabel}>{tr('power')}</p>
              </div>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.efficiency_detail || miner?.efficiency || '-'}</p>
                <p className={styles.glanceLabel}>{tr('efficiency')}</p>
              </div>
            </div>
          </div>
        </div>

        {/* Detailed Characteristics */}
        <div id="detailed-characteristics" className={styles.contentSection}>
          <h2 className={styles.sectionTitle}>{tr('detailedCharacteristics')}</h2>
          <div className={styles.characteristicsCard}>
            <div className={styles.characteristicsGrid}>
              <div className={styles.characteristicItem}>
                <p className={styles.characteristicValue}>{miner?.power_supply || '-'}</p>
                <p className={styles.characteristicLabel}>{tr('powerSupply')}</p>
              </div>
              <div className={styles.characteristicItem}>
                <p className={styles.characteristicValue}>{miner?.voltage || '-'}</p>
                <p className={styles.characteristicLabel}>{tr('inputVoltage')}</p>
              </div>
              <div className={styles.characteristicItem}>
                <p className={styles.characteristicValue}>{miner?.frequency || '-'}</p>
                <p className={styles.characteristicLabel}>{tr('inputFrequencyRange')}</p>
              </div>
              <div className={styles.characteristicItem}>
                <p className={styles.characteristicValue}>{miner?.amperage || '-'}</p>
                <p className={styles.characteristicLabel}>{tr('totalAmp')}</p>
              </div>
            </div>
          </div>
        </div>

        {/* Hardware Configuration */}
        <div id="hardware-configuration" className={styles.contentSection}>
          <h2 className={styles.sectionTitle}>{tr('hardwareConfiguration')}</h2>
          <div className={styles.glanceCard}>
            <div className={styles.glanceGrid}>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.ethernet || '-'}</p>
                <p className={styles.glanceLabel}>{tr('networkConnectionMode')}</p>
              </div>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.dimensions || '-'}</p>
                <p className={styles.glanceLabel}>{tr('panelDimensions')}</p>
              </div>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.package_dimensions || '-'}</p>
                <p className={styles.glanceLabel}>{tr('panelDimensionsWithPackage')}</p>
              </div>
            </div>
            <div className={styles.glanceGrid} style={{ marginTop: '24px' }}>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.net_weight || '-'}</p>
                <p className={styles.glanceLabel}>{tr('netWeight')}</p>
              </div>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.gross_weight || '-'}</p>
                <p className={styles.glanceLabel}>{tr('grossWeight')}</p>
              </div>
              <div className={styles.glanceItem}>
                <p className={styles.glanceValue}>{miner?.noise_level || '-'}</p>
                <p className={styles.glanceLabel}>{tr('noiseLevel')}</p>
              </div>
            </div>
          </div>
        </div>  

        {/* NOTE */}
        {notes.length > 0 && (
          <div id="note" className={styles.contentSection}>
            <h2 className={styles.sectionTitle}>NOTE</h2>
            <div className={styles.noteCard}>
              <ul className={styles.noteList}>
                {notes.map((note, index) => (
                  <li key={index} className={styles.noteItem}>{note}</li>
                ))}
              </ul>
            </div>
          </div>
        )}

        {/* Purchasing Guidelines */}
        {purchaseGuide.length > 0 && (
          <div id="purchasing-guidelines" className={styles.contentSection}>
            <h2 className={styles.sectionTitle}>Purchasing Guidelines</h2>
            <div className={styles.guidelinesCard}>
              <ul className={styles.guidelinesList}>
                {purchaseGuide.map((item, index) => (
                  <li key={index} className={styles.guidelineItem}>{item}</li>
                ))}
              </ul>
            </div>
          </div>
        )}

        {/* Shipping Details */}
        {shippingDetails.length > 0 && (
          <div id="shipping-details" className={styles.contentSection}>
            <h2 className={styles.sectionTitle}>Shipping Details</h2>
            <div className={styles.guidelinesCard}>
              <ul className={styles.guidelinesList}>
                {shippingDetails.map((item, index) => (
                  <li key={index} className={styles.guidelineItem}>{item}</li>
                ))}
              </ul>
            </div>
          </div>
        )}

        {/* Warranty */}
        {warranty.length > 0 && (
          <div id="warranty" className={styles.contentSection}>
            <h2 className={styles.sectionTitle}>Warranty</h2>
            <div className={styles.guidelinesCard}>
              <ul className={styles.guidelinesList}>
                {warranty.map((item, index) => (
                  <li key={index} className={styles.guidelineItem}>{item}</li>
                ))}
              </ul>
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
