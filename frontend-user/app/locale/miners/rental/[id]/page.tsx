'use client'

import { useState, useEffect, useMemo, useCallback } from 'react'
import Image from 'next/image'
import { useParams } from 'next/navigation'
import { useRouter } from '@/i18n/navigation'
import { useLocale, useTranslations } from 'next-intl'
import { rentalApi } from '@/lib/api'
import { parseAmount } from '@/lib/format'
import { parseImages } from '@/lib/miner-utils'
import styles from './page.module.css'

// ===== Type Definitions =====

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

interface RentalDetail {
  id: number
  miner_id: number
  slug: string
  rental_type: string // "package" | "daily"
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
}

interface RentalData {
  rental: RentalDetail
  miner: MinerBase
}

export default function RentalMinerDetailPage() {
  const params = useParams()
  const router = useRouter()
  const locale = useLocale()
  const slug = params.id as string
  const tr = useTranslations('rental')
  const tc = useTranslations('common')

  const [data, setData] = useState<RentalData | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [currentImageIndex, setCurrentImageIndex] = useState(0)
  const [quantity, setQuantity] = useState(1)
  const [electricityDays, setElectricityDays] = useState(10)

  const fetchDetail = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await rentalApi.get(slug)
      setData(res.data)
    } catch (err: any) {
      console.error('Failed to fetch rental:', err)
      setError(err.response?.data?.error || tr('operationFailed'))
    } finally {
      setLoading(false)
    }
  }, [slug])

  useEffect(() => {
    fetchDetail()
  }, [fetchDetail])

  const images = useMemo(
    () => (data?.miner ? parseImages(data.miner.images) : ['/images/miners/miner-d1.png']),
    [data],
  )

  const electricityDayOptions = [10, 20, 30, 60, 90]

  // Image navigation
  const handlePrevImage = () => {
    setCurrentImageIndex((prev) => (prev === 0 ? images.length - 1 : prev - 1))
  }
  const handleNextImage = () => {
    setCurrentImageIndex((prev) => (prev === images.length - 1 ? 0 : prev + 1))
  }

  // Rent Now
  const handleRentNow = () => {
    const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null
    if (!token) {
      router.push(`/${locale}/login`)
      return
    }
    if (!data) return

    const rental = data.rental
    const isPackage = rental.rental_type === 'package'
    const elecDays = isPackage ? 0 : electricityDays

    const params = new URLSearchParams({
      slug: String(rental.slug),
      miner_id: String(rental.miner_id),
      quantity: String(quantity),
      electricity_days: String(elecDays),
      product_type: isPackage ? 'rental_package' : 'rental_daily',
      rental_miner_id: String(rental.id),
    })
    router.push(`/${locale}/checkout?${params.toString()}`)
  }

  // Cost breakdown
  const isPackage = data?.rental.rental_type === 'package'
  const hostingDaily = useMemo(
    () => (data ? parseAmount(data.rental.hosting_daily) : 0),
    [data],
  )
  const rentTotal = useMemo(
    () => (data ? (isPackage ? data.rental.price : data.rental.total_rent) * quantity : 0),
    [data, quantity, isPackage],
  )
  const electricitySubtotal = useMemo(
    () => isPackage ? 0 : hostingDaily * electricityDays * quantity,
    [hostingDaily, electricityDays, quantity, isPackage],
  )
  const grandTotal = useMemo(
    () => rentTotal + electricitySubtotal,
    [rentTotal, electricitySubtotal],
  )

  // Loading state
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

  // Error state
  if (error || !data) {
    return (
      <div className={styles.page}>
        <div className={styles.loadingContainer}>
          <p>{error || tr('notFound')}</p>
          <button className={styles.retryButton} onClick={fetchDetail}>
            {tr('retry')}
          </button>
        </div>
      </div>
    )
  }

  const { rental, miner } = data
  const isSoldOut = rental.status === 'sold_out'

  return (
    <div className={styles.page}>
      {/* Product Hero */}
      <div className={styles.productHero}>
        {/* Image Gallery */}
        <div className={styles.imageGallery}>
          <div className={styles.mainImage}>
            <button className={`${styles.navButton} ${styles.prev}`} onClick={handlePrevImage}>
              ‹
            </button>
            <Image
              src={images[currentImageIndex]}
              alt={miner?.name || ''}
              width={350}
              height={350}
              className={styles.mainImageInner}
            />
            <button className={`${styles.navButton} ${styles.next}`} onClick={handleNextImage}>
              ›
            </button>
          </div>
          <div className={styles.thumbnails}>
            {images.map((img, index) => (
              <button
                key={index}
                className={`${styles.thumbnail} ${index === currentImageIndex ? styles.active : ''}`}
                onClick={() => setCurrentImageIndex(index)}
              >
                <Image
                  src={img}
                  alt={`${miner?.name || ''} ${index + 1}`}
                  width={56}
                  height={56}
                  className={styles.thumbnailImage}
                />
              </button>
            ))}
          </div>
        </div>

        {/* Product Info */}
        <div className={styles.productInfo}>
          <div className={styles.productHeader}>
            <h1 className={styles.productName}>{miner?.name || rental.slug}</h1>
            {rental.badge && <span className={styles.productBadge}>{rental.badge}</span>}
          </div>

          {/* Price Card */}
          <div className={styles.priceCard}>
            {/* Rental Type Badge */}
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('rentalType')}</span>
              <span className={styles.rentalTypeBadge}>
                {isPackage ? tr('packageBadge') : tr('dailyBadge')}
              </span>
            </div>

            {/* Days */}
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('duration')}</span>
              <span className={styles.priceValue}>
                {tr('daysLabel', { days: rental.days })}
              </span>
            </div>

            {/* Quantity Selector */}
            <div className={styles.priceRow}>
              <span className={styles.priceLabel}>{tr('selectQuantity')}</span>
              <div className={styles.quantitySelector}>
                <button
                  className={styles.quantityButton}
                  onClick={() => setQuantity((prev) => Math.max(1, prev - 1))}
                  disabled={quantity <= 1}
                >
                  <svg width="14" height="2" viewBox="0 0 14 2" fill="none">
                    <rect width="14" height="2" rx="1" fill="#666" />
                  </svg>
                </button>
                <input
                  type="text"
                  className={styles.quantityInput}
                  value={quantity}
                  onChange={(e) => {
                    const val = parseInt(e.target.value, 10)
                    if (!isNaN(val) && val >= 1)
                      setQuantity(Math.min(rental.available_qty || 999, val))
                  }}
                />
                <button
                  className={styles.quantityButton}
                  onClick={() =>
                    setQuantity((prev) => Math.min(rental.available_qty || 999, prev + 1))
                  }
                  disabled={quantity >= (rental.available_qty || 999)}
                >
                  <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                    <rect x="0" y="6" width="14" height="2" rx="1" fill="#666" />
                    <rect x="6" y="0" width="2" height="14" rx="1" fill="#666" />
                  </svg>
                </button>
              </div>
              <span className={styles.priceHint}>
                {tr('availableQty', { qty: rental.available_qty })}
              </span>
            </div>

            {/* Package-specific pricing */}
            {isPackage && (
              <>
                <div className={styles.priceRow}>
                  <span className={styles.priceLabel}>{tr('packagePrice')}</span>
                  <span className={styles.priceHighlight}>
                    ${rental.price.toLocaleString('en-US', { minimumFractionDigits: 2 })}
                  </span>
                  <span className={styles.priceHint}>
                    × {quantity} = $
                    {(rental.price * quantity).toLocaleString('en-US', {
                      minimumFractionDigits: 2,
                    })}
                  </span>
                </div>
              </>
            )}

            {/* Daily-specific pricing */}
            {!isPackage && (
              <>
                <div className={styles.priceRow}>
                  <span className={styles.priceLabel}>{tr('totalRent')}</span>
                  <span className={styles.priceValue}>
                    ${rental.total_rent.toLocaleString('en-US', { minimumFractionDigits: 2 })}
                  </span>
                </div>
                <div className={styles.priceRow}>
                  <span className={styles.priceLabel}>{tr('elecPrice')}</span>
                  <span className={styles.priceValue}>
                    ${parseAmount(rental.hosting_fee).toFixed(4)}/kWh
                  </span>
                </div>
                <div className={styles.priceRow}>
                  <span className={styles.priceLabel}>{tr('dailyElecCost')}</span>
                  <span className={styles.priceValue}>
                    ${parseAmount(rental.hosting_daily)}{tc('perDay')}
                  </span>
                </div>

                <div className={styles.priceDivider} />

                {/* Electricity Days Selector */}
                <div className={styles.priceRow}>
                  <span className={styles.priceLabel}>{tr('initialElecDays')}</span>
                  <div className={styles.daySelector}>
                    {electricityDayOptions.map((days) => (
                      <button
                        key={days}
                        className={`${styles.dayOption} ${electricityDays === days ? styles.dayOptionActive : ''}`}
                        onClick={() => setElectricityDays(days)}
                      >
                        {days}
                        {tc('days')}
                      </button>
                    ))}
                  </div>
                </div>
              </>
            )}

            <div className={styles.priceDivider} />

            {/* Cost Breakdown (daily only) */}
            {!isPackage && (
              <>
                <div className={styles.priceRow}>
                  <span className={styles.priceLabel}>{tr('rentSubtotal')}</span>
                  <span className={styles.priceValue}>
                    ${rentTotal.toLocaleString('en-US', { minimumFractionDigits: 2 })}
                  </span>
                </div>
                <div className={styles.priceRow}>
                  <span className={styles.priceLabel}>{tr('elecPrepaidSubtotal')}</span>
                  <span className={styles.priceValue}>
                    ${electricitySubtotal.toLocaleString('en-US', { minimumFractionDigits: 2 })}
                  </span>
                  <span className={styles.priceHint}>
                    ${hostingDaily.toFixed(4)}
                    {tc('perDay')}
                    {tc('perUnit')} × {quantity}
                    {tc('units')} × {electricityDays}
                    {tc('days')}
                  </span>
                </div>

                <div className={styles.priceDivider} />

                <div className={styles.totalRow}>
                  <span className={styles.totalLabel}>{tr('grandTotal')}</span>
                  <span className={styles.totalPrice}>
                    ${grandTotal.toLocaleString('en-US', { minimumFractionDigits: 2 })}
                  </span>
                </div>
              </>
            )}

            {/* Action Buttons */}
            <div className={styles.actionButtons}>
              <button
                className={styles.buyNowButton}
                onClick={handleRentNow}
                disabled={isSoldOut}
              >
                {isSoldOut ? tr('soldOut') : tr('rentNow')}
              </button>
            </div>
          </div>

        </div>
      </div>

      {/* Miner Parameters */}
      <div className={styles.contentContainer}>
        <div className={styles.paramsSection}>
          <h2 className={styles.sectionTitle}>{tr('minerParameters')}</h2>
          <div className={styles.paramsGrid}>
            <div className={styles.paramCard}>
              <div className={styles.iconHashrate}></div>
              <div className={styles.paramIcon} style={{ position: 'relative', zIndex: 1 }}>
                <Image
                  src="/images/miners/hashrate-icon.png"
                  width={72}
                  height={47}
                  alt="Icon"
                />
              </div>
              <p className={styles.paramValue}>{miner?.hashrate || '-'}</p>
              <p className={styles.paramLabel}>{tr('hashrate')}</p>
            </div>
            <div className={styles.paramCard}>
              <div className={styles.iconPower}></div>
              <div className={styles.paramIcon} style={{ position: 'relative', zIndex: 1 }}>
                <Image
                  src="/images/miners/power-icon.png"
                  width={47}
                  height={47}
                  alt="Icon"
                />
              </div>
              <p className={styles.paramValue}>{miner?.power || '-'}</p>
              <p className={styles.paramLabel}>{tr('consumption')}</p>
            </div>
            <div className={styles.paramCard}>
              <div className={styles.iconPe}></div>
              <div className={styles.paramIcon} style={{ position: 'relative', zIndex: 1 }}>
                <Image
                  src="/images/miners/pe-icon.png"
                  width={36}
                  height={49}
                  alt="Icon"
                />
              </div>
              <p className={styles.paramValue}>{miner?.efficiency || '-'}</p>
              <p className={styles.paramLabel}>{tr('efficiency')}</p>
            </div>
            <div className={styles.paramCard}>
              <div className={styles.iconAlgo}></div>
              <div className={styles.paramIcon} style={{ position: 'relative', zIndex: 1 }}>
                <Image
                  src="/images/miners/algo-icon.png"
                  width={49}
                  height={49}
                  alt="Icon"
                />
              </div>
              <p className={styles.paramValue}>{miner?.algorithm || '-'}</p>
              <p className={styles.paramLabel}>{tr('algorithm')}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
