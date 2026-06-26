'use client'

import { Suspense, useState, useEffect, useCallback } from 'react'
import Image from 'next/image'
import { useSearchParams } from 'next/navigation'
import { useRouter } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { orderApi, addressApi, paymentApi } from '@/lib/api'
import { QRCodeSVG } from 'qrcode.react'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'

import { formatPrice } from '@/lib/format'
// ===== 类型定义 =====

interface OrderItemData {
  id: number
  order_id: number
  product_type: string
  product_id: number
  miner_id: number
  product_name: string
  product_slug: string
  product_image: string
  product_spec: string
  unit_price: number
  quantity: number
  subtotal: number
  region: string
  elec_price: string
  hosting_fee: string
  delivery_time: string
}

interface OrderPaymentData {
  id: number
  payment_no: string
  payment_method: string
  payment_network: string
  amount: number
  crypto_amount: string
  crypto_currency: string
  exchange_rate: string
  wallet_address: string
  tx_hash: string
  confirmations: number
  required_confirm: number
  status: string
  expired_at: string
  created_at: string
}

interface OrderData {
  id: number
  order_no: string
  user_id: number
  status: string
  total_amount: number
  discount_amount: number
  shipping_fee: number
  payable_amount: number
  paid_amount: number
  currency: string
  payment_method: string
  payment_network: string
  payment_status: string
  shipping_name: string
  shipping_phone: string
  shipping_address: string
  shipping_zip_code: string
  item_count: number
  remark: string
  expired_at: string
  created_at: string
  items: OrderItemData[]
  payments?: OrderPaymentData[]
}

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
  payment_no: string
  wallet_address: string
  currency: string
  network: string
  amount_usd: number
  crypto_amount: string
  exchange_rate: number
  expired_at: string
}

interface AddressData {
  id: number
  contact_name: string
  phone: string
  email: string
  country: string
  province: string
  city: string
  district: string
  address: string
  zip_code: string
  is_default: boolean
}

// ===== 工具函数 =====

function getImageSrc(img: string): string {
  if (!img) return '/images/miners/miner-d1.png'
  if (img.startsWith('[')) {
    try {
      const arr = JSON.parse(img)
      if (Array.isArray(arr) && arr.length > 0) return arr[0]
    } catch { /* ignore */ }
  }
  return img
}


function formatDateTime(dateStr: string): string {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const min = String(d.getMinutes()).padStart(2, '0')
  const sec = String(d.getSeconds()).padStart(2, '0')
  return `${y}/${m}/${day} ${h}:${min}:${sec}`
}

function OrderPageContent() {
  const t = useTranslations('order')
  const tc = useTranslations('common')
  const router = useRouter()
  const locale = useLocale()
  const searchParams = useSearchParams()
  const orderId = searchParams.get('id')

  const [order, setOrder] = useState<OrderData | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [selectedCrypto, setSelectedCrypto] = useState('')
  const [selectedNetwork, setSelectedNetwork] = useState('')
  const [paying, setPaying] = useState(false)
  const [cancelling, setCancelling] = useState(false)
  const [paymentMethods, setPaymentMethods] = useState<PaymentMethodOption[]>([])
  const [paymentInfo, setPaymentInfo] = useState<PaymentInfoData | null>(null)
  const [paymentPolling, setPaymentPolling] = useState(false)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  // 收货地址
  const [addresses, setAddresses] = useState<AddressData[]>([])
  const [selectedAddressId, setSelectedAddressId] = useState<number | null>(null)
  const [showAddressForm, setShowAddressForm] = useState(false)
  const [editingAddress, setEditingAddress] = useState<AddressData | null>(null)
  const [addressForm, setAddressForm] = useState({
    contact_name: '', phone: '', email: '', country: '', province: '',
    city: '', district: '', address: '', zip_code: '', is_default: false,
  })
  const [savingAddress, setSavingAddress] = useState(false)
  const [showAddressList, setShowAddressList] = useState(false)

  // 倒计时
  const [timeLeft, setTimeLeft] = useState<string>('')

  // ===== 加载订单数据 =====
  const fetchOrder = useCallback(async () => {
    if (!orderId) {
      setError(t('missingOrderId'))
      setLoading(false)
      return
    }
    setLoading(true)
    setError(null)
    try {
      const res = await orderApi.get(orderId)
      const data = res.data?.data
      if (data) {
        setOrder(data)
        // 检查是否有已存在的 pending payment，有则直接展示支付详情
        const pendingPayment = data.payments?.find(
          (p: OrderPaymentData) => p.status === 'pending' && p.wallet_address
        )
        if (pendingPayment && data.status === 'pending') {
          setPaymentInfo({
            payment_no: pendingPayment.payment_no,
            wallet_address: pendingPayment.wallet_address,
            currency: pendingPayment.crypto_currency || pendingPayment.payment_method,
            network: pendingPayment.payment_network,
            amount_usd: pendingPayment.amount,
            crypto_amount: pendingPayment.crypto_amount,
            exchange_rate: parseFloat(pendingPayment.exchange_rate) || 0,
            expired_at: pendingPayment.expired_at,
          })
          setSelectedCrypto(pendingPayment.payment_method)
          setSelectedNetwork(pendingPayment.payment_network)
          setPaymentPolling(true)
        }
      } else {
        setError(t('orderNotFound'))
      }
    } catch (err: any) {
      console.error('Failed to fetch order:', err)
      if (err.response?.status === 401) {
        router.push(`/${locale}/login`)
        return
      }
      setError(err.response?.data?.error || t('fetchOrderFailed'))
    } finally {
      setLoading(false)
    }
  }, [orderId, router])

  // ===== 加载收货地址 =====
  const fetchAddresses = useCallback(async () => {
    try {
      const res = await addressApi.list()
      const data = res.data?.data || []
      setAddresses(data)
      // 选择默认地址
      const defaultAddr = data.find((a: AddressData) => a.is_default)
      if (defaultAddr) {
        setSelectedAddressId(defaultAddr.id)
      } else if (data.length > 0) {
        setSelectedAddressId(data[0].id)
      }
    } catch { /* ignore */ }
  }, [])

  // ===== 加载支付方式 =====
  const fetchPaymentMethods = useCallback(async () => {
    try {
      const res = await paymentApi.getMethods()
      const methods: PaymentMethodOption[] = res.data?.data || []
      setPaymentMethods(methods)
      if (methods.length > 0 && !selectedCrypto) {
        setSelectedCrypto(methods[0].currency)
        if (methods[0].networks?.length > 0) {
          setSelectedNetwork(methods[0].networks[0])
        }
      }
    } catch { /* ignore */ }
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    fetchOrder()
    fetchAddresses()
    fetchPaymentMethods()
  }, [fetchOrder, fetchAddresses, fetchPaymentMethods])

  // ===== 支付状态轮询 =====
  useEffect(() => {
    if (!paymentPolling || !order) return
    const interval = setInterval(async () => {
      try {
        const res = await orderApi.getPaymentStatus(order.id)
        const data = res.data?.data
        if (data?.status === 'paid') {
          setPaymentPolling(false)
          clearInterval(interval)
          router.push(`/${locale}/order/success?orderId=${order.id}`)
        }
      } catch { /* ignore */ }
    }, 5000) // 每5秒查询一次
    return () => clearInterval(interval)
  }, [paymentPolling, order, router])

  // ===== 倒计时 =====
  useEffect(() => {
    if (!order?.expired_at || order.status !== 'pending') return
    const timer = setInterval(() => {
      const now = Date.now()
      const expire = new Date(order.expired_at).getTime()
      const diff = expire - now
      if (diff <= 0) {
        setTimeLeft(t('expired'))
        clearInterval(timer)
        return
      }
      const mins = Math.floor(diff / 60000)
      const secs = Math.floor((diff % 60000) / 1000)
      setTimeLeft(`${mins}:${String(secs).padStart(2, '0')}`)
    }, 1000)
    return () => clearInterval(timer)
  }, [order?.expired_at, order?.status])

  // ===== 按类型分组订单项 =====
  const hostedItems = order?.items?.filter(i => i.product_type === 'hosted') || []
  const directItems = order?.items?.filter(i => i.product_type === 'direct') || []
  const hostingFeeItems = order?.items?.filter(i => i.product_type === 'hosting_fee') || []

  const hostedSubtotal = hostedItems.reduce((sum, i) => sum + i.subtotal, 0)
  const directSubtotal = directItems.reduce((sum, i) => sum + i.subtotal, 0)
  const hostingSubtotal = hostingFeeItems.reduce((sum, i) => sum + i.subtotal, 0)

  // 当前选中的地址
  const currentAddress = addresses.find(a => a.id === selectedAddressId)

  // 有直购商品才显示邮寄信息
  const hasDirect = directItems.length > 0

  // 当前选中的支付方式
  const currentMethod = paymentMethods.find(m => m.currency === selectedCrypto)

  // 计算当前支付方式对应的加密货币数量
  const cryptoDisplayAmount = (() => {
    if (!order || !currentMethod) return ''
    const rate = currentMethod.exchange_rate
    if (!rate || rate <= 0) return formatPrice(order.payable_amount)
    const amount = order.payable_amount / rate
    if (currentMethod.currency === 'BTC') return amount.toFixed(8)
    if (currentMethod.currency === 'ETH') return amount.toFixed(6)
    return formatPrice(Math.ceil(amount * 100) / 100)
  })()

  // ===== 发起支付 =====
  const handlePay = async () => {
    if (!order) return
    if (order.status !== 'pending') {
      setAlertInfo({ title: t('alert'), message: t('orderStatusError') })
      return
    }
    if (!selectedCrypto) {
      setAlertInfo({ title: t('alert'), message: t('selectPaymentMethod') })
      return
    }
    if (!selectedNetwork) {
      setAlertInfo({ title: t('alert'), message: t('selectPaymentNetwork') })
      return
    }
    setPaying(true)
    try {
      const res = await orderApi.pay(order.id, {
        payment_method: selectedCrypto,
        payment_network: selectedNetwork,
        shipping_address_id: hasDirect ? (selectedAddressId ?? undefined) : undefined,
      })
      const info: PaymentInfoData = res.data?.data
      if (info) {
        setPaymentInfo(info)
        setPaymentPolling(true) // 开始轮询支付状态
      }
    } catch (err: any) {
      console.error('Failed to pay:', err)
      const errorCode = err.response?.data?.error_code
      const errorMessage = errorCode === 'shippingAddressRequired'
        ? t('shippingAddressRequired')
        : errorCode === 'shippingAddressInvalid'
          ? t('shippingAddressInvalid')
          : t('paymentFailed')
      setAlertInfo({ title: t('alert'), message: errorMessage })
    } finally {
      setPaying(false)
    }
  }

  // ===== 取消订单 =====
  const handleCancel = async () => {
    if (!order) return
    if (!confirm(t('confirmCancelOrder'))) return
    setCancelling(true)
    try {
      await orderApi.cancel(order.id)
      setAlertInfo({ title: t('alert'), message: t('orderCanceled') })
      router.push(`/${locale}/cart`)
    } catch (err: any) {
      console.error('Failed to cancel:', err)
      setAlertInfo({ title: t('alert'), message: err.response?.data?.error || t('cancelOrderFailed') })
    } finally {
      setCancelling(false)
    }
  }

  // ===== 地址表单操作 =====
  const openAddAddressForm = () => {
    setEditingAddress(null)
    setAddressForm({
      contact_name: '', phone: '', email: '', country: '', province: '',
      city: '', district: '', address: '', zip_code: '', is_default: false,
    })
    setShowAddressForm(true)
    setShowAddressList(false)
  }

  const openEditAddressForm = (addr: AddressData) => {
    setEditingAddress(addr)
    setAddressForm({
      contact_name: addr.contact_name, phone: addr.phone, email: addr.email || '',
      country: addr.country || '', province: addr.province || '', city: addr.city || '',
      district: addr.district || '', address: addr.address, zip_code: addr.zip_code || '',
      is_default: addr.is_default,
    })
    setShowAddressForm(true)
    setShowAddressList(false)
  }

  const handleSaveAddress = async () => {
    if (!addressForm.contact_name.trim()) { setAlertInfo({ title: t('alert'), message: t('contactNameRequired') }); return }
    if (!addressForm.phone.trim()) { setAlertInfo({ title: t('alert'), message: t('phoneRequired') }); return }
    if (!addressForm.address.trim()) { setAlertInfo({ title: t('alert'), message: t('addressRequired') }); return }
    setSavingAddress(true)
    try {
      if (editingAddress) {
        await addressApi.update(editingAddress.id, addressForm)
      } else {
        await addressApi.add(addressForm)
      }
      setShowAddressForm(false)
      // 重新加载地址列表
      const res = await addressApi.list()
      const data = res.data?.data || []
      setAddresses(data)
      // 如果是新增，自动选中新地址（取列表中最新的）
      if (!editingAddress && data.length > 0) {
        setSelectedAddressId(data[data.length - 1].id)
      }
    } catch (err: any) {
      setAlertInfo({ title: t('alert'), message: err.response?.data?.error || t('saveAddressFailed') })
    } finally {
      setSavingAddress(false)
    }
  }

  const updateAddrField = (field: string, value: string | boolean) => {
    setAddressForm(prev => ({ ...prev, [field]: value }))
  }

  // ===== Loading =====
  if (loading) {
    return (
      <div className={styles.page}>
        <div className={styles.container}>
          <h1 className={styles.pageTitle}>{t('title')}</h1>
          <div style={{ textAlign: 'center', padding: '100px 0', color: 'rgba(255,255,255,0.7)' }}>
            {tc('loading')}
          </div>
        </div>
      </div>
    )
  }

  if (error || !order) {
    return (
      <div className={styles.page}>
        <div className={styles.container}>
          <h1 className={styles.pageTitle}>{t('title')}</h1>
          <div style={{ textAlign: 'center', padding: '100px 0', color: 'rgba(255,255,255,0.7)' }}>
            <p>{error || t('orderNotFound')}</p>
            <button
              onClick={() => router.push(`/${locale}/cart`)}
              style={{ marginTop: '16px', padding: '10px 24px', background: '#489CFF', border: 'none', borderRadius: '4px', color: '#fff', cursor: 'pointer' }}
            >
              {t('backToCart')}
            </button>
          </div>
        </div>
      </div>
    )
  }

  const isPending = order.status === 'pending'

  return (
    <div className={styles.page}>
      <div className={styles.container}>
        <h1 className={styles.pageTitle}>{t('title')}</h1>

        {/* 待付金额 */}
        <div className={styles.sectionBox}>
          <div className={styles.sectionTitleRow}>
            <div className={styles.sectionBadge}>
              <span className={styles.sectionBadgeText}>{t('pendingAmount')}</span>
            </div>
            {isPending && timeLeft && (
              <span className={styles.sectionSubtitle}>（{t('remainingPaymentTime')}：{timeLeft}）</span>
            )}
            {!isPending && (
              <span className={styles.sectionSubtitle}>（{t('orderStatus')}：{order.status === 'cancelled' ? t('orderStatusCanceled') : order.status === 'paid' ? t('orderStatusPaid') : t('orderStatusPending')}）</span>
            )}
          </div>

          <div className={styles.infoRow}>
            <span>
              <span className={styles.infoLabel}>{t('orderNumber')}</span>
              <span className={styles.infoValue}>{order.order_no}</span>
            </span>
            <span>
              <span className={styles.infoLabel}>{t('orderTime')}</span>
              <span className={styles.infoValue}>{formatDateTime(order.created_at)}</span>
            </span>
            <span>
              <span className={styles.infoLabel}>{t('totalItems')}</span>
              <span className={styles.infoValueBlue}> {order.item_count} </span>
              <span className={styles.infoLabel}>{t('totalItemsUnit')}</span>
            </span>
            {order.discount_amount > 0 && (
              <span>
                <span className={styles.infoLabel}>{t('discountTotal')}</span>
                <span className={styles.infoValueCyan}>${formatPrice(order.discount_amount)}</span>
              </span>
            )}
          </div>

          <div className={styles.totalRow}>
            <div>
              <span className={styles.totalLabel}>{t('grandTotal')}</span>
              <span className={styles.totalPrice}>
                <span className={styles.totalPriceSymbol}>$</span>
                {formatPrice(order.payable_amount)}
              </span>
            </div>
            {isPending && (
              <div style={{ display: 'flex', gap: '12px' }}>
                <button
                  className={styles.payNowBtn}
                  onClick={handlePay}
                  disabled={paying}
                  style={{ opacity: paying ? 0.6 : 1 }}
                >
                  {paying ? t('processing') : t('payNow')}
                </button>
                <button
                  onClick={handleCancel}
                  disabled={cancelling}
                  style={{
                    padding: '14px 24px',
                    background: 'transparent',
                    border: '1px solid rgba(255,255,255,0.3)',
                    borderRadius: '4px',
                    color: 'rgba(255,255,255,0.7)',
                    fontSize: '16px',
                    cursor: 'pointer',
                    opacity: cancelling ? 0.6 : 1,
                  }}
                >
                  {cancelling ? t('cancelling') : t('cancelOrder')}
                </button>
              </div>
            )}
          </div>
        </div>

        {/* 邮寄信息（仅有直购商品时显示） */}
        {hasDirect && (
          <div className={styles.sectionBox}>
            <div className={styles.sectionTitleRow}>
              <div className={styles.sectionBadge}>
                <span className={styles.sectionBadgeText}>{t('shippingInfo')}</span>
              </div>
              <span className={styles.sectionSubtitle}>{t('shippingNote')}</span>
              {isPending && !order.shipping_name && (
                <div className={styles.shippingActions}>
                  {addresses.length > 1 && (
                    <button
                      className={styles.editLink}
                      onClick={() => setShowAddressList(!showAddressList)}
                    >
                      <span className={styles.editIcon}>⇅</span>
                      {t('switchAddress')}
                    </button>
                  )}
                  {currentAddress && (
                    <button className={styles.editLink} onClick={() => openEditAddressForm(currentAddress)}>
                      <span className={styles.editIcon}>✎</span>
                      {t('editShippingAddress')}
                    </button>
                  )}
                  <button className={styles.editLink} onClick={openAddAddressForm}>
                    <span className={styles.editIcon}>+</span>
                    {t('addNewShippingAddress')}
                  </button>
                </div>
              )}
            </div>

            <div className={styles.shippingCard}>
              <div className={styles.shippingInfo}>
                {/* 已有订单上的地址快照 */}
                {order.shipping_name ? (
                  <>
                    <div className={styles.shippingRow}>
                      <span>
                        <span className={styles.shippingLabel}>{t('recipientName')}</span>
                        <span className={styles.shippingValue}>{order.shipping_name}</span>
                      </span>
                      
                      <span>
                        <span className={styles.shippingLabel}>{t('postalCode')}</span>
                        <span className={styles.shippingValue}>{order.shipping_zip_code || '-'}</span>
                      </span>
                      
                      <span>
                        <span className={styles.shippingLabel}>{t('phone')}</span>
                        <span className={styles.shippingValue}>{order.shipping_phone || '-'}</span>
                      </span>
                    </div>
                    <div>
                      <span className={styles.shippingLabel}>{t('address')}</span>
                      <span className={styles.shippingAddress}>{order.shipping_address}</span>
                    </div>
                  </>
                ) : currentAddress ? (
                  <>
                    <div className={styles.shippingRow}>
                      <span>
                        <span className={styles.shippingLabel}>{t('recipientName')}</span>
                        <span className={styles.shippingValue}>{currentAddress.contact_name}</span>
                      </span>
                      
                      <span>
                        <span className={styles.shippingLabel}>{t('postalCode')}</span>
                        <span className={styles.shippingValue}>{currentAddress.zip_code || '-'}</span>
                      </span>
                      
                      <span>
                        <span className={styles.shippingLabel}>{t('phone')}</span>
                        <span className={styles.shippingValue}>{currentAddress.phone || '-'}</span>
                      </span>
                    </div>
                    <div>
                      <span className={styles.shippingLabel}>{t('address')}</span>
                      <span className={styles.shippingAddress}>
                        {[currentAddress.country, currentAddress.province, currentAddress.city, currentAddress.district, currentAddress.address].filter(Boolean).join(' ')}
                      </span>
                    </div>
                  </>
                ) : (
                  <div style={{ color: 'rgba(255,255,255,0.6)', padding: '12px 0' }}>
                    {t('noShippingAddress')}
                  </div>
                )}
              </div>
              <div className={styles.shippingRight}>
                <div className={styles.shippingFee}>
                  <span className={styles.shippingFeeLabel}>{t('shippingFee')}</span>
                  <span className={styles.shippingFeeValue}>${formatPrice(order.shipping_fee)}</span>
                </div>
              </div>
            </div>

            {/* 地址选择列表 */}
            {showAddressList && isPending && !order.shipping_name && (
              <div className={styles.addressSelectList}>
                {addresses.map(addr => (
                  <div
                    key={addr.id}
                    className={`${styles.addressSelectItem} ${addr.id === selectedAddressId ? styles.addressSelectItemActive : ''}`}
                    onClick={() => { setSelectedAddressId(addr.id); setShowAddressList(false) }}
                  >
                    <div className={styles.addressSelectRadio}>
                      {addr.id === selectedAddressId ? (
                        <svg width="18" height="18" viewBox="0 0 18 18" fill="none">
                          <circle cx="9" cy="9" r="8" stroke="#489CFF" strokeWidth="2"/>
                          <circle cx="9" cy="9" r="5" fill="#489CFF"/>
                        </svg>
                      ) : (
                        <svg width="18" height="18" viewBox="0 0 18 18" fill="none">
                          <circle cx="9" cy="9" r="8" stroke="rgba(255,255,255,0.4)" strokeWidth="1.5"/>
                        </svg>
                      )}
                    </div>
                    <div className={styles.addressSelectInfo}>
                      <span className={styles.addressSelectName}>{addr.contact_name}</span>
                      <span className={styles.addressSelectPhone}>{addr.phone}</span>
                      {addr.is_default && <span className={styles.addressSelectDefault}>{t('default')}</span>}
                    </div>
                    <div className={styles.addressSelectDetail}>
                      {[addr.country, addr.province, addr.city, addr.district, addr.address].filter(Boolean).join(' ')}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* 地址添加/编辑弹窗 */}
        {showAddressForm && (
          <div className={styles.addrModalOverlay} onClick={() => setShowAddressForm(false)}>
            <div className={styles.addrModal} onClick={e => e.stopPropagation()}>
              <h2 className={styles.addrModalTitle}>{editingAddress ? t('editShippingAddress') : t('addShippingAddress')}</h2>
              <div className={styles.addrFormGrid}>
                <div className={styles.addrFormGroup}>
                  <label className={styles.addrFormLabel}>{t('recipientName')} <span style={{ color: '#ff6b6b' }}>*</span></label>
                  <input className={styles.addrFormInput} placeholder={t('recipientNamePlaceholder')} value={addressForm.contact_name} onChange={e => updateAddrField('contact_name', e.target.value)} />
                </div>
                <div className={styles.addrFormGroup}>
                  <label className={styles.addrFormLabel}>{t('phone')} <span style={{ color: '#ff6b6b' }}>*</span></label>
                  <input className={styles.addrFormInput} placeholder={t('phonePlaceholder')} value={addressForm.phone} onChange={e => updateAddrField('phone', e.target.value)} />
                </div>
                <div className={styles.addrFormGroup}>
                  <label className={styles.addrFormLabel}>{t('email')}</label>
                  <input className={styles.addrFormInput} placeholder={t('emailPlaceholder')} value={addressForm.email} onChange={e => updateAddrField('email', e.target.value)} />
                </div>
                <div className={styles.addrFormGroup}>
                  <label className={styles.addrFormLabel}>{t('country')}</label>
                  <input className={styles.addrFormInput} placeholder={t('countryPlaceholder')} value={addressForm.country} onChange={e => updateAddrField('country', e.target.value)} />
                </div>
                <div className={styles.addrFormGroup}>
                  <label className={styles.addrFormLabel}>{t('state')}</label>
                  <input className={styles.addrFormInput} value={addressForm.province} onChange={e => updateAddrField('province', e.target.value)} />
                </div>
                <div className={styles.addrFormGroup}>
                  <label className={styles.addrFormLabel}>{t('city')}</label>
                  <input className={styles.addrFormInput} value={addressForm.city} onChange={e => updateAddrField('city', e.target.value)} />
                </div>
                <div className={styles.addrFormGroup}>
                  <label className={styles.addrFormLabel}>{t('district')}</label>
                  <input className={styles.addrFormInput} value={addressForm.district} onChange={e => updateAddrField('district', e.target.value)} />
                </div>
                <div className={styles.addrFormGroup}>
                  <label className={styles.addrFormLabel}>{t('postalCode')}</label>
                  <input className={styles.addrFormInput} value={addressForm.zip_code} onChange={e => updateAddrField('zip_code', e.target.value)} />
                </div>
                <div className={styles.addrFormGroupFull}>
                  <label className={styles.addrFormLabel}>{t('addressDetail')} <span style={{ color: '#ff6b6b' }}>*</span></label>
                  <textarea className={styles.addrFormTextarea} placeholder={t('addressDetailPlaceholder')} value={addressForm.address} onChange={e => updateAddrField('address', e.target.value)} />
                </div>
                <div className={styles.addrFormCheckRow}>
                  <input type="checkbox" id="addr_default" checked={addressForm.is_default} onChange={e => updateAddrField('is_default', e.target.checked)} style={{ accentColor: '#489CFF' }} />
                  <label htmlFor="addr_default" style={{ color: 'rgba(255,255,255,0.8)', fontSize: '15px', cursor: 'pointer' }}>{t('setDefaultAddress')}</label>
                </div>
              </div>
              <div className={styles.addrFormActions}>
                <button className={styles.addrCancelBtn} onClick={() => setShowAddressForm(false)}>{t('cancel')}</button>
                <button className={styles.addrSubmitBtn} onClick={handleSaveAddress} disabled={savingAddress}>
                  {savingAddress ? t('saving') : t('save')}
                </button>
              </div>
            </div>
          </div>
        )}

        {/* 支付信息展示（已发起支付，等待用户转账） */}
        {paymentInfo && (
          <div className={styles.sectionBox}>
            <div className={styles.sectionTitleRow}>
              <div className={styles.sectionBadge}>
                <span className={styles.sectionBadgeText}>{t('paymentInfo')}</span>
              </div>
              <span className={styles.sectionSubtitle}>{t('paymentInfoSubtitle')}</span>
            </div>

            <div className={styles.paymentInfoCard}>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{t('paymentMethod')}</span>
                <span className={styles.paymentInfoValue}>{paymentInfo.currency} / {paymentInfo.network}</span>
              </div>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{t('paymentAmountUSD')}</span>
                <span className={styles.paymentInfoValue}>${formatPrice(paymentInfo.amount_usd)}</span>
              </div>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{t('paymentAmount')}</span>
                <span className={styles.paymentInfoValueHighlight}>{paymentInfo.crypto_amount} {paymentInfo.currency}</span>
              </div>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{t('exchangeRate')}</span>
                <span className={styles.paymentInfoValue}>1 {paymentInfo.currency} ≈ ${paymentInfo.exchange_rate.toFixed(2)}</span>
              </div>
              <div className={styles.paymentInfoRow}>
                <span className={styles.paymentInfoLabel}>{t('paymentNo')}</span>
                <span className={styles.paymentInfoValue}>{paymentInfo.payment_no}</span>
              </div>
              <div className={styles.paymentInfoDivider} />

              <div className={styles.walletAddressSection}>
                <span className={styles.walletAddressLabel}>{t('recipientAddress')}</span>
                <div className={styles.walletAddressRow}>
                  <div className={styles.qrcodeWrap}>
                    <QRCodeSVG
                      value={paymentInfo.wallet_address}
                      size={140}
                      level="M"
                      bgColor="#ffffff"
                      fgColor="#000000"
                    />
                    <span className={styles.qrcodeHint}>{t('scanToPay')}</span>
                  </div>
                  <div className={styles.walletAddressRight}>
                    <div className={styles.walletAddressBox}>
                      <span className={styles.walletAddressText}>{paymentInfo.wallet_address}</span>
                      <button
                        className={styles.copyBtn}
                        onClick={() => {
                          navigator.clipboard.writeText(paymentInfo.wallet_address)
                          setAlertInfo({ title: t('alert'), message: t('addressCopied') })
                        }}
                      >
                        {t('copy')}
                      </button>
                    </div>
                    <p className={styles.walletAddressNote}>
                      {t('use')} <strong>{paymentInfo.currency}</strong> {t('via')} <strong>{paymentInfo.network}</strong> {t('networkTransferNote')}
                    </p>
                  </div>
                </div>
              </div>

              <div className={styles.paymentInfoDivider} />

              <div className={styles.paymentTips}>
                <p className={styles.paymentTipTitle}>{t('paymentTipsTitle')}</p>
                <ul className={styles.paymentTipList}>
                  <li>{t('paymentTip1')}</li>
                  <li>{t('paymentTip2')}</li>
                  <li>{t('paymentTip3')}</li>
                  <li>{t('paymentExpireTime', { time: formatDateTime(paymentInfo.expired_at) })}</li>
                </ul>
              </div>

              {paymentPolling && (
                <div className={styles.paymentWaiting}>
                  <div className={styles.paymentSpinner} />
                  <span>{t('paymentWaiting')}</span>
                </div>
              )}
            </div>
          </div>
        )}

        {/* 支付方式选择（仅待支付且未发起支付时显示） */}
        {isPending && !paymentInfo && (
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
                        onChange={() => {
                          setSelectedCrypto(method.currency)
                          setSelectedNetwork(networks[0] || '')
                        }}
                      />
                      <div className={`${styles.paymentIcon} ${styles[method.icon_class] || ''}`}>
                        {method.icon}
                      </div>
                      <span className={styles.paymentName}>{method.name}</span>
                      {method.rate_desc && <span className={styles.paymentRate}>{method.rate_desc}</span>}
                      {selectedCrypto === method.currency && (
                        <div className={styles.paymentAmount}>
                          <span className={styles.paymentAmountLabel}>{t('paymentAmount')}</span>
                          <span className={styles.paymentAmountValue}>{cryptoDisplayAmount}</span>
                          <span className={styles.paymentAmountUnit}>{method.currency}</span>
                        </div>
                      )}
                    </div>

                    {selectedCrypto === method.currency && hasNetworks && (
                      <div className={styles.networkSection}>
                        <p className={styles.networkLabel}>{t('selectNetwork')}</p>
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
                          <p>{t('networkNote1')}</p>
                          <p>{t('networkNote2')}</p>
                        </div>
                      </div>
                    )}
                  </div>
                )
              })
            )}
          </div>
        )}

        {/* 订单详情 */}
        <div className={styles.sectionBox}>
          <div className={styles.sectionTitleRow}>
            <div className={styles.sectionBadge}>
              <span className={styles.sectionBadgeText}>{t('orderDetails')}</span>
            </div>
          </div>

          {/* 在线矿机 */}
          {hostedItems.length > 0 && (
            <div className={styles.orderSection}>
              <div className={styles.orderSectionHeader}>
                <h3 className={styles.orderSectionTitle}>{t('onlineMiners')}（{hostedItems.length}）</h3>
              </div>
              <div className={styles.orderTable}>
                <div className={`${styles.orderTableHeader} ${styles.gridOnline}`}>
                  <span></span>
                  <span>{tc('product')}</span>
                  <span>{tc('spec')}</span>
                  <span>{t('hostingRegion')}</span>
                  <span>{t('electricityPrice')}</span>
                  <span>{tc('unitPrice')}</span>
                  <span>{tc('quantity')}</span>
                </div>
                {hostedItems.map((item) => (
                  <div key={item.id} className={`${styles.orderTableRow} ${styles.gridOnline}`}>
                    <div className={styles.productImage}>
                      <Image src={getImageSrc(item.product_image)} alt={item.product_name} width={100} height={100} className={styles.productImg} />
                    </div>
                    <span className={styles.cellText}>{item.product_name}</span>
                    <span className={styles.cellText}>{item.product_spec || '-'}</span>
                    <span className={styles.cellText}>{item.region || '-'}</span>
                    <span className={styles.cellText}>{item.elec_price || '-'}</span>
                    <div className={styles.priceCell}>
                      <span className={styles.priceValue}>${formatPrice(item.unit_price)}</span>
                      <span className={styles.priceUnit}>/{t('unit')}</span>
                    </div>
                    <span className={styles.quantityText}>{item.quantity}</span>
                  </div>
                ))}
                <div className={styles.orderTableFooter}>
                  <div className={styles.footerLeft}>
                    <span>{t('selectedItems')}</span>
                    <span className={styles.footerCount}>{hostedItems.reduce((s, i) => s + i.quantity, 0)}</span>
                  </div>
                  <div className={styles.footerRight}>
                    <span className={styles.footerLabel}>{tc('subtotal')}：</span>
                    <span className={styles.footerTotal}>${formatPrice(hostedSubtotal)}</span>
                  </div>
                </div>
              </div>
            </div>
          )}

          {/* 托管费 */}
          {hostingFeeItems.length > 0 && (
            <div className={styles.orderSection}>
              <div className={styles.orderSectionHeader}>
                <h3 className={styles.orderSectionTitle}>{t('hostingFee')}（{hostingFeeItems.length}）</h3>
              </div>
              <div className={styles.orderTable}>
                <div className={`${styles.orderTableHeader} ${styles.gridDirect}`}>
                  <span></span>
                  <span>{tc('product')}</span>
                  <span>{tc('spec')}</span>
                  <span>{t('hostingFeeUnit')}</span>
                  <span>{tc('unitPrice')}</span>
                  <span>{tc('quantity')}</span>
                </div>
                {hostingFeeItems.map((item) => (
                  <div key={item.id} className={`${styles.orderTableRow} ${styles.gridDirect}`}>
                    <div className={styles.productImage}>
                      <Image src={getImageSrc(item.product_image)} alt={item.product_name} width={100} height={100} className={styles.productImg} />
                    </div>
                    <span className={styles.cellText}>{item.product_name}</span>
                    <span className={styles.cellText}>{item.product_spec || '-'}</span>
                    <span className={styles.cellText}>{item.hosting_fee || '-'}</span>
                    <div className={styles.priceCell}>
                      <span className={styles.priceValue}>${formatPrice(item.unit_price)}</span>
                    </div>
                    <span className={styles.quantityText}>{item.quantity}</span>
                  </div>
                ))}
                <div className={styles.orderTableFooter}>
                  <div className={styles.footerLeft}>
                    <span>{t('selectedItems')}</span>
                    <span className={styles.footerCount}>{hostingFeeItems.reduce((s, i) => s + i.quantity, 0)}</span>
                  </div>
                  <div className={styles.footerRight}>
                    <span className={styles.footerLabel}>{tc('subtotal')}：</span>
                    <span className={styles.footerTotal}>${formatPrice(hostingSubtotal)}</span>
                  </div>
                </div>
              </div>
            </div>
          )}

          {/* 矿机直购 */}
          {directItems.length > 0 && (
            <div className={styles.orderSection}>
              <div className={styles.orderSectionHeader}>
                <h3 className={styles.orderSectionTitle}>{t('directPurchase')}（{directItems.length}）</h3>
              </div>
              <div className={styles.orderTable}>
                <div className={`${styles.orderTableHeader} ${styles.gridDirect}`}>
                  <span></span>
                  <span>{tc('product')}</span>
                  <span>{tc('spec')}</span>
                  <span>{t('deliveryTime')}</span>
                  <span>{tc('unitPrice')}</span>
                  <span>{tc('quantity')}</span>
                </div>
                {directItems.map((item) => (
                  <div key={item.id} className={`${styles.orderTableRow} ${styles.gridDirect}`}>
                    <div className={styles.productImage}>
                      <Image src={getImageSrc(item.product_image)} alt={item.product_name} width={100} height={100} className={styles.productImg} />
                    </div>
                    <span className={styles.cellText}>{item.product_name}</span>
                    <span className={styles.cellText}>{item.product_spec || '-'}</span>
                    <span className={styles.cellText}>{item.delivery_time || 'Spot'}</span>
                    <div className={styles.priceCell}>
                      <span className={styles.priceValue}>${formatPrice(item.unit_price)}</span>
                      <span className={styles.priceUnit}>/{t('unit')}</span>
                    </div>
                    <span className={styles.quantityText}>{item.quantity}</span>
                  </div>
                ))}
                <div className={styles.orderTableFooter}>
                  <div className={styles.footerLeft}>
                    <span>{t('selectedItems')}</span>
                    <span className={styles.footerCount}>{directItems.reduce((s, i) => s + i.quantity, 0)}</span>
                  </div>
                  <div className={styles.footerRight}>
                    <span className={styles.footerLabel}>{tc('subtotal')}：</span>
                    <span className={styles.footerTotal}>${formatPrice(directSubtotal)}</span>
                  </div>
                </div>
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
    </div>
  )
}

export default function OrderPage() {
  return (
    <Suspense fallback={
      <div className={styles.page}>
        <div className={styles.container}>
          <div style={{ textAlign: 'center', padding: '100px 0', color: 'rgba(255,255,255,0.7)' }}>loading...</div>
        </div>
      </div>
    }>
      <OrderPageContent />
    </Suspense>
  )
}
