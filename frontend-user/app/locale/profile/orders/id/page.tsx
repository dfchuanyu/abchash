 'use client'
 
 import { useState, useEffect, useCallback } from 'react'
 import { Link } from '@/i18n/navigation'
 import { useSearchParams, useRouter } from 'next/navigation'
 import { useTranslations, useLocale } from 'next-intl'
 import { orderApi } from '@/lib/api'
 import { QRCodeSVG } from 'qrcode.react'
 import styles from './page.module.css'
 import Alert from '@/app/components/Alert'
 
 interface OrderItemData {
   id: number
   product_type: string
   product_name: string
   product_image: string
   product_spec: string
   unit_price: number
   quantity: number
   subtotal: number
   region: string
   shipping_from: string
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
   paid_at?: string
 }
 
 interface OrderDetailData {
   id: number
   order_no: string
   status: string
   total_amount: number
   discount_amount: number
   shipping_fee: number
   payable_amount: number
   payment_method: string
   payment_network: string
   shipping_name: string
   shipping_phone: string
   shipping_address: string
   shipping_zip_code: string
   shipping_company: string
   tracking_no: string
   item_count: number
   created_at: string
   items: OrderItemData[]
   payments?: OrderPaymentData[]
 }
 
 const BADGE_CLASS_MAP: Record<string, string> = {
   pending: styles.badgePending,
   paid: styles.badgePaid,
   processing: styles.badgeProcessing,
   shipping: styles.badgeShipping,
   delivered: styles.badgeCompleted,
   completed: styles.badgeCompleted,
   cancelled: styles.badgeCancelled,
   refunded: styles.badgeRefunded,
 }
 
 function formatDate(dateStr: string): string {
   if (!dateStr) return ''
   const d = new Date(dateStr)
   const y = d.getFullYear()
   const m = String(d.getMonth() + 1).padStart(2, '0')
   const day = String(d.getDate()).padStart(2, '0')
   const h = String(d.getHours()).padStart(2, '0')
   const min = String(d.getMinutes()).padStart(2, '0')
   return `${y}-${m}-${day} ${h}:${min}`
 }
 
 function getImageSrc(img: string): string {
   if (!img) return '/images/miners/miner-d1.png'
   if (img.startsWith('[')) {
     try {
       const arr = JSON.parse(img)
       if (Array.isArray(arr) && arr.length > 0) return arr[0]
     } catch { /* fallback */ }
   }
   return img
 }
 
 export default function OrderDetailPage() {
   const t = useTranslations('myOrders')
   const locale = useLocale()
   const router = useRouter()
   const searchParams = useSearchParams()
   const orderId = searchParams.get('id') || ''
 
   const [order, setOrder] = useState<OrderDetailData | null>(null)
   const [loading, setLoading] = useState(true)
   const [error, setError] = useState('')
   const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)
 
   const fetchOrder = useCallback(async () => {
     setLoading(true)
     setError('')
     try {
       const res = await orderApi.get(orderId)
       setOrder(res.data.data)
     } catch {
       setError('Failed to load order detail')
     } finally {
       setLoading(false)
     }
   }, [orderId])
 
   useEffect(() => {
     if (!orderId) {
       setLoading(false)
       setError('Order not found')
       return
     }
     fetchOrder()
   }, [orderId, fetchOrder])
 
   const handleCopy = async (text: string) => {
     try {
       await navigator.clipboard.writeText(text)
       setAlertInfo({ title: t('alert'), message: t('copySuccess') })
     } catch { /* ignore */ }
   }
 
   const getStatusLabel = (status: string) => {
     const key = `status${status.charAt(0).toUpperCase()}${status.slice(1)}` as
       | 'statusPending' | 'statusPaid' | 'statusProcessing' | 'statusShipping'
       | 'statusDelivered' | 'statusCompleted' | 'statusCancelled' | 'statusRefunded'
     try { return t(key) } catch { return status }
   }
 
   const getPaymentStatusLabel = (status: string) => {
     const key = `paymentStatus${status.charAt(0).toUpperCase()}${status.slice(1)}` as
       | 'paymentStatusPending' | 'paymentStatusPaid' | 'paymentStatusFailed'
       | 'paymentStatusExpired' | 'paymentStatusRefunded' | 'paymentStatusConfirming'
     try { return t(key) } catch { return status }
   }
 
   const getProductTypeLabel = (type: string) => {
     if (type === 'hosted') return t('hostedMiner')
     if (type === 'direct') return t('directMiner')
     return type
   }
 
   const getRegionDisplay = (item: OrderItemData) => {
     if (item.product_type === 'hosted') return item.region || '-'
     return item.shipping_from || '-'
   }
 
   if (loading) {
     return <div className={styles.loading}>Loading...</div>
   }
 
   if (error || !order) {
     return (
       <div className={styles.error}>
         <span>{error || 'Order not found'}</span>
         <Link href={`/${locale}/profile/orders`} className={styles.backBtn}>
           ← {t('pageTitle')}
         </Link>
       </div>
     )
   }
 
   return (
     <div className={styles.page}>
       <div className={styles.breadcrumb}>
         <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>
           {t('breadcrumbMy')}
         </Link>
         <span className={styles.breadcrumbLink}>{' / '}</span>
         <Link href={`/${locale}/profile/orders`} className={styles.breadcrumbLink}>
           {t('breadcrumbOrders')}
         </Link>
         <span className={styles.breadcrumbLink}>{' / '}</span>
         <span className={styles.breadcrumbCurrent}>{t('detailTitle')}</span>
       </div>
 
       <div className={styles.pageTopTitle}>{t('detailTitle')}</div>
 
       <div className={styles.mainCard}>
         {/* Status Badge Ribbon */}
         <div className={`${styles.statusBadge} ${BADGE_CLASS_MAP[order.status] || ''}`}>
           <span className={styles.statusBadgeText}>{getStatusLabel(order.status)}</span>
         </div>
 
         {/* Order Header */}
         <div className={styles.orderHeader}>
           <div className={styles.orderMeta}>
             <div className={styles.orderMetaItem}>
               <span className={styles.orderMetaLabel}>{t('orderNo')}</span>
               <span className={styles.orderMetaValue}>{order.order_no}</span>
             </div>
             <div className={styles.orderMetaItem}>
               <span className={styles.orderMetaLabel}>{t('orderTime')}</span>
               <span className={styles.orderMetaValue}>{formatDate(order.created_at)}</span>
             </div>
             {order.shipping_company && (
               <div className={styles.orderMetaItem}>
                 <span className={styles.orderMetaLabel}>{t('shippingCompany')}</span>
                 <span className={styles.orderMetaValue}>{order.shipping_company}</span>
               </div>
             )}
             {order.tracking_no && (
               <div className={styles.orderMetaItem}>
                 <span className={styles.orderMetaLabel}>{t('trackingNo')}</span>
                 <div className={styles.trackingRow}>
                   <span className={styles.orderMetaValue}>{order.tracking_no}</span>
                   <button className={styles.copyBtn} onClick={() => handleCopy(order.tracking_no)} title="Copy">
                     <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                       <rect x="9" y="9" width="13" height="13" rx="2" ry="2" />
                       <path d="M5 15H4a2 2 0 01-2-2V4a2 2 0 012-2h9a2 2 0 012 2v1" />
                     </svg>
                   </button>
                 </div>
               </div>
             )}
             {order.payment_method && (
               <div className={styles.orderMetaItem}>
                 <span className={styles.orderMetaLabel}>{t('paymentMethod')}</span>
                 <span className={styles.orderMetaValue}>{order.payment_method}</span>
               </div>
             )}
           </div>
         </div>
 
         {/* Product Table */}
         <div className={styles.tableSection}>
           <table className={styles.productTable}>
             <thead>
               <tr>
                 <th>{t('product')}</th>
                 <th>{t('productType')}</th>
                 <th>{t('hostingRegion')}</th>
                 <th>{t('unitPrice')}</th>
                 <th>{t('quantity')}</th>
               </tr>
             </thead>
             <tbody>
               {order.items?.map((item) => (
                 <tr key={item.id}>
                   <td>
                     <div className={styles.productCell}>
                       <img
                         src={getImageSrc(item.product_image)}
                         alt={item.product_name}
                         className={styles.productImage}
                       />
                       <div>
                         <div className={styles.productName}>{item.product_name}</div>
                         {item.product_spec && (
                           <div className={styles.productSpec}>{item.product_spec}</div>
                         )}
                       </div>
                     </div>
                   </td>
                   <td>
                     <span className={styles.productTypeTag}>
                       {getProductTypeLabel(item.product_type)}
                     </span>
                   </td>
                   <td>{getRegionDisplay(item)}</td>
                   <td className={styles.priceCell}>${item.unit_price.toFixed(2)}</td>
                   <td>{item.quantity}</td>
                 </tr>
               ))}
             </tbody>
           </table>
         </div>
 
         {/* Amount Summary */}
         <div className={styles.amountSummary}>
           {order.discount_amount > 0 && (
             <div className={styles.amountItem}>
               <span>{t('coupon')}：</span>
               <span className={styles.amountValue}>-${order.discount_amount.toFixed(2)}</span>
             </div>
           )}
           {order.shipping_fee > 0 && (
             <div className={styles.amountItem}>
               <span>{t('shippingFee')}：</span>
               <span className={styles.amountValue}>${order.shipping_fee.toFixed(2)}</span>
             </div>
           )}
           <div className={styles.amountItem}>
             <span>{t('amount')}：</span>
             <span className={`${styles.amountValue} ${styles.amountValuePrimary}`}>
               ${order.payable_amount.toFixed(2)}
             </span>
           </div>
         </div>
 
         {/* Payment Info */}
         {(() => {
           const pendingPayment = order.payments?.find(
             (p) => p.status === 'pending' && p.wallet_address
           )
           const latestPayment = order.payments?.[0]
           const displayPayment = pendingPayment || latestPayment
           if (!displayPayment) return null
 
           const currency = displayPayment.crypto_currency || displayPayment.payment_method
           const amountUSD = Number.isFinite(displayPayment.amount) ? displayPayment.amount : 0
           const hasCryptoAmount = !!displayPayment.crypto_amount
           const shouldShowConfirmations = displayPayment.required_confirm > 0 || displayPayment.confirmations > 0
           const confirmationsText = displayPayment.required_confirm > 0
             ? `${displayPayment.confirmations}/${displayPayment.required_confirm}`
             : `${displayPayment.confirmations}`
 
           return (
             <div className={styles.paymentInfoSection}>
               <h3 className={styles.paymentInfoTitle}>{t('paymentInfo')}</h3>
               <div className={styles.paymentInfoGrid}>
                 {displayPayment.payment_no && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('paymentNo')}</span>
                     <span className={styles.paymentInfoValue}>{displayPayment.payment_no}</span>
                   </div>
                 )}
                 {displayPayment.status && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('paymentStatus')}</span>
                     <span className={styles.paymentInfoValue}>{getPaymentStatusLabel(displayPayment.status)}</span>
                   </div>
                 )}
                 <div className={styles.paymentInfoItem}>
                   <span className={styles.paymentInfoLabel}>{t('paymentMethod')}</span>
                   <span className={styles.paymentInfoValue}>
                     {currency}
                     {displayPayment.payment_network && ` (${displayPayment.payment_network})`}
                   </span>
                 </div>
                 {hasCryptoAmount && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('paymentAmount')}</span>
                     <span className={styles.paymentInfoValue}>
                       {displayPayment.crypto_amount} {currency}
                     </span>
                   </div>
                 )}
                 {amountUSD > 0 && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('paymentAmountUSD')}</span>
                     <span className={styles.paymentInfoValue}>${amountUSD.toFixed(2)}</span>
                   </div>
                 )}
                 {displayPayment.exchange_rate && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('exchangeRate')}</span>
                     <span className={styles.paymentInfoValue}>
                       1 {currency} ≈ ${displayPayment.exchange_rate}
                     </span>
                   </div>
                 )}
                 {displayPayment.paid_at && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('paidAt')}</span>
                     <span className={styles.paymentInfoValue}>{formatDate(displayPayment.paid_at)}</span>
                   </div>
                 )}
                 {displayPayment.expired_at && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('expiredAt')}</span>
                     <span className={styles.paymentInfoValue}>{formatDate(displayPayment.expired_at)}</span>
                   </div>
                 )}
                 {displayPayment.tx_hash && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('txHash')}</span>
                     <span className={styles.paymentInfoValue}>{displayPayment.tx_hash}</span>
                   </div>
                 )}
                 {shouldShowConfirmations && (
                   <div className={styles.paymentInfoItem}>
                     <span className={styles.paymentInfoLabel}>{t('confirmations')}</span>
                     <span className={styles.paymentInfoValue}>{confirmationsText}</span>
                   </div>
                 )}
               </div>
               {displayPayment.wallet_address && (
                 <div className={styles.paymentAddressArea}>
                   {pendingPayment && (
                     <div className={styles.paymentQrcode}>
                       <QRCodeSVG value={displayPayment.wallet_address} size={120} level="M" />
                       <span className={styles.paymentQrcodeHint}>{t('scanPay')}</span>
                     </div>
                   )}
                   <div className={styles.paymentAddressRight}>
                     <span className={styles.paymentAddressLabel}>{t('paymentAddress')}</span>
                     <div className={styles.paymentAddressBox}>
                       <span className={styles.paymentAddressText}>{displayPayment.wallet_address}</span>
                       <button className={styles.copyBtn} onClick={() => handleCopy(displayPayment.wallet_address)}>
                         <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                           <rect x="9" y="9" width="13" height="13" rx="2" ry="2" />
                           <path d="M5 15H4a2 2 0 01-2-2V4a2 2 0 012-2h9a2 2 0 012 2v1" />
                         </svg>
                       </button>
                     </div>
                     {pendingPayment && (
                       <button
                         className={styles.payNowBtn}
                         style={{ marginTop: 16, width: '100%' }}
                         onClick={() => router.push(`/${locale}/order?id=${order.id}`)}
                       >
                         {t('viewFullPaymentDetail')}
                       </button>
                     )}
                   </div>
                 </div>
               )}
             </div>
           )
         })()}
 
         {order.status === 'pending' && !order.payments?.some(p => p.status === 'pending' && p.wallet_address) && (
           <div className={styles.payActions}>
             <button
               className={styles.payNowBtn}
               onClick={() => router.push(`/${locale}/order?id=${order.id}`)}
             >
               {t('payNow')}
             </button>
           </div>
         )}
 
         {/* Customer Details */}
         {(order.shipping_name || order.shipping_address) && (
           <div className={styles.customerSection}>
             <h3 className={styles.customerTitle}>{t('customerDetails')}</h3>
             <div className={styles.customerGrid}>
               {order.shipping_name && (
                 <div className={styles.customerItem}>
                   <span className={styles.customerLabel}>{t('recipientDate')}</span>
                   <span className={styles.customerValue}>{order.shipping_name}</span>
                 </div>
               )}
               {order.shipping_zip_code && (
                 <div className={styles.customerItem}>
                   <span className={styles.customerLabel}>{t('postalCode')}</span>
                   <span className={styles.customerValue}>{order.shipping_zip_code}</span>
                 </div>
               )}
               {order.shipping_phone && (
                 <div className={styles.customerItem}>
                   <span className={styles.customerLabel}>{t('contactPhone')}</span>
                   <span className={styles.customerValue}>{order.shipping_phone}</span>
                 </div>
               )}
               {order.shipping_address && (
                 <div className={`${styles.customerItem} ${styles.addressValue}`}>
                   <span className={styles.customerLabel}>{t('shippingAddress')}</span>
                   <span className={styles.customerValue}>{order.shipping_address}</span>
                 </div>
               )}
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
