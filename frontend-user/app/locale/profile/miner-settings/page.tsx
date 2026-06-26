'use client'

import { useState } from 'react'
import { Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { App } from 'antd'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { contractApi, strategyApi } from '@/lib/api'
import styles from './page.module.css'

export default function MinerSettingsPage() {
  const t = useTranslations('minerSettings')
  const tc = useTranslations('common')
  const locale = useLocale()
  const { message } = App.useApp()
  const queryClient = useQueryClient()
  const [showConfigModal, setShowConfigModal] = useState(false)
  const [selectedContract, setSelectedContract] = useState<any>(null)
  const [selectedStrategyId, setSelectedStrategyId] = useState<number | null>(null)

  const getStrategyErrorMessage = (error: any) => {
    const apiError = error?.response?.data?.error
    if (typeof apiError === 'string' && apiError.includes('contract is not active')) {
      return tc('contractNotActive')
    }
    if (typeof apiError === 'string') return apiError
    return tc('operationFailed')
  }

  const { data: contractsData, isLoading } = useQuery({
    queryKey: ['contracts', 'all'],
    queryFn: async () => {
      const [activeRes, expiredRes] = await Promise.all([
        contractApi.list({ status: 'active', page: 1, page_size: 100 }),
        contractApi.list({ status: 'expired', page: 1, page_size: 100 }),
      ])
      return [...(activeRes.data.data || []), ...(expiredRes.data.data || [])]
    },
  })

  const { data: strategies } = useQuery({
    queryKey: ['strategies'],
    queryFn: async () => {
      const res = await strategyApi.list()
      return res.data.data || []
    },
    enabled: showConfigModal,
  })

  const setStrategyMutation = useMutation({
    mutationFn: ({ contractId, strategyId }: { contractId: number; strategyId: number }) =>
      contractApi.setStrategy(contractId, strategyId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['contracts'] })
      closeConfigModal()
    },
    onError: (error) => {
      message.error(getStrategyErrorMessage(error))
    },
  })

  const openConfigModal = (contract: any) => {
    setSelectedContract(contract)
    setSelectedStrategyId(contract.strategy_id || null)
    setShowConfigModal(true)
  }

  const closeConfigModal = () => {
    setShowConfigModal(false)
    setSelectedContract(null)
    setSelectedStrategyId(null)
  }

  const handleConfigSubmit = () => {
    if (selectedContract && selectedStrategyId) {
      setStrategyMutation.mutate({
        contractId: selectedContract.id,
        strategyId: selectedStrategyId,
      })
    }
  }

  const contracts = contractsData || []

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>{t('breadcrumbMy')}</Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbLink}>{t('breadcrumbSettings')}</span>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbCurrent')}</span>
      </div>

      {isLoading ? (
        <div style={{ textAlign: 'center', padding: 60, color: 'rgba(255,255,255,0.5)' }}>
          {tc('loading') || 'Loading...'}
        </div>
      ) : contracts.length === 0 ? (
        <div style={{ textAlign: 'center', padding: 80, color: 'rgba(255,255,255,0.5)' }}>
          {t('noMiners') || 'No active contracts'}
        </div>
      ) : (
        <div className={styles.tableWrapper}>
          <div className={styles.tableScroll}>
            <table className={styles.table}>
              <thead>
                <tr>
                  <th>{t('assetDetails')}</th>
                  <th>{t('currentMiningAddress')}</th>
                  <th>{t('modifiedDate')}</th>
                  <th>{t('status')}</th>
                  <th>{t('actions')}</th>
                </tr>
              </thead>
              <tbody>
                {contracts.map((contract: any) => (
                  <tr key={contract.id}>
                    <td>{contract.miner_name}</td>
                    <td>
                      <span className={styles.miningAddress}>
                        {contract.resource_no || '—'}
                      </span>
                    </td>
                    <td>{contract.updated_at ? new Date(contract.updated_at).toLocaleDateString() : '—'}</td>
                    <td>
                      <span className={styles.statusCell}>
                        <span className={`${styles.statusDot} ${contract.status === 'active' ? styles.statusDotRunning : contract.status === 'expired' ? styles.statusDotStopped : styles.statusDotStopped}`} />
                        <span className={contract.status === 'active' ? styles.statusTextRunning : styles.statusTextStopped}>
                          {contract.status === 'active' ? t('normalRunning') : contract.status === 'expired' ? t('expired') || 'Expired' : contract.status === 'suspended' ? t('suspended') || 'Suspended' : contract.status}
                        </span>
                      </span>
                    </td>
                    <td>
                      <span className={styles.actionCell}>
                        {contract.status === 'active' ? (
                          <button className={styles.actionLink} onClick={() => openConfigModal(contract)}>
                            <span className={styles.actionIcon}>⚙️</span>
                            {t('configureMiner')}
                          </button>
                        ) : (
                          <span style={{ color: 'rgba(255,255,255,0.3)', fontSize: 13 }}>{t('expired') || 'Expired'}</span>
                        )}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {showConfigModal && (
        <div className={styles.modalOverlay} onClick={closeConfigModal}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <div className={styles.modalHeader}>
              <h3 className={styles.modalTitle}>
                {t('configureTitle')} - {selectedContract?.miner_name}
              </h3>
              <button className={styles.modalClose} onClick={closeConfigModal}>✕</button>
            </div>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('selectPool')}</label>
              {(strategies || []).length === 0 ? (
                <p style={{ color: 'rgba(255,255,255,0.5)', fontSize: 14 }}>
                  No strategies yet.{' '}
                  <Link href={`/${locale}/profile/strategy`} style={{ color: '#489CFF' }}>
                    Create one
                  </Link>
                </p>
              ) : (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                  {(strategies || []).map((s: any) => (
                    <div
                      key={s.id}
                      onClick={() => setSelectedStrategyId(s.id)}
                      style={{
                        padding: 12, borderRadius: 8, cursor: 'pointer',
                        border: selectedStrategyId === s.id
                          ? '1px solid #489CFF'
                          : '1px solid rgba(62,81,130,0.4)',
                        background: selectedStrategyId === s.id
                          ? 'rgba(72,156,255,0.1)'
                          : 'rgba(72,84,127,0.15)',
                      }}
                    >
                      <div style={{ color: '#fff', fontWeight: 500 }}>{s.name || `Strategy #${s.id}`}</div>
                      <div style={{ color: 'rgba(255,255,255,0.5)', fontSize: 13 }}>
                        {s.coin_code} · {s.pool1_url} · {s.pool1_user}
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <button
              className={styles.modalSubmitBtn}
              onClick={handleConfigSubmit}
              disabled={!selectedStrategyId || setStrategyMutation.isPending}
            >
              {setStrategyMutation.isPending ? 'Applying...' : tc('confirm')}
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
