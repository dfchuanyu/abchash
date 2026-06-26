'use client'

import { useState, useEffect, useCallback, useRef } from 'react'
import { Link, useRouter } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { electricityApi, api } from '@/lib/api'
import styles from './page.module.css'

interface ElectricityAccount {
  balance: number
  total_recharge: number
  total_consume: number
  yesterday_cost: number
}

interface RechargeRecord {
  id: number
  order_no: string
  amount: number
  discount: string | null
  bonus_amount: number
  actual_amount: number
  balance_after: number
  status: string
  payment_method: string
  network: string
  wallet_address: string
  crypto_amount: string | number
  exchange_rate: number
  tx_hash: string
  confirmations: number
  created_at: string
  paid_at: string | null
}

interface PaymentMethodItem {
  currency: string
  name: string
  exchange_rate: number
  networks: string[]
  enabled: boolean
}

interface ConsumptionRecord {
  id: number
  amount: number
  balance_after: number
  description: string
  created_at: string
}

const STATUS_CLASS: Record<string, string> = {
  pending: 'statusPending',
  completed: 'statusCompleted',
  failed: 'statusFailed',
}

const PAGE_SIZE = 10
function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}/${String(d.getMonth() + 1).padStart(2, '0')}/${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

export default function ElectricityBillPage() {
  const t = useTranslations('electricity')
  const locale = useLocale()
  const router = useRouter()

  const [account, setAccount] = useState<ElectricityAccount | null>(null)
  const [records, setRecords] = useState<RechargeRecord[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)

  const [detailOpen, setDetailOpen] = useState(false)
  const [currentRecord, setCurrentRecord] = useState<RechargeRecord | null>(null)

  const [txHashOpen, setTxHashOpen] = useState(false)
  const [txHashValue, setTxHashValue] = useState('')
  const [txHashLoading, setTxHashLoading] = useState(false)

  const [copied, setCopied] = useState(false)

  const fetchAccount = useCallback(async () => {
    try {
      const res = await electricityApi.getAccount()
      setAccount(res.data?.data || null)
    } catch {
      setAccount(null)
    }
  }, [])

  const fetchRecords = useCallback(async (p: number) => {
    setLoading(true)
    try {
      const res = await electricityApi.listRecharges({ page: p, page_size: PAGE_SIZE })
      setRecords(res.data?.data || [])
      setTotal(res.data?.total || 0)
    } catch {
      setRecords([])
      setTotal(0)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchAccount()
    fetchRecords(1)
  }, [fetchAccount, fetchRecords])

  useEffect(() => {
    fetchRecords(page)
  }, [page, fetchRecords])

  const handleSubmitTxHash = async () => {
    if (!txHashValue.trim() || !currentRecord) return
    setTxHashLoading(true)
    try {
      await electricityApi.submitTxHash(currentRecord.order_no, txHashValue.trim())
      setTxHashOpen(false)
      setTxHashValue('')
      fetchRecords(page)
    } catch {
      // error
    } finally {
      setTxHashLoading(false)
    }
  }

  const handleContinuePay = (record: RechargeRecord) => {
    router.push(`/${locale}/profile/electricity/recharge?orderNo=${record.order_no}`)
  }

  const copyAddress = (text: string) => {
    navigator.clipboard.writeText(text)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  // 消费记录 tab
  const [activeTab, setActiveTab] = useState<'consumption' | 'recharge'>('consumption')
  const [consumptionRecords, setConsumptionRecords] = useState<ConsumptionRecord[]>([])
  const [consumptionLoading, setConsumptionLoading] = useState(false)
  const [consumptionPage, setConsumptionPage] = useState(1)
  const [consumptionTotal, setConsumptionTotal] = useState(0)

  const fetchConsumption = useCallback(async (p: number) => {
    setConsumptionLoading(true)
    try {
      const res = await api.get('/wallet/transactions', {
        params: { type: 'electricity', page: p, page_size: PAGE_SIZE },
      })
      const data = res.data || {}
      setConsumptionRecords(data.transactions || data.records || [])
      setConsumptionTotal(data.total || 0)
    } catch {
      setConsumptionRecords([])
      setConsumptionTotal(0)
    } finally {
      setConsumptionLoading(false)
    }
  }, [])

  useEffect(() => {
    if (activeTab === 'consumption') {
      fetchConsumption(consumptionPage)
    }
  }, [activeTab, consumptionPage, fetchConsumption])

  const consumptionTotalPages = Math.ceil(consumptionTotal / PAGE_SIZE) || 1

  const getStatusLabel = (s: string) => {
    if (s === 'pending') return t('pending')
    if (s === 'completed') return t('completed')
    if (s === 'failed') return t('failed')
    return s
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

      {/* Balance Card */}
      <div className={styles.balanceCard}>
        <div className={styles.balanceLeft}>
          <div className={styles.balanceLabel}><img className={styles.balanceImg} src='/images/profile/electricity-icon.png' alt='' />{t('electricityBalance')}</div>
          <div className={styles.balanceAmount}>
            $ {(account?.balance ?? 0).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 3 })}
          </div>
          <div className={styles.balanceStats}>
            <span className={styles.statItem}>
              <span className={styles.statLabel}>{t('totalRecharge')}</span>
              <span className={styles.statValue}>${(account?.total_recharge ?? 0).toFixed(2)}</span>
            </span>
            <span className={styles.statItem}>
              <span className={styles.statLabel}>{t('totalConsumption')}</span>
              <span className={styles.statValue}>${(account?.total_consume ?? 0).toFixed(2)}</span>
            </span>
            
          </div>
        </div>
        <button className={styles.rechargeBtn} onClick={() => router.push(`/${locale}/profile/electricity/recharge`)}>
          {t('recharge')}
        </button>
      </div>

      {/* Tabs */}
      <div className={styles.tabs}>
        <button
          className={`${styles.tab} ${activeTab === 'consumption' ? styles.tabActive : ''}`}
          onClick={() => setActiveTab('consumption')}
        >
          {t('consumptionRecord')}
        </button>
        <button
          className={`${styles.tab} ${activeTab === 'recharge' ? styles.tabActive : ''}`}
          onClick={() => setActiveTab('recharge')}
        >
          {t('rechargeRecord')}
        </button>
      </div>

      {/* Consumption Records */}
      {activeTab === 'consumption' && (
      <div className={styles.tableSection}>
        <div className={styles.tableWrapper}>
          <div className={styles.tableScroll}>
            {consumptionLoading ? (
              <div className={styles.loadingState}>{t('loading')}</div>
            ) : consumptionRecords.length === 0 ? (
              <div className={styles.emptyState}>{t('noConsumptionRecord')}</div>
            ) : (
              <table className={styles.table}>
                <thead>
                  <tr>
                    <th>{t('rechargeTime')}</th>
                    <th>{t('amount')}</th>
                    <th>{t('description')}</th>
                    <th>{t('balanceAfter')}</th>
                  </tr>
                </thead>
                <tbody>
                  {consumptionRecords.map((r) => (
                    <tr key={r.id}>
                      <td>{formatDate(r.created_at)}</td>
                      <td className={styles.amountCell}>{r.amount >= 0 ? '+' : '-'}${Math.abs(r.amount).toFixed(2)}</td>
                      <td>{r.description || ''}</td>
                      <td>${r.balance_after?.toFixed(2) || '0.00'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </div>
        <div className={styles.tableSectionHeader}>
          <span className={styles.totalCount}>{t('totalRecords', { total: consumptionTotal })}</span>
        </div>
        {consumptionTotalPages > 1 && (
          <div className={styles.pagination}>
            <button className={styles.pageBtn} disabled={consumptionPage <= 1} onClick={() => setConsumptionPage(p => p - 1)}>‹</button>
            <span className={styles.pageInfo}>{consumptionPage}/{consumptionTotalPages}</span>
            <button className={styles.pageBtn} disabled={consumptionPage >= consumptionTotalPages} onClick={() => setConsumptionPage(p => p + 1)}>›</button>
          </div>
        )}
      </div>
      )}

      {/* Recharge Records */}
      {activeTab === 'recharge' && (
      <div className={styles.tableSection}>
        <div className={styles.tableWrapper}>
          <div className={styles.tableScroll}>
            {loading ? (
              <div className={styles.loadingState}>{t('loading')}</div>
            ) : records.length === 0 ? (
              <div className={styles.emptyState}>{t('noRechargeRecord')}</div>
            ) : (
              <table className={styles.table}>
                <thead>
                  <tr>
                    <th>{t('rechargeOrderNo')}</th>
                    <th>{t('rechargeTime')}</th>
                    <th>{t('amount')}</th>
                    <th>{t('paymentMethod')}</th>
                    <th>{t('status')}</th>
                    <th>{t('actions')}</th>
                  </tr>
                </thead>
                <tbody>
                  {records.map((record) => (
                    <tr key={record.id}>
                      <td className={styles.orderNoCell}>{record.order_no}</td>
                      <td>{formatDate(record.created_at)}</td>
                      <td className={styles.amountCell}>+${record.amount?.toFixed(2)}</td>
                      <td>{record.network ? `${record.payment_method || 'USDT'} (${record.network})` : record.payment_method || 'USDT'}</td>
                      <td>
                        <span className={`${styles.statusTag} ${styles[STATUS_CLASS[record.status] || ''] || ''}`}>
                          {getStatusLabel(record.status)}
                        </span>
                      </td>
                      <td>
                        <div className={styles.actionBtns}>
                          {record.status === 'pending' && (
                            <button
                              className={styles.actionBtnPay}
                              onClick={() => handleContinuePay(record)}
                            >
                              {t('continuePay')}
                            </button>
                          )}
                          <button
                            className={styles.actionBtn}
                            onClick={() => { setCurrentRecord(record); setDetailOpen(true) }}
                          >
                            {t('viewDetail')}
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </div>
        <div className={styles.tableSectionHeader}>
          <span className={styles.totalCount}>{t('totalRecords', { total })}</span>
        </div>

        {totalPages > 1 && (
          <div className={styles.pagination}>
            <button className={styles.pageBtn} disabled={page <= 1} onClick={() => setPage(p => p - 1)}>‹</button>
            {Array.from({ length: totalPages }, (_, i) => i + 1)
              .filter(p => p === 1 || p === totalPages || Math.abs(p - page) <= 2)
              .reduce<(number | 'ellipsis')[]>((acc, p, i, arr) => {
                if (i > 0 && p - (arr[i - 1] as number) > 1) acc.push('ellipsis')
                acc.push(p)
                return acc
              }, [])
              .map((item, i) =>
                item === 'ellipsis' ? (
                  <span key={`e${i}`} className={styles.pageBtn} style={{ cursor: 'default', border: 'none', background: 'none' }}>…</span>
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
            <button className={styles.pageBtn} disabled={page >= totalPages} onClick={() => setPage(p => p + 1)}>›</button>
          </div>
        )}
      </div>
      )}

      {/* ========== Detail Modal ========== */}
      {detailOpen && currentRecord && (
        <div className={styles.modalOverlay} onClick={() => setDetailOpen(false)}>
          <div className={styles.modal} onClick={e => e.stopPropagation()}>
            <div className={styles.modalHeader}>
              <h3>{t('rechargeDetailTitle')}</h3>
              <button className={styles.modalClose} onClick={() => setDetailOpen(false)}>✕</button>
            </div>
            <div className={styles.modalBody}>
              <div className={styles.detailGrid}>
                <div className={styles.detailItem}>
                  <span className={styles.detailLabel}>{t('rechargeOrderNo')}</span>
                  <span className={styles.detailValue}>{currentRecord.order_no}</span>
                </div>
                <div className={styles.detailItem}>
                  <span className={styles.detailLabel}>{t('status')}</span>
                  <span className={`${styles.statusTag} ${styles[STATUS_CLASS[currentRecord.status] || ''] || ''}`}>
                    {getStatusLabel(currentRecord.status)}
                  </span>
                </div>
                <div className={styles.detailItem}>
                  <span className={styles.detailLabel}>{t('amount')}</span>
                  <span className={styles.detailValue}>${currentRecord.amount?.toFixed(2)}</span>
                </div>
                {currentRecord.bonus_amount > 0 && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('giftAmount')}</span>
                    <span className={styles.detailValue} style={{ color: '#4ecdc4' }}>+${currentRecord.bonus_amount.toFixed(2)}</span>
                  </div>
                )}
                <div className={styles.detailItem}>
                  <span className={styles.detailLabel}>{t('actualArrival')}</span>
                  <span className={styles.detailValue}>${currentRecord.actual_amount?.toFixed(2)}</span>
                </div>
                <div className={styles.detailItem}>
                  <span className={styles.detailLabel}>{t('paymentMethod')}</span>
                  <span className={styles.detailValue}>{currentRecord.payment_method || 'USDT'}</span>
                </div>
                {currentRecord.network && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('network')}</span>
                    <span className={styles.detailValue}>{currentRecord.network}</span>
                  </div>
                )}
                {currentRecord.wallet_address && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('paymentAddress')}</span>
                    <span className={`${styles.detailValue} ${styles.monoText}`}>{currentRecord.wallet_address}</span>
                  </div>
                )}
                {Number(currentRecord.crypto_amount) > 0 && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('cryptoCurrency')}</span>
                    <span className={styles.detailValue}>{currentRecord.crypto_amount} USDT</span>
                  </div>
                )}
                {currentRecord.exchange_rate > 0 && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('exchangeRate')}</span>
                    <span className={styles.detailValue}>1 USDT = ${currentRecord.exchange_rate}</span>
                  </div>
                )}
                {currentRecord.tx_hash && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('transactionHash')}</span>
                    <span className={`${styles.detailValue} ${styles.monoText}`}>{currentRecord.tx_hash}</span>
                  </div>
                )}
                {currentRecord.confirmations > 0 && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('confirmations')}</span>
                    <span className={styles.detailValue}>{currentRecord.confirmations}</span>
                  </div>
                )}
                <div className={styles.detailItem}>
                  <span className={styles.detailLabel}>{t('createdAt')}</span>
                  <span className={styles.detailValue}>{formatDate(currentRecord.created_at)}</span>
                </div>
                {currentRecord.paid_at && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('arrivalTime')}</span>
                    <span className={styles.detailValue}>{formatDate(currentRecord.paid_at)}</span>
                  </div>
                )}
                {currentRecord.balance_after > 0 && (
                  <div className={styles.detailItem}>
                    <span className={styles.detailLabel}>{t('balanceAfter')}</span>
                    <span className={styles.detailValue}>${currentRecord.balance_after?.toFixed(2)}</span>
                  </div>
                )}
              </div>

              {currentRecord.wallet_address && currentRecord.status === 'pending' && (
                <div className={styles.payAddressArea} style={{ marginTop: 16 }}>
                  <div className={styles.qrcodeWrap}>
                    <div className={styles.qrcodeInner}>
                      <img
                        src={`https://api.qrserver.com/v1/create-qr-code/?size=150x150&data=${encodeURIComponent(currentRecord.wallet_address)}`}
                        alt="QR Code"
                        width={140}
                        height={140}
                      />
                    </div>
                    <span className={styles.qrcodeHint}>{t('scanPay')}</span>
                  </div>
                  <div className={styles.addressRight}>
                    <div className={styles.addressLabel}>{t('paymentAddress')}</div>
                    <div className={styles.addressBox}>
                      <span className={styles.addressText}>{currentRecord.wallet_address}</span>
                      <button className={styles.copyBtn} onClick={() => copyAddress(currentRecord.wallet_address)}>
                        {copied ? t('copied') : t('copy')}
                      </button>
                    </div>
                  </div>
                </div>
              )}

              <div className={styles.modalFooter}>
                {currentRecord.status === 'pending' && (
                  <>
                    <button
                      className={styles.cancelBtn}
                      onClick={() => {
                        setDetailOpen(false)
                        handleContinuePay(currentRecord)
                      }}
                    >
                      {t('viewPaymentDetail')}
                    </button>
                    {currentRecord.wallet_address && (
                      <button
                        className={styles.primaryBtn}
                        onClick={() => {
                          setDetailOpen(false)
                          setTxHashValue(currentRecord.tx_hash || '')
                          setTxHashOpen(true)
                        }}
                      >
                        {currentRecord.tx_hash ? t('updateTxHash') : t('submitTxHash')}
                      </button>
                    )}
                  </>
                )}
                {currentRecord.status !== 'pending' && (
                  <button className={styles.cancelBtn} onClick={() => setDetailOpen(false)}>{t('close')}</button>
                )}
              </div>
            </div>
          </div>
        </div>
      )}

      {/* ========== TxHash Modal ========== */}
      {txHashOpen && currentRecord && (
        <div className={styles.modalOverlay} onClick={() => { setTxHashOpen(false); setTxHashValue('') }}>
          <div className={styles.modal} onClick={e => e.stopPropagation()}>
            <div className={styles.modalHeader}>
              <h3>{t('submitTxHash')}</h3>
              <button className={styles.modalClose} onClick={() => { setTxHashOpen(false); setTxHashValue('') }}>✕</button>
            </div>
            <div className={styles.modalBody}>
              <div className={styles.txHashInfo}>
                <span>{t('order')}：{currentRecord.order_no}</span>
                <span>{t('amount')}：${currentRecord.amount?.toFixed(2)}</span>
              </div>
              <div className={styles.formLabel}>{t('txHash')} (TxHash)</div>
              <input
                className={styles.txHashInput}
                value={txHashValue}
                onChange={(e) => setTxHashValue(e.target.value)}
                placeholder={t('txHashPlaceholder')}
              />
              <div className={styles.modalFooter}>
                <button className={styles.cancelBtn} onClick={() => { setTxHashOpen(false); setTxHashValue('') }}>{t('close')}</button>
                <button
                  className={styles.primaryBtn}
                  disabled={!txHashValue.trim() || txHashLoading}
                  onClick={handleSubmitTxHash}
                >
                  {txHashLoading ? t('submitLoading') : t('submit')}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
