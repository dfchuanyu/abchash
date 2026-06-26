'use client'

import { Suspense, useState, useEffect, useCallback } from 'react'
import { Link, useRouter } from '@/i18n/navigation'
import { useSearchParams } from 'next/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { couponApi, electricityApi, paymentApi } from '@/lib/api'
import { QRCodeSVG } from 'qrcode.react'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'

import { formatPrice } from '@/lib/format'
interface PaymentMethodOption {
  currency: string
  name: string
  icon: string
  icon_class: string
  exchange_rate: number
  rate_desc: string
  networks: string[]
}

interface PaymentInfoData {
  order_no: string
  wallet_address: string
  currency: string
  network: string
  amount_usd: number
  crypto_amount: string
  exchange_rate: number
  expired_at: string
}

interface AvailableCoupon {
  id: number
  coupon_id: number
  status: string
  coupon: {
    name: string
    type: string
    amount: number
    min_spend: number
  }
}

const QUICK_AMOUNTS = [1000, 500, 100]
const MIN_DEPOSIT = 10


function RechargePageContent() {
  const t = useTranslations('electricity')
  const to = useTranslations('order')
  const router = useRouter()
  const locale = useLocale()
  const searchParams = useSearchParams()
  const orderNoParam = searchParams.get('orderNo')

  const [selectedAmount, setSelectedAmount] = useState<number | null>(1000)
  const [customAmount, setCustomAmount] = useState('')
  const [paymentMethods, setPaymentMethods] = useState<PaymentMethodOption[]>([])
  const [selectedCrypto, setSelectedCrypto] = useState('')
  const [selectedNetwork, setSelectedNetwork] = useState('')
  const [rechargeLoading, setRechargeLoading] = useState(false)
  const [paymentInfo, setPaymentInfo] = useState<PaymentInfoData | null>(null)
  const [copied, setCopied] = useState(false)
  const [existingLoading, setExistingLoading] = useState(false)
  const [errorMsg, setErrorMsg] = useState('')
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)
  // 优惠券
  const [availableCoupons, setAvailableCoupons] = useState<AvailableCoupon[]>([])
  const [selectedCouponID, setSelectedCouponID] = useState<number | null>(null)
  const [couponOpen, setCouponOpen] = useState(false)

  const finalAmount = selectedAmount ?? (customAmount ? parseFloat(customAmount) : 0)
  const hasBonus = finalAmount >= 1000
  const bonusAmount = hasBonus ? finalAmount * 0.05 : 0
  // 优惠券
  const selectedCoupon = availableCoupons.find(c => c.id === selectedCouponID)
  const couponDiscount = selectedCoupon ? selectedCoupon.coupon.amount : 0
  const couponMinSpendMet = selectedCoupon ? finalAmount >= (selectedCoupon.coupon.min_spend || 0) : false
  const actualAmount = finalAmount + bonusAmount

  const fetchPaymentMethods = useCallback(async () => {
    try {
      const res = await paymentApi.getMethods()
      const methods: PaymentMethodOption[] = res.data?.data || []
      setPaymentMethods(methods)
      if (methods.length > 0) {
        setSelectedCrypto(methods[0].currency)
        if (methods[0].networks?.length > 0) {
          setSelectedNetwork(methods[0].networks[0])
        }
      }
    } catch { /* ignore */ }
  }, [])

  const fetchCoupons = useCallback(async () => {
    try {
      const res = await couponApi.list({ status: 'available' })
      const coupons: AvailableCoupon[] = (res.data?.data || [])
        .filter((uc: AvailableCoupon) =>
          uc.status === 'available' &&
          (uc.coupon?.type === 'electricity' || uc.coupon?.type === 'general')
        )
      setAvailableCoupons(coupons)
    } catch { /* ignore */ }
  }, [])

  useEffect(() => {
    fetchPaymentMethods()
    fetchCoupons()
  }, [fetchPaymentMethods, fetchCoupons])

  // 金额变化后如果不再满足券的最低消费，自动取消选中
  useEffect(() => {
    if (selectedCouponID && !couponMinSpendMet) {
      setSelectedCouponID(null)
    }
  }, [finalAmount, couponMinSpendMet, selectedCouponID])


  // If orderNo is provided (continue payment), load existing recharge info
  useEffect(() => {
    if (!orderNoParam) return
    setExistingLoading(true)
    electricityApi.regeneratePayment(orderNoParam)
      .then((res) => {
        const info = res.data?.data
        if (info?.wallet_address) {
          setPaymentInfo({
            order_no: info.payment_no || orderNoParam,
            wallet_address: info.wallet_address,
            currency: info.currency || 'USDT',
            network: info.network || '',
            amount_usd: info.amount_usd || 0,
            crypto_amount: info.crypto_amount || '',
            exchange_rate: info.exchange_rate || 1,
            expired_at: info.expired_at || '',
          })
        }
      })
      .catch((err: any) => {
        console.error('Failed to load payment info:', err)
        setAlertInfo({ title: t('alert'), message: err.response?.data?.error || t('loadPaymentInfoFailed') })
      })
      .finally(() => setExistingLoading(false))
  }, [orderNoParam])

  const currentMethod = paymentMethods.find(m => m.currency === selectedCrypto)

  const payAmount = Math.max(0, finalAmount - couponDiscount)
  const cryptoDisplayAmount = (() => {
    if (!currentMethod || !finalAmount) return ''
    const rate = currentMethod.exchange_rate
    if (!rate || rate <= 0) return formatPrice(payAmount)
    const amount = payAmount / rate
    return formatPrice(Math.ceil(amount * 100) / 100)
  })()

  const handleRecharge = async () => {
    setErrorMsg('')

    if (!finalAmount || finalAmount < MIN_DEPOSIT) {
      setErrorMsg(t('minDeposit') + MIN_DEPOSIT)
      return
    }
    if (!selectedCrypto) {
      setErrorMsg(t('selectPaymentMethod'))
      return
    }

    setRechargeLoading(true)
    try {
      const res = await electricityApi.createRecharge({
        amount: finalAmount,
        payment_method: selectedCrypto,
        payment_network: selectedNetwork || undefined,
        coupon_id: selectedCouponID || undefined,
      })
      const info = res.data?.data
      if (info) {
        setPaymentInfo({
          order_no: info.order_no || info.payment_no || '',
          wallet_address: info.wallet_address || '',
          currency: info.currency || 'USDT',
          network: info.network || '',
          amount_usd: info.amount_usd || finalAmount,
          crypto_amount: info.crypto_amount || '',
          exchange_rate: info.exchange_rate || 1,
          expired_at: info.expired_at || '',
        })
      } else {
        setErrorMsg('serverError')
      }
    } catch (err: any) {
      console.error('[Recharge] failed:', err)
      const msg = err.response?.data?.error || err.message || t('createRechargeOrderFailed')
      setErrorMsg(msg)
    } finally {
      setRechargeLoading(false)
    }
  }

  const copyAddress = (text: string) => {
    navigator.clipboard.writeText(text)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  if (existingLoading) {
    return (
      <div className={styles.page}>
        <div className={styles.breadcrumb}>
          <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>{t('profile')}</Link>
          <span className={styles.breadcrumbSep}> / </span>
          <Link href={`/${locale}/profile/electricity`} className={styles.breadcrumbLink}>{t('electricity')}</Link>
          <span className={styles.breadcrumbSep}> / </span>
          <span className={styles.breadcrumbCurrent}>{t('recharge')}</span>
        </div>
        <div style={{ textAlign: 'center', padding: '100px 0', color: 'rgba(255,255,255,0.7)' }}>{t('loading')}</div>
      </div>
    )
  }

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>{t('profile')}</Link>
        <span className={styles.breadcrumbSep}> / </span>
        <Link href={`/${locale}/profile/electricity`} className={styles.breadcrumbLink}>{t('electricity')}</Link>
        <span className={styles.breadcrumbSep}> / </span>
        <span className={styles.breadcrumbCurrent}>{t('recharge')}</span>
      </div>

      {/* Payment Info Display (after creating recharge or continuing payment) */}
      {paymentInfo ? (
        <>
          <div className={styles.sectionBox}>
            <div className={styles.sectionTitleRow}>
              <div className={styles.sectionBadge}>
                <span className={styles.sectionBadgeText}>{to('order')}</span>
              </div>
              <span className={styles.sectionSubtitle}>{to('paymentInfoSubtitle')}</span>
            </div>

            <div className={styles.paymentInfoCard}>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{t('paymentNo')}</span>
                <span className={styles.paymentInfoValue}>{paymentInfo.order_no}</span>
              </div>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{to('paymentMethod')}</span>
                <span className={styles.paymentInfoValue}>{paymentInfo.currency} / {paymentInfo.network}</span>
              </div>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{to('paymentAmountUSD')}</span>
                <span className={styles.paymentInfoValue}>${formatPrice(paymentInfo.amount_usd)}</span>
              </div>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{to('paymentAmount')}</span>
                <span className={styles.paymentInfoValueHighlight}>{paymentInfo.crypto_amount} {paymentInfo.currency}</span>
              </div>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{to('exchangeRate')}</span>
                <span className={styles.paymentInfoValue}>1 {paymentInfo.currency} ≈ ${paymentInfo.exchange_rate}</span>
              </div>

              <div className={styles.paymentInfoDivider} />

              <div className={styles.walletAddressSection}>
                <span className={styles.walletAddressLabel}>{to('recipientAddress')}</span>
                <div className={styles.walletAddressRow}>
                  <div className={styles.qrcodeWrap}>
                    <QRCodeSVG value={paymentInfo.wallet_address} size={140} level="M" bgColor="#ffffff" fgColor="#000000" />
                    <span className={styles.qrcodeHint}>{to('scanToPay')}</span>
                  </div>
                  <div className={styles.walletAddressRight}>
                    <div className={styles.walletAddressBox}>
                      <span className={styles.walletAddressText}>{paymentInfo.wallet_address}</span>
                      <button className={styles.copyBtn} onClick={() => copyAddress(paymentInfo.wallet_address)}>
                        {copied ? to('copid') : to('copy')}
                      </button>
                    </div>
                    <p className={styles.walletAddressNote}>
                      {to('use')} <strong>{paymentInfo.currency}</strong> {to('via')} <strong>{paymentInfo.network}</strong> {to('networkTransferNote')}
                    </p>
                  </div>
                </div>
              </div>

              <div className={styles.paymentInfoDivider} />

              <div className={styles.paymentTips}>
                <p className={styles.paymentTipTitle}>{to('paymentTipsTitle')}</p>
                <ul className={styles.paymentTipList}>
                  <li>{to('paymentTip1')}</li>
                  <li>{to('paymentTip2')}</li>
                  <li>{t('paymentTip3')}</li>
                  <li>{t('paymentTip4')}</li>
                </ul>
              </div>
            </div>
          </div>

          <div className={styles.bottomActions}>
            <button className={styles.backBtn} onClick={() => router.push(`/${locale}/profile/electricity`)}>
              {t('returnElectricity')}
            </button>
            <button className={styles.doneBtn} onClick={() => router.push(`/${locale}/profile/electricity`)}>
              {t('paymentOK')}
            </button>
          </div>
        </>
      ) : (
        <>
          {/* Amount Selection */}
          <div className={styles.sectionBox}>
            <div className={styles.sectionTitleRow}>
              <div className={styles.sectionBadge}>
                <span className={styles.sectionBadgeText}>{t('rechargeAmountLabel')}</span>
              </div>
            </div>

            <div className={styles.amountGrid}>
              {QUICK_AMOUNTS.map((a) => (
                <div
                  key={a}
                  className={`${styles.amountCard} ${selectedAmount === a ? styles.amountCardActive : ''}`}
                  onClick={() => { setSelectedAmount(a); setCustomAmount('') }}
                >
                  <span className={styles.amountCardPrice}>${a.toLocaleString()}</span>
                  {a >= 1000 && <span className={styles.amountCardDiscount}>{t('bonusDiscount')}</span>}
                  {selectedAmount === a && <span className={styles.amountCardCheck}>✓</span>}
                </div>
              ))}
            </div>

            <div className={styles.customAmountRow}>
              <span className={styles.customAmountLabel}>{t('otherAmount')}</span>
              <div className={styles.customInputWrap}>
                <span className={styles.inputPrefix}>$</span>
                <input
                  type="number"
                  className={styles.customInput}
                  placeholder={t('customAmount')}
                  value={customAmount}
                  min={MIN_DEPOSIT}
                  onChange={(e) => { setCustomAmount(e.target.value); setSelectedAmount(null) }}
                />
              </div>
            </div>

            <div className={styles.amountHints}>
              <span className={styles.minHint}>{t('minRechargeAmount')}${MIN_DEPOSIT}</span>
              {hasBonus && (
                <span className={styles.discountHint}>
                  {t('bonusTip')} ${formatPrice(actualAmount)}
                </span>
              )}
            </div>

            <div className={styles.totalRow}>
              <div className={styles.totalLeft}>
                <span className={styles.totalLabel}>{t('paymentAmount')}</span>
                <span className={styles.totalPrice}>
                  <span className={styles.totalPriceSymbol}>$</span>
                  {formatPrice(finalAmount || 0)}
                </span>
              </div>
              {hasBonus && (
                <div className={styles.totalLeft}>
                  <span className={styles.totalLabel}>{t('arrivalAmount')}</span>
                  <span className={styles.totalPriceBonus}>
                    <span className={styles.totalPriceSymbol}>$</span>
                    {formatPrice(actualAmount)}
                    <span className={styles.bonusTag}>+${formatPrice(bonusAmount)}</span>
                  </span>
                </div>
              )}
              {couponDiscount > 0 && (
                <div className={styles.totalLeft}>
                  <span className={styles.totalLabel}>{t('couponDiscount')}</span>
                  <span className={styles.totalPriceSymbol}>$</span>
                  <span className={styles.couponDeduct}>-{formatPrice(couponDiscount)}</span>
                </div>
              )}
              {couponDiscount > 0 && (
                <div className={styles.totalLeft}>
                  <span className={styles.totalLabel}>{t('payAmount')}</span>
                  <span className={styles.totalPrice}>
                    <span className={styles.totalPriceSymbol}>$</span>
                    {formatPrice(payAmount)}
                  </span>
                </div>
              )}
            </div>
          </div>

          {/* Coupon Selection — dropdown */}
          {availableCoupons.length > 0 && (
            <div className={styles.sectionBox}>
              <div className={styles.sectionTitleRow}>
                <div className={styles.sectionBadge}>
                  <span className={styles.sectionBadgeText}>{t('coupon')}</span>
                </div>
                <span className={styles.sectionSubtitle}>{t('couponHint')}</span>
              </div>

              <div className={styles.couponDropdown}>
                <div
                  className={`${styles.couponTrigger} ${selectedCoupon ? styles.couponTriggerSelected : ''}`}
                  onClick={() => setCouponOpen(!couponOpen)}
                >
                  {selectedCoupon ? (
                    <span className={styles.couponTriggerText}>
                      <strong>${selectedCoupon.coupon.amount}</strong> {selectedCoupon.coupon.name}
                      {selectedCoupon.coupon.min_spend > 0 && (
                        <span className={styles.couponTriggerMin}> — {t('minSpend')} ${selectedCoupon.coupon.min_spend}</span>
                      )}
                    </span>
                  ) : (
                    <span className={styles.couponTriggerPlaceholder}>{t('selectCoupon')}</span>
                  )}
                  <span className={`${styles.couponArrow} ${couponOpen ? styles.couponArrowUp : ''}`}>▾</span>
                </div>

                {couponOpen && (
                  <div className={styles.couponDropdownPanel}>
                    {availableCoupons.map((uc) => {
                      const cp = uc.coupon
                      const meetsMin = finalAmount >= (cp.min_spend || 0)
                      const isSelected = selectedCouponID === uc.id
                      return (
                        <div
                          key={uc.id}
                          className={`${styles.couponOption} ${isSelected ? styles.couponOptionActive : ''} ${!meetsMin ? styles.couponOptionDisabled : ''}`}
                          onClick={() => {
                            if (!meetsMin) return
                            setSelectedCouponID(isSelected ? null : uc.id)
                            setCouponOpen(false)
                          }}
                        >
                          <span className={styles.couponOptionAmount}>${cp.amount}</span>
                          <span className={styles.couponOptionName}>{cp.name}</span>
                          {cp.min_spend > 0 && (
                            <span className={styles.couponOptionMin}>
                              {t('minSpend')} ${cp.min_spend}{!meetsMin ? ` (${t('notMet')})` : ''}
                            </span>
                          )}
                          {isSelected && <span className={styles.couponOptionCheck}>✓</span>}
                        </div>
                      )
                    })}
                  </div>
                )}
              </div>
            </div>
          )}

          {/* Payment Method Selection */}
          <div className={styles.sectionBox}>
            <div className={styles.sectionTitleRow}>
              <div className={styles.sectionBadge}>
                <span className={styles.sectionBadgeText}>{t('paymentMethod')}</span>
              </div>
            </div>

            {paymentMethods.length === 0 ? (
              <div style={{ padding: '24px 0', color: 'rgba(255,255,255,0.5)', textAlign: 'center' }}>
                {t('noPaymentMethod')}
              </div>
            ) : (
              paymentMethods.map((method) => {
                const networks = method.networks || []
                const hasNetworks = networks.length > 1

                return (
                  <div key={method.currency}>
                    <div
                      className={`${styles.paymentOption} ${selectedCrypto === method.currency ? styles.paymentOptionSelected : ''}`}
                      onClick={() => {
                        setSelectedCrypto(method.currency)
                        setSelectedNetwork(networks[0] || '')
                      }}
                    >
                      <input
                        type="checkbox"
                        className={styles.paymentCheckbox}
                        checked={selectedCrypto === method.currency}
                        readOnly
                      />
                      <div className={`${styles.paymentIcon} ${styles[method.icon_class] || ''}`}>
                        {method.icon}
                      </div>
                      <span className={styles.paymentName}>{method.name}</span>
                      {method.rate_desc && <span className={styles.paymentRate}>{method.rate_desc}</span>}
                      {selectedCrypto === method.currency && finalAmount > 0 && (
                        <div className={styles.paymentAmount}>
                          <span className={styles.paymentAmountLabel}>{t('paymentAmount')}</span>
                          <span className={styles.paymentAmountValue}>{cryptoDisplayAmount}</span>
                          <span className={styles.paymentAmountUnit}>{method.currency}</span>
                        </div>
                      )}
                    </div>

                    {selectedCrypto === method.currency && hasNetworks && (
                      <div className={styles.networkSection}>
                        <p className={styles.networkLabel}>{t('selectPaymentNetwork')}</p>
                        <div className={styles.networkGrid}>
                          {networks.map((network) => (
                            <button
                              key={network}
                              className={`${styles.networkBtn} ${selectedNetwork === network ? styles.networkBtnActive : ''}`}
                              onClick={() => setSelectedNetwork(network)}
                            >
                              {network}
                            </button>
                          ))}
                        </div>
                        <div className={styles.networkNote}>
                          <p>{t('networkConfirm')}</p>
                        </div>
                      </div>
                    )}
                  </div>
                )
              })
            )}
          </div>

          {errorMsg && (
            <div className={styles.errorBanner}>{errorMsg}</div>
          )}

          {/* Bottom Actions */}
          <div className={styles.bottomActions}>
            <button className={styles.backBtn} onClick={() => router.push(`/${locale}/profile/electricity`)}>
              {t('return')}
            </button>
            <button
              className={styles.payNowBtn}
              disabled={!finalAmount || finalAmount < MIN_DEPOSIT || !selectedCrypto || rechargeLoading}
              onClick={handleRecharge}
            >
              {rechargeLoading ? t('creating') : t('rechargeNow')}
            </button>
          </div>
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

export default function RechargePage() {
  return (
    <Suspense fallback={
      <div className={styles.page}>
        <div style={{ textAlign: 'center', padding: '100px 0', color: 'rgba(255,255,255,0.7)' }}>loading...</div>
      </div>
    }>
      <RechargePageContent />
    </Suspense>
  )
}
