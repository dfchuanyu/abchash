'use client'

import { useState } from 'react'
import { Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { useQuery } from '@tanstack/react-query'
import { contractApi } from '@/lib/api'
import styles from './page.module.css'

const STATUS_LIST = ['', 'active', 'pending', 'suspended', 'expired', 'terminated']

const STATUS_LABELS: Record<string, Record<string, string>> = {
  zh: { '': '全部', active: '运行中', pending: '待激活', suspended: '已暂停', expired: '已到期', terminated: '已终止' },
  en: { '': 'All', active: 'Active', pending: 'Pending', suspended: 'Suspended', expired: 'Expired', terminated: 'Terminated' },
}

export default function ContractsPage() {
  const t = useTranslations('contracts')
  const locale = useLocale()
  const [statusFilter, setStatusFilter] = useState('')
  const [page, setPage] = useState(1)
  const pageSize = 20

  const { data, isLoading } = useQuery({
    queryKey: ['contracts', statusFilter, page],
    queryFn: async () => {
      const res = await contractApi.list({
        status: statusFilter || undefined,
        page,
        page_size: pageSize,
      })
      return res.data
    },
  })

  const contracts = data?.data || []
  const total = data?.total || 0
  const totalPages = Math.ceil(total / pageSize)
  const labels = STATUS_LABELS[locale] || STATUS_LABELS.en

  const getStatusStyle = (status: string) => {
    switch (status) {
      case 'active': return { dot: styles.statusActive, text: styles.statusTextActive }
      case 'pending': return { dot: styles.statusPending, text: styles.statusTextPending }
      case 'suspended': return { dot: styles.statusSuspended, text: styles.statusTextSuspended }
      default: return { dot: styles.statusExpired, text: styles.statusTextExpired }
    }
  }

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>{t('breadcrumbMy')}</Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{t('title')}</span>
      </div>

      <div className={styles.filters}>
        {STATUS_LIST.map((s) => (
          <button
            key={s}
            className={`${styles.filterBtn} ${statusFilter === s ? styles.filterBtnActive : ''}`}
            onClick={() => { setStatusFilter(s); setPage(1) }}
          >
            {labels[s] || s}
          </button>
        ))}
      </div>

      {isLoading ? (
        <div className={styles.loading}>{t('loading')}</div>
      ) : contracts.length === 0 ? (
        <div className={styles.emptyState}>{t('empty')}</div>
      ) : (
        <>
          <div className={styles.tableWrapper}>
            <div className={styles.tableScroll}>
              <table className={styles.table}>
                <thead>
                  <tr>
                    <th>{t('contractNo')}</th>
                    <th>{t('minerName')}</th>
                    <th>{t('hashrate')}</th>
                    <th>{t('status')}</th>
                    <th>{t('dailyFee')}</th>
                    <th>{t('location')}</th>
                    <th>{t('actions')}</th>
                  </tr>
                </thead>
                <tbody>
                  {contracts.map((c: any) => {
                    const ss = getStatusStyle(c.status)
                    return (
                      <tr key={c.id}>
                        <td>{c.contract_no}</td>
                        <td>{c.miner_name}</td>
                        <td>{c.hashrate || '-'}</td>
                        <td>
                          <span className={styles.statusCell}>
                            <span className={`${styles.statusDot} ${ss.dot}`} />
                            <span className={`${styles.statusText} ${ss.text}`}>
                              {labels[c.status] || c.status}
                            </span>
                          </span>
                        </td>
                        <td><span className={styles.feeText}>${c.daily_hosting_fee}/day</span></td>
                        <td>{c.location || '-'}</td>
                        <td>
                          <Link href={`/${locale}/profile/contracts/${c.id}`} className={styles.actionBtn}>
                            {t('viewDetail')}
                          </Link>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </div>

          {totalPages > 1 && (
            <div className={styles.pagination}>
              <button className={styles.pageBtn} disabled={page <= 1} onClick={() => setPage(page - 1)}>
                ← {t('prev')}
              </button>
              <span>{page} / {totalPages}</span>
              <button className={styles.pageBtn} disabled={page >= totalPages} onClick={() => setPage(page + 1)}>
                {t('next')} →
              </button>
            </div>
          )}
        </>
      )}
    </div>
  )
}
