'use client'

import { useState, useEffect, useMemo, useCallback } from 'react'
import Image from 'next/image'
import { Link } from '@/i18n/navigation'
import { useRouter } from 'next/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { couponApi } from '@/lib/api'
import styles from './page.module.css'

type CouponStatus = 'available' | 'used' | 'expired'
type CouponType = 'computing' | 'service' | 'general'

interface CouponTemplate {
  id: number
  name: string
  code: string
  type: string
  amount: number
  min_spend: number
  scope: string
  product_type: string
  start_date: string
  end_date: string
  status: string
}

interface UserCouponItem {
  id: number
  user_id: number
  coupon_id: number
  order_id: number | null
  status: CouponStatus
  used_at: string | null
  expired_at: string
  created_at: string
  coupon: CouponTemplate | null
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}.${m}.${day}`
}

function getCouponAssets(type: string, status: CouponStatus) {
  if (status === 'expired' || status === 'used') {
    return { bg: '/images/profile/coupons/coupon-expired-bg.png', left: '/images/profile/coupons/coupon-expired-left.svg', btnClass: styles.couponUseBtnExpired, ruleClass: styles.couponRuleExpired }
  }
  if (type === 'service') {
    return { bg: '/images/profile/coupons/coupon-orange-bg.png', left: '/images/profile/coupons/coupon-orange-left.svg', btnClass: styles.couponUseBtnOrange, ruleClass: '' }
  }
  return { bg: '/images/profile/coupons/coupon-blue-bg.png', left: '/images/profile/coupons/coupon-blue-left.svg', btnClass: styles.couponUseBtnBlue, ruleClass: '' }
}

export default function CouponsPage() {
  const t = useTranslations('coupon')
  const locale = useLocale()
  const router = useRouter()
  const [activeStatus, setActiveStatus] = useState<CouponStatus>('available')
  const [activeCategory, setActiveCategory] = useState('all')
  const [coupons, setCoupons] = useState<UserCouponItem[]>([])
  const [statusCounts, setStatusCounts] = useState({ available: 0, used: 0, expired: 0 })
  const [loading, setLoading] = useState(true)

  const fetchCounts = useCallback(async () => {
    try {
      const res = await couponApi.count()
      setStatusCounts({
        available: res.data.available || 0,
        used: res.data.used || 0,
        expired: res.data.expired || 0,
      })
    } catch { /* ignore */ }
  }, [])

  const fetchCoupons = useCallback(async (status: CouponStatus) => {
    setLoading(true)
    try {
      const res = await couponApi.list({ status })
      setCoupons(res.data.data || [])
    } catch {
      setCoupons([])
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchCounts()
  }, [fetchCounts])

  useEffect(() => {
    fetchCoupons(activeStatus)
  }, [activeStatus, fetchCoupons])

  const filteredCoupons = useMemo(() => {
    if (activeCategory === 'all') return coupons
    return coupons.filter((c) => c.coupon?.type === activeCategory)
  }, [coupons, activeCategory])

  const statusTabs = [
    { key: 'available' as CouponStatus, label: t('available') },
    { key: 'used' as CouponStatus, label: t('used') },
    { key: 'expired' as CouponStatus, label: t('expired') },
  ]

  const categoryFilters = [
    { key: 'all', label: t('all') },
    { key: 'computing', label: t('computingCoupon') },
    { key: 'service', label: t('serviceCoupon') },
  ]

  const getCouponName = (type: string) => {
    if (type === 'computing') return t('computingCoupon')
    if (type === 'service') return t('serviceCoupon')
    return t('computingCoupon')
  }

  const handleUseNow = () => {
    router.push(`/${locale}/cart`)
  }

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>
          {t('breadcrumbMy')}
        </Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbCurrent')}</span>
      </div>

      <div className={styles.statusTabs}>
        {statusTabs.map((tab, index) => (
          <span key={tab.key}>
            <button
              className={`${styles.statusTab} ${activeStatus === tab.key ? styles.statusTabActive : styles.statusTabInactive}`}
              onClick={() => setActiveStatus(tab.key)}
            >
              {tab.label}（{statusCounts[tab.key]}）
            </button>
            {index < statusTabs.length - 1 && (
              <span className={styles.statusSeparator}>｜</span>
            )}
          </span>
        ))}
      </div>

      <div className={styles.categoryFilter}>
        {categoryFilters.map((filter) => (
          <button
            key={filter.key}
            className={`${styles.categoryBtn} ${activeCategory === filter.key ? styles.categoryBtnActive : styles.categoryBtnInactive}`}
            onClick={() => setActiveCategory(filter.key)}
          >
            {filter.label}
          </button>
        ))}
      </div>

      <div className={styles.mainCard}>
        <Image src="/images/profile/coupons/gift-illustration.png" alt="" className={styles.giftIllustration} width={298} height={298} />

        {loading ? (
          <div className={styles.emptyState}>{t('noCoupons')}</div>
        ) : filteredCoupons.length > 0 ? (
          <div className={styles.couponGrid}>
            {filteredCoupons.map((item) => {
              const cp = item.coupon
              if (!cp) return null
              const couponType = cp.type as CouponType
              const assets = getCouponAssets(couponType, item.status)
              return (
                <div key={item.id} className={styles.couponCard}>
                  <img src={assets.bg} alt="" className={`${styles.couponBg} ${item.status !== 'available' ? styles.couponBgExpired : ''}`} />
                  {/* <img src={assets.left} alt="" className={styles.couponLeft} />*/}

                  <div className={styles.couponContent}>
                    <div className={styles.couponAmountSection}>
                      <div className={styles.couponAmount}>
                        <span className={styles.couponCurrency}>$</span>
                        <span className={styles.couponValue}>{cp.amount}</span>
                      </div>
                      <span className={styles.couponMinAmount}>
                        {t('minSpend', { amount: cp.min_spend })}
                      </span>
                    </div>

                    <div className={styles.couponDetails}>
                      <span className={styles.couponWatermark}>COUPON</span>
                      <div className={styles.couponDetailsInner}>
                        <h4 className={styles.couponName}>{getCouponName(couponType)}</h4>
                        <p className={styles.couponScope}>{t('scope')}{cp.scope || ''}</p>
                        <p className={styles.couponDate}>{formatDate(cp.start_date)}-{formatDate(cp.end_date)}</p>
                        <div className={styles.couponFooter}>
                          <button className={`${styles.couponRule} ${assets.ruleClass}`}>
                            {t('rules')}
                            <svg className={styles.couponRuleIcon} viewBox="0 0 11 11" fill="none" xmlns="http://www.w3.org/2000/svg">
                              <circle cx="5.5" cy="5.5" r="5" stroke="currentColor" strokeWidth="1"/>
                              <path d="M5.5 4.5V8" stroke="currentColor" strokeWidth="1" strokeLinecap="round"/>
                              <circle cx="5.5" cy="3" r="0.6" fill="currentColor"/>
                            </svg>
                          </button>
                          {item.status === 'available' ? (
                            <button className={`${styles.couponUseBtn} ${assets.btnClass}`} onClick={handleUseNow}>{t('useNow')}</button>
                          ) : item.status === 'expired' ? (
                            <button className={`${styles.couponUseBtn} ${styles.couponUseBtnExpired}`} disabled>{t('expired')}</button>
                          ) : (
                            <button className={`${styles.couponUseBtn} ${styles.couponUseBtnExpired}`} disabled>{t('used')}</button>
                          )}
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              )
            })}
          </div>
        ) : (
          <div className={styles.emptyState}>
            <img src='/images/profile/coupons/no-coupon.png' />
            {t('noCoupons')}
          </div>
        )}
      </div>
    </div>
  )
}
