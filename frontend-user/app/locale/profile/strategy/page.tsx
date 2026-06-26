'use client'

import { useState } from 'react'
import { Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { strategyApi } from '@/lib/api'
import styles from './page.module.css'

interface StrategyFormData {
  name: string
  coin_code: string
  pool1_url: string
  pool1_user: string
  pool1_pass: string
  pool2_url: string
  pool2_user: string
  pool2_pass: string
}

const emptyForm: StrategyFormData = {
  name: '', coin_code: '', pool1_url: '', pool1_user: '', pool1_pass: '',
  pool2_url: '', pool2_user: '', pool2_pass: '',
}

export default function StrategyPage() {
  const t = useTranslations('strategy')
  const locale = useLocale()
  const queryClient = useQueryClient()
  const [showModal, setShowModal] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form, setForm] = useState<StrategyFormData>(emptyForm)

  const { data: strategiesData, isLoading } = useQuery({
    queryKey: ['strategies'],
    queryFn: async () => {
      const res = await strategyApi.list()
      return res.data.data || []
    },
  })

  const { data: coins } = useQuery({
    queryKey: ['coins'],
    queryFn: async () => {
      const res = await strategyApi.listCoins()
      return res.data.data || []
    },
    enabled: showModal,
  })

  const { data: pools } = useQuery({
    queryKey: ['pools'],
    queryFn: async () => {
      const res = await strategyApi.listPools()
      return res.data.data || []
    },
    enabled: showModal,
  })

  const saveMutation = useMutation({
    mutationFn: (data: StrategyFormData) => {
      if (editing) {
        return strategyApi.update(editing.id, data)
      }
      return strategyApi.create(data)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] })
      closeModal()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => strategyApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] })
    },
  })

  const openCreate = () => {
    setEditing(null)
    setForm(emptyForm)
    setShowModal(true)
  }

  const openEdit = (s: any) => {
    setEditing(s)
    setForm({
      name: s.name || '',
      coin_code: s.coin_code || '',
      pool1_url: s.pool1_url || '',
      pool1_user: s.pool1_user || '',
      pool1_pass: s.pool1_pass || '',
      pool2_url: s.pool2_url || '',
      pool2_user: s.pool2_user || '',
      pool2_pass: s.pool2_pass || '',
    })
    setShowModal(true)
  }

  const closeModal = () => {
    setShowModal(false)
    setEditing(null)
    setForm(emptyForm)
  }

  const handleSubmit = () => {
    if (!form.coin_code || !form.pool1_url || !form.pool1_user) return
    saveMutation.mutate(form)
  }

  const handleDelete = (id: number) => {
    if (confirm(t('confirmDelete'))) {
      deleteMutation.mutate(id)
    }
  }

  const updateField = (key: keyof StrategyFormData, value: string) => {
    setForm(prev => ({ ...prev, [key]: value }))
  }

  const strategies = strategiesData || []

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>{t('breadcrumbMy')}</Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{t('title')}</span>
      </div>

      <div className={styles.headerRow}>
        <button className={styles.createBtn} onClick={openCreate}>+ {t('createStrategy')}</button>
      </div>

      {isLoading ? (
        <div className={styles.loading}>{t('loading')}</div>
      ) : strategies.length === 0 ? (
        <div className={styles.emptyState}>{t('empty')}</div>
      ) : (
        <div className={styles.strategyList}>
          {strategies.map((s: any) => (
            <div key={s.id} className={styles.strategyCard}>
              <div className={styles.strategyCardHeader}>
                <span className={styles.strategyName}>{s.name || `Strategy #${s.id}`}</span>
                <div className={styles.strategyActions}>
                  <button className={styles.editBtn} onClick={() => openEdit(s)}>{t('edit')}</button>
                  <button className={styles.deleteBtn} onClick={() => handleDelete(s.id)}>{t('delete')}</button>
                </div>
              </div>
              <div className={styles.strategyDetails}>
                <div className={styles.detailRow}>
                  <span className={styles.detailLabel}>{t('coin')}</span>
                  <span className={styles.coinBadge}>{s.coin_code}</span>
                </div>
                <div className={styles.detailRow}>
                  <span className={styles.detailLabel}>{t('pool1')}</span>
                  <span className={styles.detailValue}>{s.pool1_url}</span>
                </div>
                <div className={styles.detailRow}>
                  <span className={styles.detailLabel}>{t('worker')}</span>
                  <span className={styles.detailValue}>{s.pool1_user}</span>
                </div>
                {s.pool2_url && (
                  <div className={styles.detailRow}>
                    <span className={styles.detailLabel}>{t('pool2')}</span>
                    <span className={styles.detailValue}>{s.pool2_url}</span>
                  </div>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Create/Edit Modal */}
      {showModal && (
        <div className={styles.modalOverlay} onClick={closeModal}>
          <div className={styles.modal} onClick={e => e.stopPropagation()}>
            <div className={styles.modalHeader}>
              <h3 className={styles.modalTitle}>{editing ? t('editStrategy') : t('createStrategy')}</h3>
              <button className={styles.modalClose} onClick={closeModal}>✕</button>
            </div>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('strategyName')}</label>
              <input
                className={styles.formInput}
                value={form.name}
                onChange={e => updateField('name', e.target.value)}
                placeholder={t('strategyNamePlaceholder')}
              />
            </div>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('coin')} *</label>
              <select
                className={styles.formSelect}
                value={form.coin_code}
                onChange={e => updateField('coin_code', e.target.value)}
              >
                <option value="">{t('selectCoin')}</option>
                {(coins || []).map((c: any) => (
                  <option key={c.id} value={c.code}>{c.name} ({c.code})</option>
                ))}
              </select>
            </div>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('pool1')} *</label>
              <select
                className={styles.formSelect}
                value={form.pool1_url}
                onChange={e => updateField('pool1_url', e.target.value)}
              >
                <option value="">{t('selectPool')}</option>
                {(pools || []).map((p: any) => (
                  <option key={p.id} value={p.url}>{p.name} - {p.url}</option>
                ))}
              </select>
              <p className={styles.formHint}>{t('poolHint')}</p>
            </div>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('workerName')} *</label>
              <input
                className={styles.formInput}
                value={form.pool1_user}
                onChange={e => updateField('pool1_user', e.target.value)}
                placeholder={t('workerNamePlaceholder')}
              />
            </div>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('workerPass')}</label>
              <input
                className={styles.formInput}
                value={form.pool1_pass}
                onChange={e => updateField('pool1_pass', e.target.value)}
                placeholder={t('workerPassPlaceholder')}
              />
            </div>

            <div className={styles.formGroup}>
              <label className={styles.formLabel}>{t('pool2')}</label>
              <select
                className={styles.formSelect}
                value={form.pool2_url}
                onChange={e => updateField('pool2_url', e.target.value)}
              >
                <option value="">{t('selectPool')}</option>
                {(pools || []).map((p: any) => (
                  <option key={p.id} value={p.url}>{p.name} - {p.url}</option>
                ))}
              </select>
            </div>

            {form.pool2_url && (
              <>
                <div className={styles.formGroup}>
                  <label className={styles.formLabel}>{t('workerName')} 2</label>
                  <input
                    className={styles.formInput}
                    value={form.pool2_user}
                    onChange={e => updateField('pool2_user', e.target.value)}
                  />
                </div>
                <div className={styles.formGroup}>
                  <label className={styles.formLabel}>{t('workerPass')} 2</label>
                  <input
                    className={styles.formInput}
                    value={form.pool2_pass}
                    onChange={e => updateField('pool2_pass', e.target.value)}
                  />
                </div>
              </>
            )}

            <button
              className={styles.submitBtn}
              onClick={handleSubmit}
              disabled={!form.coin_code || !form.pool1_url || !form.pool1_user || saveMutation.isPending}
            >
              {saveMutation.isPending ? t('saving') : (editing ? t('save') : t('create'))}
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
