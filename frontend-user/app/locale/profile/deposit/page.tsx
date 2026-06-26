'use client'

import { useState, useEffect } from 'react'
import { Link } from '@/i18n/navigation'
import { useTranslations } from 'next-intl'
import { depositApi } from '@/lib/api'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'

interface DepositBalance {
  total_deposit: number
  refunded_amount: number
  pending_amount: number
  available_amount: number
}

export default function DepositPage() {
  const t = useTranslations('deposit')
  const [balance, setBalance] = useState<DepositBalance | null>(null)
  const [loading, setLoading] = useState(true)
  const [showModal, setShowModal] = useState(false)
  const [chain, setChain] = useState('ERC20')
  const [walletAddress, setWalletAddress] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  useEffect(() => {
    fetchBalance()
  }, [])

  const fetchBalance = async () => {
    try {
      const res = await depositApi.getBalance()
      setBalance(res.data?.data || null)
    } catch {
      setBalance(null)
    } finally {
      setLoading(false)
    }
  }

  const formatAmount = (amount: number) => {
    return amount.toLocaleString('en-US', { minimumFractionDigits: 0, maximumFractionDigits: 0 })
  }

  const handleSubmit = async () => {
    if (!walletAddress.trim() || submitting) return
    setSubmitting(true)
    try {
      await depositApi.submitRefund({ chain, wallet_address: walletAddress.trim() })
      setAlertInfo({ title: t('alert'), message: t('submitSuccess') })
      setShowModal(false)
      setWalletAddress('')
      setChain('ERC20')
      fetchBalance()
    } catch (err: unknown) {
      const message = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Error'
      setAlertInfo({ title: t('alert'), message })
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return <div className={styles.loading}>Loading...</div>
  }

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href="/profile" className={styles.breadcrumbLink}>{t('breadcrumbMy')}</Link>
        <span style={{ margin: '0 8px', color: 'rgba(255,255,255,0.4)' }}>/</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbCurrent')}</span>
      </div>

      <div className={styles.mainCard}>
        <div className={styles.balanceCard}>
          <div className={styles.balanceLabel}>
            <img src="/images/profile/deposit-icon.png" alt={t('depositBalance')} width={24} height={24} />
            {t('depositBalance')}
          </div>
          <div className={styles.balanceAmount}>
            <span className={styles.balanceCurrency}>$</span>
            <span className={styles.balanceValue}>
              {balance ? formatAmount(balance.available_amount) : '0'}
            </span>
          </div>
        </div>

        <button
          className={styles.applyBtn}
          onClick={() => setShowModal(true)}
          disabled={!balance || balance.available_amount <= 0}
        >
          {t('applyWithdraw')}
        </button>

        <div className={styles.rulesSection}>
          <p className={styles.rulesTitle}>{t('withdrawRules')}</p>
          <p className={styles.rulesText}>{t('withdrawRuleDesc')}</p>
        </div>
      </div>

      {showModal && (
        <div className={styles.modalOverlay} onClick={() => setShowModal(false)}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <button className={styles.modalClose} onClick={() => setShowModal(false)}>
              ✕
            </button>

            <svg className={styles.modalDecor} viewBox="0 0 168 168" fill="none">
              <circle cx="140" cy="140" r="100" stroke="rgba(131,206,252,0.12)" strokeWidth="1" />
              <circle cx="140" cy="140" r="60" stroke="rgba(131,206,252,0.08)" strokeWidth="1" />
            </svg>

            <h2 className={styles.modalTitle}>
              <img src="/images/profile/return-icon.png" alt={t('refundTitle')} width={26} height={20} />
              {t('refundTitle')}
            </h2>
            <p className={styles.modalDesc}>{t('refundDesc')}</p>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('selectChain')}</label>
              <select
                className={styles.formSelect}
                value={chain}
                onChange={(e) => setChain(e.target.value)}
              >
                <option value="ERC20">{t('chainERC20')}</option>
                <option value="TRC20">{t('chainTRC20')}</option>
                <option value="BEP20">{t('chainBEP20')}</option>
              </select>
            </div>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('walletAddress')}</label>
              <input
                className={styles.formInput}
                type="text"
                value={walletAddress}
                onChange={(e) => setWalletAddress(e.target.value)}
                placeholder={t('walletPlaceholder')}
              />
            </div>

            <button
              className={styles.submitBtn}
              onClick={handleSubmit}
              disabled={submitting || !walletAddress.trim()}
            >
              {submitting ? '...' : t('submitApply')}
            </button>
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
  )
}
