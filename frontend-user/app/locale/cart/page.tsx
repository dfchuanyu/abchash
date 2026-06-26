'use client'

import { useState, useEffect, useMemo, useCallback, useRef } from 'react'
import Image from 'next/image'
import { useRouter } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { cartApi, orderApi, couponApi } from '@/lib/api'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'

import { formatPrice, parseAmount } from '@/lib/format'
// ===== 类型定义 =====

interface CartItemData {
  id: number
  user_id: number
  product_type: string
  product_id: number
  quantity: number
  snapshot_name: string
  snapshot_image: string
  snapshot_spec: string
  snapshot_price: number
  snapshot_region: string
  snapshot_elec_price: string
  snapshot_delivery_time: string
  snapshot_shipping_from: string
  created_at: string
  updated_at: string
  selected: boolean
}

interface CouponData {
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

interface UserCouponData {
  id: number
  user_id: number
  coupon_id: number
  order_id: number | null
  status: string
  expired_at: string
  created_at: string
  coupon: CouponData | null
}

// ===== 辅助函数 =====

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


function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}.${m}.${day}`
}

// ===== 每页显示优惠券数 =====
const COUPONS_PER_PAGE = 4

export default function CartPage() {
  const t = useTranslations('cart')
  const tc = useTranslations('common')
  const router = useRouter()
  const locale = useLocale()

  const [items, setItems] = useState<CartItemData[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [updatingIds, setUpdatingIds] = useState<Set<number>>(new Set())
  const [checkingOut, setCheckingOut] = useState(false)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  // ===== 优惠券状态 =====
  const [userCoupons, setUserCoupons] = useState<UserCouponData[]>([])
  const [couponsLoading, setCouponsLoading] = useState(false)
  // 每个 section 可以独立选择一张优惠券，key = product_type
  const [selectedCoupons, setSelectedCoupons] = useState<Record<string, UserCouponData | null>>({
    hosted: null,
    hosting_fee: null,
    direct: null,
  })
  // 优惠券弹窗状态：记录哪个 section 的弹窗打开
  const [openCouponPopup, setOpenCouponPopup] = useState<string | null>(null)
  // 弹窗分页
  const [couponPages, setCouponPages] = useState<Record<string, number>>({
    hosted: 1,
    hosting_fee: 1,
    direct: 1,
  })

  // refs for positioning
  const couponTriggerRefs = useRef<Record<string, HTMLDivElement | null>>({})

  // ===== 加载购物车数据 =====
  const fetchCart = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await cartApi.get()
      const data = res.data?.data || res.data || {}
      const allItems: CartItemData[] = []
      const types = ['hosted', 'direct', 'hosting_fee']
      for (const type of types) {
        const typeItems = data[type] || []
        for (const item of typeItems) {
          allItems.push({ ...item, selected: true })
        }
      }
      setItems(allItems)
    } catch (err: any) {
      console.error('Failed to fetch cart:', err)
      if (err.response?.status === 401) {
        router.push(`/${locale}/login`)
        return
      }
      setError(tc('loadCartFailed'))
    } finally {
      setLoading(false)
    }
  }, [router])

  // ===== 加载用户可用优惠券 =====
  const fetchCoupons = useCallback(async () => {
    setCouponsLoading(true)
    try {
      const res = await couponApi.list({ status: 'available' })
      const data = res.data?.data || []
      setUserCoupons(data)
    } catch (err: any) {
      console.error('Failed to fetch coupons:', err)
    } finally {
      setCouponsLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchCart()
    fetchCoupons()
  }, [fetchCart, fetchCoupons])

  // ===== 按类型分组 =====
  const hostedItems = useMemo(() => items.filter(i => i.product_type === 'hosted'), [items])
  const directItems = useMemo(() => items.filter(i => i.product_type === 'direct'), [items])
  const hostingFeeItems = useMemo(() => items.filter(i => i.product_type === 'hosting_fee'), [items])

  // ===== 选中逻辑 =====
  const toggleSelect = (id: number) => {
    setItems(prev => prev.map(item =>
      item.id === id ? { ...item, selected: !item.selected } : item
    ))
  }

  const toggleSelectAllByType = (type: string) => {
    const typeItems = items.filter(i => i.product_type === type)
    const allSelected = typeItems.every(i => i.selected)
    setItems(prev => prev.map(item =>
      item.product_type === type ? { ...item, selected: !allSelected } : item
    ))
  }

  const allItemsSelected = items.length > 0 && items.every(i => i.selected)

  const toggleAllItems = () => {
    const newVal = !allItemsSelected
    setItems(prev => prev.map(i => ({ ...i, selected: newVal })))
  }

  // ===== 数量更新 =====
  const updateQuantity = async (id: number, newQty: number) => {
    if (newQty < 1 || isNaN(newQty)) return
    setUpdatingIds(prev => new Set(prev).add(id))
    try {
      await cartApi.update(id, newQty)
      setItems(prev => prev.map(item =>
        item.id === id ? { ...item, quantity: newQty } : item
      ))
    } catch (err: any) {
      console.error('Failed to update quantity:', err)
      setAlertInfo({ title: t('alert'), message: err.response?.data?.error || t('updateQuantityFailed') })
    } finally {
      setUpdatingIds(prev => {
        const next = new Set(prev)
        next.delete(id)
        return next
      })
    }
  }

  // ===== 输入框直接修改数量 =====
  const handleQtyInputChange = (id: number, val: string) => {
    const num = parseInt(val, 10)
    if (val === '' || isNaN(num)) {
      setItems(prev => prev.map(item =>
        item.id === id ? { ...item, quantity: 0 } : item
      ))
      return
    }
    if (num >= 1) {
      setItems(prev => prev.map(item =>
        item.id === id ? { ...item, quantity: num } : item
      ))
    }
  }

  const handleQtyInputBlur = (id: number, currentQty: number) => {
    const qty = currentQty < 1 ? 1 : currentQty
    updateQuantity(id, qty)
  }

  // ===== 删除单个 =====
  const removeItem = async (id: number) => {
    setUpdatingIds(prev => new Set(prev).add(id))
    try {
      await cartApi.remove(id)
      setItems(prev => prev.filter(item => item.id !== id))
    } catch (err: any) {
      console.error('Failed to remove item:', err)
      setAlertInfo({ title: t('alert'), message: err.response?.data?.error || t('removeItemFailed') })
    } finally {
      setUpdatingIds(prev => {
        const next = new Set(prev)
        next.delete(id)
        return next
      })
    }
  }

  // ===== 价格计算 =====
  const calcSubtotal = (typeItems: CartItemData[]) => {
    return typeItems.filter(i => i.selected).reduce((sum, i) => sum + i.snapshot_price * i.quantity, 0)
  }

  const calcSelectedCount = (typeItems: CartItemData[]) => {
    return typeItems.filter(i => i.selected).length
  }

  const hostedSubtotal = useMemo(() => calcSubtotal(hostedItems), [hostedItems])
  const directSubtotal = useMemo(() => calcSubtotal(directItems), [directItems])
  const hostingSubtotal = useMemo(() => calcSubtotal(hostingFeeItems), [hostingFeeItems])

  const totalSelectedCount = items.filter(i => i.selected).length

  // ===== 优惠券逻辑 =====

  // 获取某个 section 可用的优惠券列表
  const getApplicableCoupons = useCallback((sectionType: string) => {
    return userCoupons.filter(uc => {
      if (!uc.coupon) return false
      const cp = uc.coupon
      // 按 product_type 过滤：空 = 通用，否则匹配
      if (cp.product_type && cp.product_type !== sectionType) {
        // hosting_fee 类型的商品也可以使用 service 类型的优惠券
        if (!(sectionType === 'hosting_fee' && cp.type === 'service')) {
          return false
        }
      }
      return true
    })
  }, [userCoupons])

  // 获取某 section 的小计金额
  const getSectionSubtotal = useCallback((sectionType: string): number => {
    switch (sectionType) {
      case 'hosted': return hostedSubtotal
      case 'direct': return directSubtotal
      case 'hosting_fee': return hostingSubtotal
      default: return 0
    }
  }, [hostedSubtotal, directSubtotal, hostingSubtotal])

  // 检查优惠券是否满足最低消费
  const isCouponEligible = useCallback((coupon: CouponData, sectionType: string): boolean => {
    if (!coupon.min_spend || coupon.min_spend <= 0) return true
    return getSectionSubtotal(sectionType) >= coupon.min_spend
  }, [getSectionSubtotal])

  // 选择优惠券
  const selectCoupon = (sectionType: string, uc: UserCouponData) => {
    setSelectedCoupons(prev => ({ ...prev, [sectionType]: uc }))
    setOpenCouponPopup(null)
  }

  // 取消选择优惠券
  const removeCoupon = (sectionType: string) => {
    setSelectedCoupons(prev => ({ ...prev, [sectionType]: null }))
  }

  // 计算总折扣
  const totalDiscount = useMemo(() => {
    let discount = 0
    for (const key of ['hosted', 'hosting_fee', 'direct']) {
      const uc = selectedCoupons[key]
      if (uc?.coupon) {
        discount += uc.coupon.amount
      }
    }
    return discount
  }, [selectedCoupons])

  const grandTotal = hostedSubtotal + directSubtotal + hostingSubtotal - totalDiscount

  // 分页计算
  const getPaginatedCoupons = useCallback((sectionType: string) => {
    const applicable = getApplicableCoupons(sectionType)
    const page = couponPages[sectionType] || 1
    const start = (page - 1) * COUPONS_PER_PAGE
    const end = start + COUPONS_PER_PAGE
    return {
      coupons: applicable.slice(start, end),
      total: applicable.length,
      totalPages: Math.ceil(applicable.length / COUPONS_PER_PAGE),
      currentPage: page,
    }
  }, [getApplicableCoupons, couponPages])

  const setCouponPage = (sectionType: string, page: number) => {
    setCouponPages(prev => ({ ...prev, [sectionType]: page }))
  }

  // 关闭弹窗
  const closeCouponPopup = useCallback(() => {
    setOpenCouponPopup(null)
  }, [])

  // ===== 结算 =====
  const handleCheckout = async () => {
    const selectedIds = items.filter(i => i.selected).map(i => i.id)
    if (selectedIds.length === 0) {
      setAlertInfo({ title: t('alert'), message: t('selectItemsToCheckout') })
      return
    }
    setCheckingOut(true)
    try {
      // 收集选中的优惠券 ID
      const couponIds: number[] = []
      for (const key of ['hosted', 'hosting_fee', 'direct']) {
        const uc = selectedCoupons[key]
        if (uc) {
          couponIds.push(uc.id)
        }
      }

      const res = await orderApi.create({
        cart_item_ids: selectedIds,
        coupon_id: couponIds.length > 0 ? couponIds[0] : undefined,
      })
      const orderData = res.data?.data
      if (orderData?.id) {
        // 跳转到订单确认/支付页面
        router.push(`/${locale}/order?id=${orderData.id}`)
      }
    } catch (err: any) {
      console.error('Failed to create order:', err)
      const errorCode = err.response?.data?.error_code
      const errorMessage = errorCode === 'shippingAddressRequired'
        ? t('shippingAddressRequired')
        : errorCode === 'shippingAddressInvalid'
          ? t('shippingAddressInvalid')
          : err.response?.data?.error || t('createOrderFailed')
      setAlertInfo({ title: t('alert'), message: errorMessage })
    } finally {
      setCheckingOut(false)
    }
  }

  // ===== 渲染数量选择器 =====
  const renderQtySelector = (item: CartItemData, isUpdating: boolean) => (
    <div className={styles.qtyWrapper}>
      <div className={styles.quantitySelector}>
        <button
          className={`${styles.qtyBtn} ${item.quantity > 1 ? styles.qtyBtnActive : styles.qtyBtnMinus}`}
          onClick={() => updateQuantity(item.id, item.quantity - 1)}
          disabled={item.quantity <= 1 || isUpdating}
        >
          <svg width="16" height="2" viewBox="0 0 16 2" fill="none">
            <rect width="16" height="2" rx="1" fill="#d9d9d9" />
          </svg>
        </button>
        <input
          type="text"
          className={styles.qtyInput}
          value={isUpdating ? '...' : (item.quantity === 0 ? '' : item.quantity)}
          onChange={(e) => handleQtyInputChange(item.id, e.target.value)}
          onBlur={() => handleQtyInputBlur(item.id, item.quantity)}
          onKeyDown={(e) => { if (e.key === 'Enter') handleQtyInputBlur(item.id, item.quantity) }}
          disabled={isUpdating}
        />
        <button
          className={`${styles.qtyBtn} ${styles.qtyBtnPlus}`}
          onClick={() => updateQuantity(item.id, item.quantity + 1)}
          disabled={isUpdating}
        >
          <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
            <rect x="0" y="7" width="16" height="2" rx="1" fill="#d9d9d9" />
            <rect x="7" y="0" width="2" height="16" rx="1" fill="#d9d9d9" />
          </svg>
        </button>
      </div>
      <button
        className={styles.rowDeleteBtn}
        onClick={() => removeItem(item.id)}
        disabled={isUpdating}
        title={tc('delete')}
      >
        <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
          <path d="M1 1L13 13M13 1L1 13" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
        </svg>
      </button>
    </div>
  )

  // ===== 渲染优惠券弹窗 =====
  const renderCouponPopup = (sectionType: string) => {
    if (openCouponPopup !== sectionType) return null

    const { coupons, total, totalPages, currentPage } = getPaginatedCoupons(sectionType)
    const selected = selectedCoupons[sectionType]

    return (
      <>
        {/* 点击外部关闭 */}
        <div className={styles.couponPopupOverlay} onClick={closeCouponPopup} />
        <div className={styles.couponPopup}>
          <div className={styles.couponPopupArrow} />
          <div className={styles.couponPopupList}>
            {couponsLoading ? (
              <div className={styles.couponEmpty}>{tc('loading')}</div>
            ) : total === 0 ? (
              <div className={styles.couponEmpty}>{t('noCoupons')}</div>
            ) : (
              coupons.map((uc) => {
                const cp = uc.coupon
                if (!cp) return null
                const eligible = isCouponEligible(cp, sectionType)
                const isSelected = selected?.id === uc.id

                return (
                  <div
                    key={uc.id}
                    className={`${styles.couponCard} ${!eligible ? styles.couponCardDisabled : ''} ${isSelected ? styles.couponCardSelected : ''}`}
                  >
                    {/* 左侧金额 */}
                    <div className={styles.couponAmount}>
                      <span className={styles.couponAmountValue}>${cp.amount}</span>
                    </div>
                    {/* 中间信息 */}
                    <div className={styles.couponInfo}>
                      <div className={styles.couponInfoTop}>
                        <span className={styles.couponName}>{cp.name || t('couponTitle')}</span>
                        <span className={styles.couponMinSpend}>
                          {cp.min_spend > 0 ? `${tc('fullXAvailable', { minSpend: cp.min_spend })}` : ''}
                        </span>
                      </div>
                      <div className={styles.couponInfoBottom}>
                        {cp.scope && (
                          <span className={styles.couponScope}>{tc('applicableScope', { scope: cp.scope })}</span>
                        )}
                        <span className={styles.couponDate}>
                          {formatDate(cp.start_date)}-{formatDate(cp.end_date)}
                        </span>
                      </div>
                    </div>
                    {/* 右侧操作 */}
                    <div className={styles.couponActions}>
                      <button className={styles.couponRulesLink} title={tc('viewRules')}>
                        {t('couponRules')}
                        <svg width="11" height="11" viewBox="0 0 11 11" fill="none">
                          <circle cx="5.5" cy="5.5" r="5" stroke="#489CFF" />
                          <text x="5.5" y="8.5" textAnchor="middle" fontSize="8" fill="#489CFF">i</text>
                        </svg>
                      </button>
                      {isSelected ? (
                        <button
                          className={`${styles.couponUseBtn} ${styles.couponUseBtnSelected}`}
                          onClick={() => removeCoupon(sectionType)}
                        >
                          {t('couponSelected')}
                        </button>
                      ) : (
                        <button
                          className={`${styles.couponUseBtn} ${!eligible ? styles.couponUseBtnDisabled : ''}`}
                          onClick={() => eligible && selectCoupon(sectionType, uc)}
                          disabled={!eligible}
                        >
                          {t('couponUseNow')}
                        </button>
                      )}
                    </div>
                  </div>
                )
              })
            )}
          </div>
          {/* 分页 */}
          {totalPages > 1 && (
            <div className={styles.couponPagination}>
              <button
                className={styles.couponPageBtn}
                disabled={currentPage <= 1}
                onClick={() => setCouponPage(sectionType, currentPage - 1)}
              >
                &lt;
              </button>
              {Array.from({ length: totalPages }, (_, i) => i + 1).map(page => (
                <button
                  key={page}
                  className={`${styles.couponPageBtn} ${page === currentPage ? styles.couponPageBtnActive : ''}`}
                  onClick={() => setCouponPage(sectionType, page)}
                >
                  {page}
                </button>
              ))}
              <button
                className={styles.couponPageBtn}
                disabled={currentPage >= totalPages}
                onClick={() => setCouponPage(sectionType, currentPage + 1)}
              >
                &gt;
              </button>
            </div>
          )}
        </div>
      </>
    )
  }

  // ===== 渲染优惠券选择区域（footer center） =====
  const renderCouponSelector = (sectionType: string, label: string) => {
    const selected = selectedCoupons[sectionType]

    return (
      <div
        className={styles.couponTriggerWrapper}
        ref={(el) => { couponTriggerRefs.current[sectionType] = el }}
      >
        <div className={styles.footerCenter}>
          <span>{label}</span>
          {selected && selected.coupon ? (
            <div className={styles.couponSelectedInfo}>
              <span className={styles.couponSelectedAmount}>
                {t('reduce')} ${formatPrice(selected.coupon.amount)}
              </span>
              <button
                className={styles.couponRemoveBtn}
                onClick={(e) => {
                  e.stopPropagation()
                  removeCoupon(sectionType)
                }}
                title={t('couponRemove')}
              >
                ✕
              </button>
              <button
                className={styles.couponSelect}
                onClick={() => setOpenCouponPopup(openCouponPopup === sectionType ? null : sectionType)}
              >
                ▾
              </button>
            </div>
          ) : (
            <button
              className={styles.couponSelect}
              onClick={() => setOpenCouponPopup(openCouponPopup === sectionType ? null : sectionType)}
            >
              {t('selectCouponPlaceholder')} ▾
            </button>
          )}
        </div>
        {renderCouponPopup(sectionType)}
      </div>
    )
  }

  // ===== Loading =====
  if (loading) {
    return (
      <div className={styles.page}>
        <div className={styles.container}>
          <h1 className={styles.pageTitle}>{t('title')}</h1>
          <div className={styles.loadingState}>
            <div className={styles.spinner} />
            <p>{tc('loading')}</p>
          </div>
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div className={styles.page}>
        <div className={styles.container}>
          <h1 className={styles.pageTitle}>{t('title')}</h1>
          <div className={styles.emptyState}>
            <p>{error}</p>
            <button className={styles.retryBtn} onClick={fetchCart}>{tc('retry')}</button>
          </div>
        </div>
      </div>
    )
  }

  if (items.length === 0) {
    return (
      <div className={styles.page}>
        <div className={styles.container}>
          <h1 className={styles.pageTitle}>{t('title')}</h1>
          <div className={styles.emptyState}>
            <p className={styles.emptyText}>{tc('cartEmpty')}</p>
            <button className={styles.retryBtn} onClick={() => router.push(`/${locale}/miners`)}>{tc('goShop')}</button>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className={styles.page}>
      <div className={styles.container}>
        <h1 className={styles.pageTitle}>{t('title')}</h1>

        {/* ===== 在线矿机 (hosted) ===== */}
        {hostedItems.length > 0 && (
          <div className={styles.section}>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>{t('onlineMiners')}（{hostedItems.length}）</h2>
              <button className={styles.sectionToggle}>▾</button>
            </div>
            <div className={styles.cartTable}>
              <div className={`${styles.tableHeader} ${styles.headerOnline}`}>
                <label className={styles.checkAllCell}>
                  <input
                    type="checkbox"
                    className={styles.checkboxInput}
                    checked={hostedItems.every(i => i.selected)}
                    onChange={() => toggleSelectAllByType('hosted')}
                  />
                  <span>{tc('selectAll')}</span>
                </label>
                <span>{tc('product')}</span>
                <span>{tc('spec')}</span>
                <span>{t('hostingRegion')}</span>
                <span>{t('electricityPrice')}</span>
                <span>{tc('unitPrice')}</span>
                <span>{tc('quantity')}</span>
              </div>
              {hostedItems.map((item) => {
                const isUpdating = updatingIds.has(item.id)
                return (
                  <div key={item.id} className={`${styles.tableRow} ${styles.rowOnline}`}>
                    <div className={styles.checkboxCell}>
                      <input
                        type="checkbox"
                        className={styles.checkboxInput}
                        checked={item.selected}
                        onChange={() => toggleSelect(item.id)}
                      />
                    </div>
                    <div className={styles.productCell}>
                      <div className={styles.productImage}>
                        <Image src={getImageSrc(item.snapshot_image)} alt={item.snapshot_name || ''} width={120} height={120} className={styles.productImg} />
                      </div>
                      <span className={styles.productName}>{item.snapshot_name || '-'}</span>
                    </div>
                    <span className={styles.cellText}>{item.snapshot_spec || '-'}</span>
                    <span className={styles.cellText}>{item.snapshot_region || '-'}</span>
                    <span className={styles.cellText}>${parseAmount(item.snapshot_elec_price).toFixed(4)}/kWh</span>
                    <div className={styles.priceCell}>
                      <span className={styles.priceValue}>${formatPrice(item.snapshot_price)}</span>
                      <span className={styles.priceUnit}>{tc('perUnit')}</span>
                    </div>
                    {renderQtySelector(item, isUpdating)}
                  </div>
                )
              })}
              <div className={styles.tableFooter}>
                <div className={styles.footerLeft}>
                  <span>{t('selectedItems')}：</span>
                  <span className={styles.footerCount}>{calcSelectedCount(hostedItems)}</span>
                </div>
                {renderCouponSelector('hosted', t('selectCoupon'))}
                <div className={styles.footerRight}>
                  <span className={styles.footerLabel}>{tc('subtotal')}：</span>
                  <span className={styles.footerTotal}>${formatPrice(hostedSubtotal)}</span>
                </div>
              </div>
            </div>
          </div>
        )}

        {/* ===== 托管费 (hosting_fee) ===== */}
        {hostingFeeItems.length > 0 && (
          <div className={styles.section}>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>{t('hostingFee')}（{hostingFeeItems.length}）</h2>
              <button className={styles.sectionToggle}>▾</button>
            </div>
            <div className={styles.cartTable}>
              <div className={`${styles.tableHeader} ${styles.headerHosting}`}>
                <label className={styles.checkAllCell}>
                  <input
                    type="checkbox"
                    className={styles.checkboxInput}
                    checked={hostingFeeItems.every(i => i.selected)}
                    onChange={() => toggleSelectAllByType('hosting_fee')}
                  />
                  <span>{tc('selectAll')}</span>
                </label>
                <span>{tc('product')}</span>
                <span>{t('hostingUnitPrice')}</span>
                <span>{tc('quantity')}</span>
                <span>{t('unitPriceSubtotal')}</span>
              </div>
              {hostingFeeItems.map((item) => {
                const isUpdating = updatingIds.has(item.id)
                return (
                  <div key={item.id} className={`${styles.tableRow} ${styles.rowHosting}`}>
                    <div className={styles.checkboxCell}>
                      <input
                        type="checkbox"
                        className={styles.checkboxInput}
                        checked={item.selected}
                        onChange={() => toggleSelect(item.id)}
                      />
                    </div>
                    <div className={styles.productCell}>
                      <div className={styles.productImage}>
                        <Image src={getImageSrc(item.snapshot_image)} alt={item.snapshot_name || ''} width={120} height={120} className={styles.productImg} />
                      </div>
                      <span className={styles.productName}>{item.snapshot_name || '-'}</span>
                    </div>
                    <span className={styles.cellText}>${parseAmount(item.snapshot_elec_price).toFixed(4)}/kWh</span>
                    {renderQtySelector(item, isUpdating)}
                    <div className={styles.priceCell}>
                      <span className={styles.hostingSubtotalValue}>${formatPrice(item.snapshot_price * item.quantity)}</span>
                    </div>
                  </div>
                )
              })}
              <div className={styles.tableFooter}>
                <div className={styles.footerLeft}>
                  <span>{t('selectedItems')}：</span>
                  <span className={styles.footerCount}>{calcSelectedCount(hostingFeeItems)}</span>
                </div>
                {renderCouponSelector('hosting_fee', t('couponUsage'))}
                <div className={styles.footerRight}>
                  <span className={styles.footerLabel}>{tc('subtotal')}：</span>
                  <span className={styles.footerTotal}>${formatPrice(hostingSubtotal)}</span>
                </div>
              </div>
            </div>
          </div>
        )}

        {/* ===== 矿机直购 (direct) ===== */}
        {directItems.length > 0 && (
          <div className={styles.section}>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>{t('directPurchase')}（{directItems.length}）</h2>
              <button className={styles.sectionToggle}>▾</button>
            </div>
            <div className={styles.cartTable}>
              <div className={`${styles.tableHeader} ${styles.headerDirect}`}>
                <label className={styles.checkAllCell}>
                  <input
                    type="checkbox"
                    className={styles.checkboxInput}
                    checked={directItems.every(i => i.selected)}
                    onChange={() => toggleSelectAllByType('direct')}
                  />
                  <span>{tc('selectAll')}</span>
                </label>
                <span>{tc('product')}</span>
                <span>{tc('spec')}</span>
                <span>{t('deliveryTime')}</span>
                <span>{t('shippingFrom')}</span>
                <span>{tc('unitPrice')}</span>
                <span>{tc('quantity')}</span>
              </div>
              {directItems.map((item) => {
                const isUpdating = updatingIds.has(item.id)
                return (
                  <div key={item.id} className={`${styles.tableRow} ${styles.rowDirect}`}>
                    <div className={styles.checkboxCell}>
                      <input
                        type="checkbox"
                        className={styles.checkboxInput}
                        checked={item.selected}
                        onChange={() => toggleSelect(item.id)}
                      />
                    </div>
                    <div className={styles.productCell}>
                      <div className={styles.productImage}>
                        <Image src={getImageSrc(item.snapshot_image)} alt={item.snapshot_name || ''} width={120} height={120} className={styles.productImg} />
                      </div>
                      <span className={styles.productName}>{item.snapshot_name || '-'}</span>
                    </div>
                    <span className={styles.cellText}>{item.snapshot_spec || '-'}</span>
                    <span className={styles.cellText}>{item.snapshot_delivery_time || '-'}</span>
                    <span className={styles.cellText}>{item.snapshot_shipping_from || '-'}</span>
                    <div className={styles.priceCell}>
                      <span className={styles.priceValue}>${formatPrice(item.snapshot_price)}</span>
                      <span className={styles.priceUnit}>{tc('perUnit')}</span>
                    </div>
                    {renderQtySelector(item, isUpdating)}
                  </div>
                )
              })}
              <div className={styles.tableFooter}>
                <div className={styles.footerLeft}>
                  <span>{t('selectedItems')}：</span>
                  <span className={styles.footerCount}>{calcSelectedCount(directItems)}</span>
                </div>
                {renderCouponSelector('direct', t('couponUsage'))}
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

        {/* ===== Bottom Bar ===== */}
        <div className={styles.bottomBar}>
        <div className={styles.bottomLeft}>
          <label className={styles.bottomCheckAll}>
            <input
              type="checkbox"
              className={styles.checkboxInput}
              checked={allItemsSelected}
              onChange={toggleAllItems}
            />
            <span>{tc('selectAll')}</span>
          </label>
          <span className={styles.bottomSelected}>
            {t('selected')} <span className={styles.bottomSelectedCount}>{totalSelectedCount}</span> {t('itemsCount')}
          </span>
        </div>
        <div className={styles.bottomCenter}>
          <span>{t('discountTotal')}：</span>
          <span className={styles.bottomDiscount}>${formatPrice(totalDiscount)}</span>
        </div>
        <div className={styles.bottomRight}>
          <div className={styles.bottomTotal}>
            <span className={styles.bottomTotalLabel}>{tc('total')}：</span>
            <span className={styles.bottomTotalPrice}>${formatPrice(grandTotal)}</span>
          </div>
          <button
            className={styles.checkoutButton}
            onClick={handleCheckout}
            disabled={totalSelectedCount === 0 || checkingOut}
          >
            {checkingOut ? tc('processing') : t('checkout')}
          </button>
        </div>
        </div>
      </div>
    </div>
  )
}
