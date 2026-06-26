'use client'

import { useState, useEffect, useCallback } from 'react'
import { Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { walletApi } from '@/lib/api'
import styles from './page.module.css'

interface TransactionItem {
  id: number
  type: string
  amount: number
  balance_before: number
  balance_after: number
  description: string
  reference_id: string
  status: string
  created_at: string
}

type TypeFilter = 'all' | 'deposit' | 'payment' | 'electricity' | 'refund'

const TYPE_TABS: TypeFilter[] = ['all', 'deposit', 'payment', 'electricity', 'refund']

const TYPE_TAG_MAP: Record<string, string> = {
  deposit: styles.typeDeposit,
  withdraw: styles.typeWithdraw,
  payment: styles.typePayment,
  electricity: styles.typeElectricity,
  refund: styles.typeRefund,
}

const STATUS_DOT_MAP: Record<string, string> = {
  pending: styles.dotPending,
  completed: styles.dotCompleted,
  failed: styles.dotFailed,
}

const STATUS_TEXT_MAP: Record<string, string> = {
  pending: styles.statusTextPending,
  completed: styles.statusTextCompleted,
  failed: styles.statusTextFailed,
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

export default function TransactionsPage() {
  const t = useTranslations('transactions')
  const locale = useLocale()
  const [records, setRecords] = useState<TransactionItem[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [typeFilter, setTypeFilter] = useState<TypeFilter>('all')

  const fetchData = useCallback(async (p: number, type: TypeFilter) => {
    setLoading(true)
    try {
      const params: Record<string, string | number> = { page: p, page_size: PAGE_SIZE }
      if (type !== 'all') {
        params.type = type
      }
      const res = await walletApi.getTransactions(params)
      setRecords(res.data.transactions || [])
      setTotal(res.data.total || 0)
    } catch {
      setRecords([])
      setTotal(0)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchData(page, typeFilter)
  }, [page, typeFilter, fetchData])

  const handleTypeChange = (type: TypeFilter) => {
    setTypeFilter(type)
    setPage(1)
  }

  const getTypeLabel = (type: string) => {
    const key = `type${type.charAt(0).toUpperCase()}${type.slice(1)}` as
      | 'typeDeposit' | 'typeWithdraw' | 'typePayment' | 'typeRefund'
    try { return t(key) } catch { return type }
  }

  const getStatusLabel = (status: string) => {
    const key = `status${status.charAt(0).toUpperCase()}${status.slice(1)}` as
      | 'statusPending' | 'statusCompleted' | 'statusFailed'
    try { return t(key) } catch { return status }
  }

  const getTabLabel = (type: TypeFilter) => {
    if (type === 'all') return t('allTypes')
    return t(type)
  }

  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>
          {t('breadcrumbMy')}
        </Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbCurrent')}</span>
      </div>

      <div className={styles.typeTabs}>
        {TYPE_TABS.map((type) => (
          <button
            key={type}
            className={`${styles.typeTab} ${typeFilter === type ? styles.typeTabActive : ''}`}
            onClick={() => handleTypeChange(type)}
          >
            {getTabLabel(type)}
          </button>
        ))}
      </div>

      {loading ? (
        <div className={styles.loading}>{t('loading')}</div>
      ) : records.length === 0 ? (
        <div className={styles.emptyState}>
          <span className={styles.emptyIcon}>💳</span>
          <span>{t('noRecords')}</span>
        </div>
      ) : (
        <div className={styles.tableContainer}>
          <table className={styles.table}>
            <thead>
              <tr>
                <th>{t('time')}</th>
                <th>{t('type')}</th>
                <th>{t('amount')}</th>
                <th>{t('balanceBefore')}</th>
                <th>{t('balanceAfter')}</th>
                <th>{t('description')}</th>
                <th>{t('status')}</th>
              </tr>
            </thead>
            <tbody>
              {records.map((item) => {
                const positive = item.amount >= 0
                return (
                  <tr key={item.id}>
                    <td>{formatDate(item.created_at)}</td>
                    <td>
                      <span className={`${styles.typeTag} ${TYPE_TAG_MAP[item.type] || ''}`}>
                        {getTypeLabel(item.type)}
                      </span>
                    </td>
                    <td className={positive ? styles.amountPositive : styles.amountNegative}>
                      {positive ? '+' : '-'}${Math.abs(item.amount).toFixed(2)}
                    </td>
                    <td className={styles.balanceCell}>${item.balance_before.toFixed(2)}</td>
                    <td className={styles.balanceCell}>${item.balance_after.toFixed(2)}</td>
                    <td className={styles.descCell}>{item.description || '-'}</td>
                    <td>
                      <span className={styles.statusCell}>
                        <span className={`${styles.statusDot} ${STATUS_DOT_MAP[item.status] || ''}`} />
                        <span className={STATUS_TEXT_MAP[item.status] || ''}>
                          {getStatusLabel(item.status)}
                        </span>
                      </span>
                    </td>
                  </tr>
                )
              })}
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
