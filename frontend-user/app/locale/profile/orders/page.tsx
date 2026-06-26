'use client'

import { useState, useEffect, useCallback } from 'react'
import { Link } from '@/i18n/navigation'
import { useRouter } from 'next/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { orderApi } from '@/lib/api'
import styles from './page.module.css'

interface OrderItem {
  id: number
  order_no: string
  status: string
  total_amount: number
  discount_amount: number
  payable_amount: number
  payment_method: string
  item_count: number
  created_at: string
  product_types?: string[]
}

const STATUS_DOT_MAP: Record<string, string> = {
  pending: styles.dotPending,
  paid: styles.dotPaid,
  processing: styles.dotProcessing,
  shipping: styles.dotShipping,
  delivered: styles.dotDelivered,
  completed: styles.dotCompleted,
  cancelled: styles.dotCancelled,
  refunded: styles.dotRefunded,
}

const STATUS_TEXT_MAP: Record<string, string> = {
  pending: styles.statusTextPending,
  paid: styles.statusTextPaid,
  processing: styles.statusTextProcessing,
  shipping: styles.statusTextShipping,
  delivered: styles.statusTextDelivered,
  completed: styles.statusTextCompleted,
  cancelled: styles.statusTextCancelled,
  refunded: styles.statusTextRefunded,
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const min = String(d.getMinutes()).padStart(2, '0')
  const sec = String(d.getSeconds()).padStart(2, '0')
  return `${y}/${m}/${day} ${h}:${min}:${sec}`
}

const PAGE_SIZE = 20

type OrderTypeFilter = 'all' | 'hosted' | 'direct'

export default function OrdersPage() {
  const t = useTranslations('myOrders')
  const locale = useLocale()
  const router = useRouter()
  const [orders, setOrders] = useState<OrderItem[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [orderType, setOrderType] = useState<OrderTypeFilter>('all')

  const fetchOrders = useCallback(async (p: number, type: OrderTypeFilter) => {
    setLoading(true)
    try {
      const params: Record<string, string | number> = { page: p, page_size: PAGE_SIZE }
      if (type !== 'all') {
        params.product_type = type
      }
      const res = await orderApi.list(params)
      setOrders(res.data.data || [])
      setTotal(res.data.total || 0)
    } catch {
      setOrders([])
      setTotal(0)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchOrders(page, orderType)
  }, [page, orderType, fetchOrders])

  const handleTypeChange = (type: OrderTypeFilter) => {
    setOrderType(type)
    setPage(1)
  }

  const getStatusLabel = (status: string) => {
    const key = `status${status.charAt(0).toUpperCase()}${status.slice(1)}` as
      | 'statusPending' | 'statusPaid' | 'statusProcessing' | 'statusShipping'
      | 'statusDelivered' | 'statusCompleted' | 'statusCancelled' | 'statusRefunded'
    try { return t(key) } catch { return status }
  }

  const TYPE_LABEL: Record<string, string> = {
    hosted: t('hostedMiner'),
    direct: t('directMiner'),
    hosting_fee: t('hostedOrders'),
  }
  const TYPE_CLASS: Record<string, string> = {
    hosted: styles.typeTagHosted,
    direct: styles.typeTagDirect,
    hosting_fee: styles.typeTagHosting,
  }

  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>
          {t('breadcrumbMy')}
        </Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbOrders')}</span>
      </div>
      <div className={styles.pageTopTitle}>{t('myOrder')}</div>

      <div className={styles.typeTabs}>
        {(['all', 'hosted', 'direct'] as const).map((type) => (
          <button
            key={type}
            className={`${styles.typeTab} ${orderType === type ? styles.typeTabActive : ''}`}
            onClick={() => handleTypeChange(type)}
          >
            {t(type === 'all' ? 'allOrders' : type === 'hosted' ? 'hostedOrders' : 'shippingOrders')}
          </button>
        ))}
      </div>

      {loading ? (
        <div className={styles.loading}>Loading...</div>
      ) : orders.length === 0 ? (
        <div className={styles.emptyState}>
          <span className={styles.emptyIcon}>📋</span>
          <span>{t('noOrders')}</span>
        </div>
      ) : (
        <div className={styles.tableContainer}>
          <table className={styles.orderTable}>
            <thead>
              <tr>
                <th>{t('orderNo')}</th>
                <th>{t('orderTime')}</th>
                <th>{t('productType')}</th>
                <th>{t('quantity')}</th>
                <th>{t('amount')}</th>
                <th>{t('status')}</th>
                <th>{t('actions')}</th>
              </tr>
            </thead>
            <tbody>
              {orders.map((order) => (
                <tr key={order.id}>
                  <td className={styles.orderNoCell}>{order.order_no}</td>
                  <td>{formatDate(order.created_at)}</td>
                  <td>
                    <div className={styles.typeTags}>
                      {(order.product_types || []).map((pt) => (
                        <span key={pt} className={`${styles.typeTag} ${TYPE_CLASS[pt] || ''}`}>
                          {TYPE_LABEL[pt] || pt}
                        </span>
                      ))}
                    </div>
                  </td>
                  <td>{order.item_count}</td>
                  <td className={styles.amountCell}>{order.payable_amount.toFixed(2)}</td>
                  <td>
                    <span className={styles.statusCell}>
                      <span className={`${styles.statusDot} ${STATUS_DOT_MAP[order.status] || ''}`} />
                      <span className={STATUS_TEXT_MAP[order.status] || ''}>
                        {getStatusLabel(order.status)}
                      </span>
                    </span>
                  </td>
                  <td>
                    <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                      {order.status === 'pending' && (
                        <button
                          className={styles.payLink}
                          onClick={() => router.push(`/${locale}/order?id=${order.id}`)}
                        >
                          {t('goToPay')}
                        </button>
                      )}
                      <button
                        className={styles.actionLink}
                      onClick={() => router.push(`/${locale}/profile/orders/id?id=${order.id}`)}
                      >
                        <img src="/images/profile/order-icon.png" width={14} height={14} alt="view detail" />
                        {t('viewDetail')}
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>

          {totalPages > 1 && (
            <div className={styles.pagination}>
              <button
                className={styles.pageBtn}
                disabled={page <= 1}
                onClick={() => setPage(p => p - 1)}
              >
                ‹
              </button>
              {Array.from({ length: totalPages }, (_, i) => i + 1)
                .filter(p => p === 1 || p === totalPages || Math.abs(p - page) <= 2)
                .reduce<(number | 'ellipsis')[]>((acc, p, i, arr) => {
                  if (i > 0 && p - (arr[i - 1] as number) > 1) acc.push('ellipsis')
                  acc.push(p)
                  return acc
                }, [])
                .map((item, i) =>
                  item === 'ellipsis' ? (
                    <span key={`e${i}`} className={styles.pageBtn} style={{ cursor: 'default', border: 'none', background: 'none' }}>
                      …
                    </span>
                  ) : (
                    <button
                      key={item}
                      className={`${styles.pageBtn} ${page === item ? styles.pageBtnActive : ''}`}
                      onClick={() => setPage(item as number)}
                    >
                      {item}
                    </button>
                  )
              )}
              <button
                className={styles.pageBtn}
                disabled={page >= totalPages}
                onClick={() => setPage(p => p + 1)}
              >
                ›
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
