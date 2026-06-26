'use client'

import { useState } from 'react'
import { Link, useRouter } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { App } from 'antd'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { contractApi, strategyApi } from '@/lib/api'
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Legend } from 'recharts'
import styles from './page.module.css'

export default function ContractDetailPage({ params }: { params: { id: string } }) {
  const t = useTranslations('contractDetail')
  const tc = useTranslations('common')
  const ts = useTranslations('strategy')
  const locale = useLocale()
  const router = useRouter()
  const { message } = App.useApp()
  const queryClient = useQueryClient()
  const contractId = parseInt(params.id)
  const [chartHours, setChartHours] = useState(24)
  const [showStrategyModal, setShowStrategyModal] = useState(false)
  const [selectedStrategyId, setSelectedStrategyId] = useState<number | null>(null)

  const getStrategyErrorMessage = (error: any) => {
    const apiError = error?.response?.data?.error
    if (typeof apiError === 'string' && apiError.includes('contract is not active')) {
      return tc('contractNotActive')
    }
    if (typeof apiError === 'string') return apiError
    return tc('operationFailed')
  }

  const { data: contractData, isLoading } = useQuery({
    queryKey: ['contract', contractId],
    queryFn: async () => {
      const res = await contractApi.get(contractId)
      return res.data.data
    },
  })

  const { data: miningStatus } = useQuery({
    queryKey: ['miningStatus', contractId],
    queryFn: async () => {
      const res = await contractApi.getMiningStatus(contractId)
      return res.data.data
    },
    refetchInterval: 30000,
    enabled: !!contractData?.resource_no,
  })

  const { data: curveData } = useQuery({
    queryKey: ['hashrateCurve', contractId, chartHours],
    queryFn: async () => {
      const res = await contractApi.getHashrateCurve(contractId, chartHours)
      return res.data.data || []
    },
    enabled: !!contractData?.resource_no,
  })

  const { data: strategies } = useQuery({
    queryKey: ['strategies'],
    queryFn: async () => {
      const res = await strategyApi.list()
      return res.data.data || []
    },
    enabled: showStrategyModal,
  })

  const { data: currentStrategy } = useQuery({
    queryKey: ['strategy', contractData?.strategy_id],
    queryFn: async () => {
      const res = await strategyApi.get(contractData!.strategy_id)
      return res.data.data
    },
    enabled: !!contractData?.strategy_id,
  })

  const setStrategyMutation = useMutation({
    mutationFn: (strategyId: number) => contractApi.setStrategy(contractId, strategyId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['contract', contractId] })
      setShowStrategyModal(false)
    },
    onError: (error) => {
      message.error(getStrategyErrorMessage(error))
    },
  })

  if (isLoading) return <div className={styles.loading}>{t('loading')}</div>
  if (!contractData) return <div className={styles.error}>{t('notFound')}</div>

  const c = contractData

  const getStatusClass = (status: string) => {
    switch (status) {
      case 'active': return styles.statusActive
      case 'pending': return styles.statusPending
      case 'suspended': return styles.statusSuspended
      default: return styles.statusExpired
    }
  }

  const chartData = (curveData || [])
    .filter((p: any) => p && typeof p.time === 'number')
    .map((p: any) => ({
      time: new Date(p.time * 1000).toLocaleTimeString(locale === 'zh' ? 'zh-CN' : 'en-US', { hour: '2-digit', minute: '2-digit' }),
      'GHs 5s': Number(p.ghs5s) || 0,
      'GHs Avg': Number(p.ghsav) || 0,
    }))

  const formatElapsed = (seconds: number) => {
    if (!seconds) return '-'
    const h = Math.floor(seconds / 3600)
    const m = Math.floor((seconds % 3600) / 60)
    return `${h}h ${m}m`
  }

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/contracts`} className={styles.breadcrumbLink}>{t('backToList')}</Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{c.contract_no}</span>
      </div>

      {/* Contract Info + Mining Status */}
      <div className={styles.cardsGrid}>
        <div className={styles.card}>
          <div className={styles.cardTitle}>
            <span className={styles.cardTitleIcon}>📋</span>
            {t('contractInfo')}
          </div>
          <div className={styles.infoGrid}>
            <div className={styles.infoItem}>
              <span className={styles.infoLabel}>{t('contractNo')}</span>
              <span className={styles.infoValue}>{c.contract_no}</span>
            </div>
            <div className={styles.infoItem}>
              <span className={styles.infoLabel}>{t('status')}</span>
              <span className={`${styles.statusBadge} ${getStatusClass(c.status)}`}>
                {c.status}
              </span>
            </div>
            <div className={styles.infoItem}>
              <span className={styles.infoLabel}>{t('minerName')}</span>
              <span className={styles.infoValue}>{c.miner_name}</span>
            </div>
            <div className={styles.infoItem}>
              <span className={styles.infoLabel}>{t('hashrate')}</span>
              <span className={styles.infoValue}>{c.hashrate || '-'}</span>
            </div>
            <div className={styles.infoItem}>
              <span className={styles.infoLabel}>{t('dailyFee')}</span>
              <span className={styles.infoValue}>${c.daily_hosting_fee}/day</span>
            </div>
            <div className={styles.infoItem}>
              <span className={styles.infoLabel}>{t('location')}</span>
              <span className={styles.infoValue}>{c.location || '-'}</span>
            </div>
            <div className={styles.infoItem}>
              <span className={styles.infoLabel}>{t('startDate')}</span>
              <span className={styles.infoValue}>{c.start_date ? new Date(c.start_date).toLocaleDateString() : '-'}</span>
            </div>
            <div className={styles.infoItem}>
              <span className={styles.infoLabel}>{t('resourceNo')}</span>
              <span className={styles.infoValue}>{c.resource_no || '-'}</span>
            </div>
          </div>
        </div>

        <div className={styles.card}>
          <div className={styles.cardTitle}>
            <span className={styles.cardTitleIcon}>⚡</span>
            {t('miningStatus')}
          </div>
          <div className={styles.statsGrid}>
            <div className={styles.statItem}>
              <div className={styles.statValue}>
                {miningStatus?.ghs5s?.toFixed(2) || '0.00'}
              </div>
              <div className={styles.statLabel}>GH/s (5s)</div>
            </div>
            <div className={styles.statItem}>
              <div className={`${styles.statValue} ${styles.statValueGreen}`}>
                {miningStatus?.ghsav?.toFixed(2) || '0.00'}
              </div>
              <div className={styles.statLabel}>GH/s (Avg)</div>
            </div>
            <div className={styles.statItem}>
              <div className={`${styles.statValue} ${styles.statValueYellow}`}>
                {formatElapsed(miningStatus?.elapsed || 0)}
              </div>
              <div className={styles.statLabel}>{t('elapsed')}</div>
            </div>
            <div className={styles.statItem}>
              <div className={styles.statValue}>
                <span className={`${styles.onlineDot} ${miningStatus?.online ? styles.onlineDotGreen : styles.onlineDotRed}`} />
                {miningStatus?.online ? t('online') : t('offline')}
              </div>
              <div className={styles.statLabel}>{t('connectionStatus')}</div>
            </div>
          </div>
        </div>
      </div>

      {/* Hashrate Chart */}
      {c.resource_no && (
        <div className={styles.chartCard}>
          <div className={styles.chartHeader}>
            <div className={styles.cardTitle}>
              <span className={styles.cardTitleIcon}>📈</span>
              {t('hashrateCurve')}
            </div>
            <div className={styles.chartTabs}>
              {[24, 168].map((h) => (
                <button
                  key={h}
                  className={`${styles.chartTab} ${chartHours === h ? styles.chartTabActive : ''}`}
                  onClick={() => setChartHours(h)}
                >
                  {h === 24 ? '24h' : '7d'}
                </button>
              ))}
            </div>
          </div>
          <div className={styles.chartContainer}>
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.06)" />
                <XAxis dataKey="time" stroke="rgba(255,255,255,0.3)" fontSize={12} />
                <YAxis stroke="rgba(255,255,255,0.3)" fontSize={12} />
                <Tooltip
                  contentStyle={{ background: 'rgba(20,30,60,0.95)', border: '1px solid rgba(72,156,255,0.3)', borderRadius: 8 }}
                  labelStyle={{ color: '#fff' }}
                />
                <Legend />
                <Line type="monotone" dataKey="GHs 5s" stroke="#489CFF" strokeWidth={2} dot={false} />
                <Line type="monotone" dataKey="GHs Avg" stroke="#40FFD3" strokeWidth={2} dot={false} />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </div>
      )}

      {/* Strategy */}
      <div className={styles.strategyCard}>
        <div className={styles.strategyCardHeader}>
          <div className={styles.cardTitle} style={{ margin: 0 }}>
            <span className={styles.cardTitleIcon}>🔧</span>
            {t('strategyConfig')}
          </div>
          <button className={styles.strategyBtn} onClick={() => setShowStrategyModal(true)}>
            {c.strategy_id ? t('changeStrategy') : t('setStrategy')}
          </button>
        </div>

        {c.strategy_id && currentStrategy ? (
          <div className={styles.strategyDetail}>
            <div className={styles.strategyDetailRow}>
              <div className={styles.strategyDetailItem}>
                <span className={styles.infoLabel}>{ts('strategyName')}</span>
                <span className={styles.infoValue}>{currentStrategy.name || `Strategy #${currentStrategy.id}`}</span>
              </div>
              <div className={styles.strategyDetailItem}>
                <span className={styles.infoLabel}>{ts('coin')}</span>
                <span className={`${styles.infoValue} ${styles.strategyDetailCoin}`}>{currentStrategy.coin_code}</span>
              </div>
            </div>
            <div className={styles.strategyDetailItem}>
              <span className={styles.infoLabel}>{ts('pool1')}</span>
              <span className={`${styles.infoValue} ${styles.strategyDetailUrl}`}>{currentStrategy.pool1_url}</span>
            </div>
            <div className={styles.strategyDetailItem}>
              <span className={styles.infoLabel}>{ts('worker')}</span>
              <span className={styles.infoValue}>{currentStrategy.pool1_user}</span>
            </div>
            {currentStrategy.pool2_url && (
              <>
                <div className={styles.strategyDetailItem}>
                  <span className={styles.infoLabel}>{ts('pool2')}</span>
                  <span className={`${styles.infoValue} ${styles.strategyDetailUrl}`}>{currentStrategy.pool2_url}</span>
                </div>
                {currentStrategy.pool2_user && (
                  <div className={styles.strategyDetailItem}>
                    <span className={styles.infoLabel}>{ts('worker')}</span>
                    <span className={styles.infoValue}>{currentStrategy.pool2_user}</span>
                  </div>
                )}
              </>
            )}
          </div>
        ) : (
          <div className={styles.strategyEmpty}>
            <span className={styles.strategySub}>
              {c.strategy_id ? t('strategyBoundHint') : t('noStrategyHint')}
            </span>
          </div>
        )}
      </div>

      {/* Strategy Modal */}
      {showStrategyModal && (
        <div style={{
          position: 'fixed', top: 0, left: 0, right: 0, bottom: 0,
          background: 'rgba(0,0,0,0.6)', display: 'flex', justifyContent: 'center', alignItems: 'center', zIndex: 1000,
        }} onClick={() => setShowStrategyModal(false)}>
          <div style={{
            background: '#1a2340', border: '1px solid rgba(62,81,130,0.6)', borderRadius: 12,
            padding: 24, width: 450, maxHeight: '80vh', overflow: 'auto',
          }} onClick={e => e.stopPropagation()}>
            <h3 style={{ color: '#fff', margin: '0 0 16px' }}>{t('selectStrategy')}</h3>
            {(strategies || []).length === 0 ? (
              <p style={{ color: 'rgba(255,255,255,0.5)' }}>
                {t('noStrategiesHint')}{' '}
                <Link href={`/${locale}/profile/strategy`} style={{ color: '#489CFF' }}>{t('createOne')}</Link>
              </p>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                {(strategies || []).map((s: any) => (
                  <div key={s.id} style={{
                    padding: 12, borderRadius: 8,
                    border: selectedStrategyId === s.id ? '1px solid #489CFF' : '1px solid rgba(62,81,130,0.4)',
                    background: selectedStrategyId === s.id ? 'rgba(72,156,255,0.1)' : 'rgba(72,84,127,0.15)',
                    cursor: 'pointer',
                  }} onClick={() => setSelectedStrategyId(s.id)}>
                    <div style={{ color: '#fff', fontWeight: 500 }}>{s.name || `Strategy #${s.id}`}</div>
                    <div style={{ color: 'rgba(255,255,255,0.5)', fontSize: 13 }}>
                      {s.coin_code} · {s.pool1_url}
                    </div>
                  </div>
                ))}
                <button
                  style={{
                    marginTop: 8, padding: '10px 0', borderRadius: 8,
                    background: '#489CFF', border: 'none', color: '#fff', fontSize: 15,
                    cursor: selectedStrategyId ? 'pointer' : 'not-allowed',
                    opacity: selectedStrategyId ? 1 : 0.5,
                  }}
                  disabled={!selectedStrategyId}
                  onClick={() => selectedStrategyId && setStrategyMutation.mutate(selectedStrategyId)}
                >
                  {setStrategyMutation.isPending ? t('applying') : t('applyStrategy')}
                </button>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
