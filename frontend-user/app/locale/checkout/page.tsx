'use client'

import { useState, useEffect, useMemo, Suspense } from 'react'
import { useRouter, useSearchParams } from 'next/navigation'
import { useLocale } from 'next-intl'
import { useTranslations } from 'next-intl'
import { minerApi, rentalApi, paymentApi, orderApi, couponApi } from '@/lib/api'
import { parseAmount } from '@/lib/format'
import { QRCodeSVG } from 'qrcode.react'
import styles from './page.module.css'

interface HostedMinerBrief {
  id: number
  slug: string
  price: number
  hosting_fee: string
  hosting_daily: string
  location: string
  status: string
  unit_price: string
  images?: string
  miner?: { name: string; images: string; hashrate: string; power: string; efficiency: string }
}

interface PaymentMethodOption {
  code: string
  name: string
  enabled: boolean
  exchange_rate: number
  networks: string[]
}

function CheckoutContent() {
  const searchParams = useSearchParams()
  const router = useRouter()
  const locale = useLocale()
  const tr = useTranslations('hosted')
  const tRental = useTranslations('rental')
  const tc = useTranslations('common')

  const productType = searchParams.get('product_type') || ''
  const isRental = productType === 'rental_package' || productType === 'rental_daily'
  const isRentalPackage = productType === 'rental_package'
  const minerId = Number(searchParams.get('miner_id')) || 0
  const rentalMinerId = Number(searchParams.get('rental_miner_id')) || 0
  const rentalSlug = searchParams.get('slug') || ''
  const initialQty = Number(searchParams.get('quantity')) || 1
  const initialDays = Number(searchParams.get('electricity_days')) || 10

  const [miner, setMiner] = useState<HostedMinerBrief | null>(null)
  const [rentalData, setRentalData] = useState<{ rental: any; miner: any } | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [quantity] = useState(Math.max(1, initialQty))
  const [electricityDays, setElectricityDays] = useState(Math.max(10, initialDays))
  const [paymentMethods, setPaymentMethods] = useState<PaymentMethodOption[]>([])
  const [selectedMethod, setSelectedMethod] = useState('USDT')
  const [selectedNetwork, setSelectedNetwork] = useState('Tron (TRC20)')
  const [submitting, setSubmitting] = useState(false)
  const [coupons, setCoupons] = useState<any[]>([])
  const [selectedCouponId, setSelectedCouponId] = useState<number | null>(null)
  const [discountAmount, setDiscountAmount] = useState(0)

  const [paymentInfo, setPaymentInfo] = useState<{
    payment_no: string
    wallet_address: string
    currency: string
    network: string
    amount_usd: number
    crypto_amount: string
    exchange_rate: number
    expired_at: string
  } | null>(null)
  const [paymentError, setPaymentError] = useState<string | null>(null)

  const electricityDayOptions = [10, 20, 30, 60, 90]

  useEffect(() => {
    setLoading(true)
    if (isRental) {
      if (!rentalSlug) { setError('Invalid rental product'); setLoading(false); return }
      rentalApi.get(rentalSlug)
        .then(res => {
          const d = res.data
          if (d.rental) setRentalData(d)
          else setError('Rental product not found')
        })
        .catch(() => setError('Failed to load rental'))
        .finally(() => setLoading(false))
    } else {
      if (!minerId) { setError('Invalid miner'); setLoading(false); return }
      minerApi.getHosted(minerId)
        .then(res => {
          const data = res.data
          if (data.hosted_miner) setMiner(data.hosted_miner)
          else setError('Miner not found')
        })
        .catch(() => setError('Failed to load miner'))
        .finally(() => setLoading(false))
    }
  }, [minerId, isRental, rentalSlug])

  useEffect(() => {
    paymentApi.getMethods()
      .then(res => {
        const methods = res.data?.data || res.data || []
        setPaymentMethods(Array.isArray(methods) ? methods : [])
      })
      .catch(() => {})
  }, [])

  useEffect(() => {
    const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null
    if (!token) return
    couponApi.list({ status: 'available' })
      .then(res => {
        let list = res.data?.data || res.data || []
        if (!Array.isArray(list)) list = []
        // Filter out coupons with deleted templates
        list = list.filter((uc: any) => uc.coupon != null)
        // Filter by coupon type: hosted/rental checkout only supports computing & general
        list = list.filter((uc: any) => {
          const t = uc.coupon?.type
          return t === 'general' || t === 'computing'
        })
        setCoupons(list)
      })
      .catch(() => {})
  }, [])

  const hostingDaily = useMemo(() => {
    if (rentalData) return parseAmount(rentalData.rental.hosting_daily)
    return miner ? parseAmount(miner.hosting_daily) : 0
  }, [miner, rentalData])
  const machineTotal = useMemo(() => {
    if (rentalData) return isRentalPackage ? (rentalData.rental.price || 0) * quantity : (rentalData.rental.total_rent || 0) * quantity
    return (miner?.price || 0) * quantity
  }, [miner, rentalData, quantity, isRentalPackage])
  const electricityTotal = isRentalPackage ? 0 : useMemo(() => hostingDaily * electricityDays * quantity, [hostingDaily, electricityDays, quantity])
  const subtotal = machineTotal + electricityTotal
  const grandTotal = Math.max(0, subtotal - discountAmount)

  const validCoupons = useMemo(() => {
    return coupons.filter((uc: any) => {
      const minSpend = uc.coupon?.min_spend || 0
      return minSpend <= 0 || subtotal >= minSpend
    })
  }, [coupons, subtotal])

  const invalidCoupons = useMemo(() => {
    return coupons.filter((uc: any) => {
      const minSpend = uc.coupon?.min_spend || 0
      return minSpend > 0 && subtotal < minSpend
    })
  }, [coupons, subtotal])

  const handleConfirm = async () => {
    if (!miner && !rentalData) return
    setSubmitting(true)
    setPaymentError(null)

    try {
      const orderPayload = isRental ? {
        hosted_miner_id: 0,
        quantity,
        electricity_days: electricityDays,
        payment_method: selectedMethod,
        payment_network: selectedNetwork,
        product_type: productType,
        rental_miner_id: rentalMinerId,
        coupon_id: selectedCouponId,
      } : {
        hosted_miner_id: miner!.id,
        quantity,
        electricity_days: electricityDays,
        payment_method: selectedMethod,
        payment_network: selectedNetwork,
        coupon_id: selectedCouponId,
      }
      const orderRes = await orderApi.createDirect(orderPayload)
      const order = (orderRes.data as any).data
      if (!order?.id) throw new Error('Failed to create order')

      const payRes = await orderApi.pay(order.id, {
        payment_method: selectedMethod,
        payment_network: selectedNetwork,
      })
      const info = (payRes.data as any).data
      if (info?.wallet_address) {
        setPaymentInfo(info)
      } else {
        router.push(`/${locale}/profile/orders/${order.order_no || order.id}`)
      }
    } catch (err: any) {
      setPaymentError(err.response?.data?.error || err.message || 'Operation failed')
    } finally {
      setSubmitting(false)
    }
  }

  const formatUSD = (v: number) => v.toLocaleString('en-US', { minimumFractionDigits: 2 })

  if (loading) {
    return <div className={styles.page}><div className={styles.loading}>{tc('loading')}</div></div>
  }

  if (error || (!miner && !rentalData)) {
    return <div className={styles.page}><div className={styles.error}>{error || 'Not found'}</div></div>
  }

  if (paymentInfo) {
    return (
      <div className={styles.page}>
        <div className={styles.paymentCard}>
          <h2 className={styles.paymentTitle}>{isRental ? tRental('buyNow') : tr('buyNow')}</h2>
          <div className={styles.paymentAmount}>${formatUSD(paymentInfo.amount_usd)}</div>
          <div className={styles.paymentMethod}>
            {paymentInfo.currency} ({paymentInfo.network})
          </div>

          <div className={styles.qrBox}>
            <QRCodeSVG
              value={paymentInfo.wallet_address}
              size={200}
              bgColor="#ffffff"
              fgColor="#000000"
              level="M"
            />
          </div>

          <div className={styles.addressRow}>
            <span className={styles.addressLabel}>Address</span>
            <code className={styles.addressValue}>{paymentInfo.wallet_address}</code>
            <button
              className={styles.copyBtn}
              onClick={() => navigator.clipboard.writeText(paymentInfo.wallet_address)}
            >
              Copy
            </button>
          </div>

          <div className={styles.paymentDetails}>
            <div className={styles.paymentDetailRow}>
              <span>Amount ({paymentInfo.currency})</span>
              <span>{paymentInfo.crypto_amount} {paymentInfo.currency}</span>
            </div>
            <div className={styles.paymentDetailRow}>
              <span>Exchange Rate</span>
              <span>1 {paymentInfo.currency} = ${paymentInfo.exchange_rate?.toFixed(2) || '-'}</span>
            </div>
            <div className={styles.paymentDetailRow}>
              <span>Expires</span>
              <span>{paymentInfo.expired_at ? new Date(paymentInfo.expired_at).toLocaleString() : '-'}</span>
            </div>
          </div>

          <button className={styles.backBtn} onClick={() => setPaymentInfo(null)}>
            ← Back
          </button>
        </div>
      </div>
    )
  }

  return (
    <div className={styles.page}>
      <div className={styles.checkoutCard}>
        <h2 className={styles.title}>{isRental ? tRental('buyNow') : tr('buyNow')}</h2>

        {/* Miner / Rental Summary */}
        <div className={styles.section}>
          <h3 className={styles.sectionTitle}>{isRental ? tRental('productDescription') : tr('productDescription')}</h3>
          <div className={styles.minerRow}>
            <span className={styles.minerName}>
              {isRental ? rentalData?.miner?.name || rentalSlug : miner?.miner?.name || miner?.slug}
            </span>
            <span className={styles.minerQty}>×{quantity}</span>
          </div>
          <div className={styles.minerMeta}>
            {isRental ? (
              <>
                <span>{rentalData?.rental?.location || '-'}</span>
                <span>{isRentalPackage ? tRental('packageBadge') : tRental('dailyBadge')} · {rentalData?.rental?.days}{tc('days')}</span>
              </>
            ) : (
              <>
                {miner?.location && <span>{miner.location}</span>}
                <span>{miner?.unit_price || `$${formatUSD(miner?.price || 0)}/unit`}</span>
              </>
            )}
          </div>
        </div>

        {/* Electricity Days */}
        {!isRentalPackage && (
          <div className={styles.section}>
            <h3 className={styles.sectionTitle}>{tr('initialElecDays')}</h3>
            <div className={styles.daySelector}>
              {electricityDayOptions.map(days => (
                <button
                  key={days}
                  className={`${styles.dayOption} ${electricityDays === days ? styles.dayOptionActive : ''}`}
                  onClick={() => setElectricityDays(days)}
                >
                  {days}{tc('days')}
                </button>
              ))}
            </div>
            <p className={styles.elecCalc}>
              ${hostingDaily.toFixed(2)}{tc('perDay')}{tc('perUnit')} × {quantity}{tc('units')} × {electricityDays}{tc('days')}
            </p>
          </div>
        )}

        {/* Coupon Selection */}
        {coupons.length > 0 && (
          <div className={styles.section}>
            <h3 className={styles.sectionTitle}>Coupon</h3>
            <select
              value={selectedCouponId || ''}
              onChange={(e) => {
                const id = e.target.value ? Number(e.target.value) : null
                setSelectedCouponId(id)
                if (id) {
                  const c = coupons.find((c2: any) => c2.id === id)
                  setDiscountAmount(c?.coupon?.amount || 0)
                } else {
                  setDiscountAmount(0)
                }
              }}
              style={{ width: '100%', padding: '10px 12px', borderRadius: 8, border: '1px solid rgba(255,255,255,0.2)', background: 'rgba(16,24,48,0.6)', color: '#fff', fontSize: 14 }}
            >
              <option value="">不使用优惠券</option>
              {validCoupons.map((uc: any) => (
                <option key={uc.id} value={uc.id}>
                  {uc.coupon?.name || uc.coupon?.code} - ${uc.coupon?.amount || 0}
                  {uc.coupon?.min_spend > 0 ? ` (满$${uc.coupon.min_spend}可用)` : ''}
                </option>
              ))}
              {invalidCoupons.length > 0 && (
                <optgroup label="不满足最低消费">
                  {invalidCoupons.map((uc: any) => (
                    <option key={uc.id} value={uc.id} disabled style={{ color: 'rgba(255,255,255,0.3)' }}>
                      {uc.coupon?.name || uc.coupon?.code} - ${uc.coupon?.amount || 0}
                      {uc.coupon?.min_spend > 0 ? ` (满$${uc.coupon.min_spend}可用，差$${(uc.coupon.min_spend - subtotal).toFixed(2)})` : ''}
                    </option>
                  ))}
                </optgroup>
              )}
            </select>
          </div>
        )}

        {/* Cost Breakdown */}
        <div className={styles.section}>
          <h3 className={styles.sectionTitle}>{tr('totalPrice')}</h3>
          <div className={styles.costRow}>
            <span>{isRental ? tRental('totalRent') : tr('machineFee')}</span>
            <span>${formatUSD(machineTotal)}</span>
          </div>
          {!isRentalPackage && (
            <div className={styles.costRow}>
              <span>{tr('elecPrepaid')}</span>
              <span>${formatUSD(electricityTotal)}</span>
            </div>
          )}
          {discountAmount > 0 && (
            <div className={styles.costRow} style={{ color: '#22C55E' }}>
              <span>Coupon Discount</span>
              <span>-${formatUSD(discountAmount)}</span>
            </div>
          )}
          <div className={`${styles.costRow} ${styles.costTotal}`}>
            <span>{tr('totalPrice')}</span>
            <span>${formatUSD(grandTotal)}</span>
          </div>
        </div>

        {/* Payment Method */}
        <div className={styles.section}>
          <h3 className={styles.sectionTitle}>Payment Method</h3>
          <div className={styles.methodList}>
            {paymentMethods.filter((m: any) => m.enabled !== false && m.code).map((m: any) => (
              <label
                key={m.code}
                className={`${styles.methodOption} ${selectedMethod === m.code ? styles.methodOptionActive : ''}`}
              >
                <input
                  type="radio"
                  name="payment_method"
                  value={m.code}
                  checked={selectedMethod === m.code}
                  onChange={() => {
                    setSelectedMethod(m.code)
                    const nets = Array.isArray(m.networks) ? m.networks : []
                    if (nets.length > 0) setSelectedNetwork(nets[0])
                  }}
                />
                <span className={styles.methodName}>{m.name || m.code}</span>
              </label>
            ))}
          </div>

          {(() => {
            const activeMethod = paymentMethods.find((m: any) => m.code === selectedMethod)
            const nets: string[] = Array.isArray((activeMethod as any)?.networks) ? (activeMethod as any).networks : []
            if (nets.length <= 1) return null
            return (
              <div className={styles.networkList}>
                {nets.map((net: string) => (
                  <button
                    key={net}
                    className={`${styles.networkOption} ${selectedNetwork === net ? styles.networkOptionActive : ''}`}
                    onClick={() => setSelectedNetwork(net)}
                  >
                    {net}
                  </button>
                ))}
              </div>
            )
          })()}
        </div>

        {paymentError && <div className={styles.paymentError}>{paymentError}</div>}

        <button
          className={styles.confirmBtn}
          onClick={handleConfirm}
          disabled={submitting || !selectedMethod}
        >
          {submitting ? tr('processing') : `${isRental ? tRental('rentNow') : tr('confirmPay')} $${formatUSD(grandTotal)}`}
        </button>
      </div>
    </div>
  )
}

export default function CheckoutPage() {
  return (
    <Suspense fallback={<div style={{ padding: 40, textAlign: 'center', color: '#999' }}>Loading...</div>}>
      <CheckoutContent />
    </Suspense>
  )
}
