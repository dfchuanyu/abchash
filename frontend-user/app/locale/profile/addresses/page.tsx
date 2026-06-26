'use client'

import { useState, useEffect, useCallback } from 'react'
import { Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { addressApi } from '@/lib/api'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'

// ===== 类型定义 =====

interface AddressData {
  id: number
  user_id: number
  contact_name: string
  phone: string
  email: string
  country: string
  province: string
  city: string
  district: string
  address: string
  zip_code: string
  is_default: boolean
  created_at: string
  updated_at: string
}

interface AddressFormData {
  contact_name: string
  phone: string
  email: string
  country: string
  province: string
  city: string
  district: string
  address: string
  zip_code: string
  is_default: boolean
}

const emptyForm: AddressFormData = {
  contact_name: '',
  phone: '',
  email: '',
  country: '',
  province: '',
  city: '',
  district: '',
  address: '',
  zip_code: '',
  is_default: false,
}

export default function AddressesPage() {
  const t = useTranslations('addresses')
  const locale = useLocale()
  const [addresses, setAddresses] = useState<AddressData[]>([])
  const [loading, setLoading] = useState(true)
  const [showModal, setShowModal] = useState(false)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [form, setForm] = useState<AddressFormData>({ ...emptyForm })
  const [submitting, setSubmitting] = useState(false)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  // ===== 加载地址列表 =====
  const fetchAddresses = useCallback(async () => {
    setLoading(true)
    try {
      const res = await addressApi.list()
      setAddresses(res.data?.data || [])
    } catch (err) {
      console.error('Failed to fetch addresses:', err)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchAddresses()
  }, [fetchAddresses])

  // ===== 打开新增弹窗 =====
  const openAddModal = () => {
    setEditingId(null)
    setForm({ ...emptyForm })
    setShowModal(true)
  }

  // ===== 打开编辑弹窗 =====
  const openEditModal = (addr: AddressData) => {
    setEditingId(addr.id)
    setForm({
      contact_name: addr.contact_name,
      phone: addr.phone,
      email: addr.email || '',
      country: addr.country || '',
      province: addr.province || '',
      city: addr.city || '',
      district: addr.district || '',
      address: addr.address,
      zip_code: addr.zip_code || '',
      is_default: addr.is_default,
    })
    setShowModal(true)
  }

  // ===== 关闭弹窗 =====
  const closeModal = () => {
    setShowModal(false)
    setEditingId(null)
    setForm({ ...emptyForm })
  }

  // ===== 提交表单 =====
  const handleSubmit = async () => {
    if (!form.contact_name.trim()) {
      setAlertInfo({ title: t('alert'), message: t('recipientName') })
      return
    }
    if (!form.phone.trim()) {
      setAlertInfo({ title: t('alert'), message: t('phone') })
      return
    }
    if (!form.address.trim()) {
      setAlertInfo({ title: t('alert'), message: t('address') })
      return
    }

    setSubmitting(true)
    try {
      if (editingId) {
        await addressApi.update(editingId, form)
      } else {
        await addressApi.add(form)
      }
      closeModal()
      fetchAddresses()
    } catch (err: any) {
      console.error('Failed to save address:', err)
      setAlertInfo({ title: t('alert'), message: err.response?.data?.error || t('saveFailed') })
    } finally {
      setSubmitting(false)
    }
  }

  // ===== 删除地址 =====
  const handleDelete = async (id: number) => {
    if (!confirm(t('confirmDelete'))) return
    try {
      await addressApi.remove(id)
      fetchAddresses()
    } catch (err: any) {
      setAlertInfo({ title: t('alert'), message: err.response?.data?.error || t('deleteFailed') })
    }
  }

  // ===== 设为默认 =====
  const handleSetDefault = async (addr: AddressData) => {
    try {
      await addressApi.update(addr.id, { ...addr, is_default: true })
      fetchAddresses()
    } catch (err: any) {
      setAlertInfo({ title: t('alert'), message: err.response?.data?.error || t('setFailed') })
    }
  }

  // ===== 表单字段更新 =====
  const updateField = (field: keyof AddressFormData, value: string | boolean) => {
    setForm(prev => ({ ...prev, [field]: value }))
  }

  return (
    <div className={styles.page}>
      {/* Breadcrumb */}
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>
          {t('breadcrumbMy')}
        </Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbAddresses')}</span>
      </div>

      <div className={styles.header}>
        <button className={styles.createBtn} onClick={openAddModal}>+ {t('createAddress')}</button>
      </div>
      

      {/* Loading */}
      {loading && (
        <div className={styles.loadingState}>
          <div className={styles.spinner} />
          <p>{t('loading')}</p>
        </div>
      )}

      {/* Empty */}
      {!loading && addresses.length === 0 && (
        <div className={styles.emptyState}>
          <p className={styles.emptyText}>{t('noAddresses')}</p>
        </div>
      )}

      {/* Address List */}
      {!loading && addresses.length > 0 && (
        <div className={styles.addressList}>
          {addresses.map(addr => (
            <div
              key={addr.id}
              className={`${styles.addressCard} ${addr.is_default ? styles.addressCardDefault : ''}`}
            >
              <div className={styles.addressInfo}>
                <div className={styles.addressTopRow}>
                  <span className={styles.addressName}>{addr.contact_name}</span>
                  <span className={styles.addressPhone}>{addr.phone}</span>
                  {addr.email && <span className={styles.addressEmail}>{addr.email}</span>}
                  {addr.is_default && <span className={styles.defaultBadge}>{t('default')}</span>}
                </div>
                <div className={styles.addressDetail}>
                  {[addr.country, addr.province, addr.city, addr.district, addr.address].filter(Boolean).join(' ')}
                </div>
                {addr.zip_code && (
                  <div className={styles.addressZip}>{t('zipCode')}：{addr.zip_code}</div>
                )}
              </div>
              <div className={styles.addressActions}>
                <button className={styles.actionBtn} onClick={() => openEditModal(addr)}>
                  <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                    <path d="M10.5 1.5L12.5 3.5L4.5 11.5L1.5 12.5L2.5 9.5L10.5 1.5Z" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round"/>
                  </svg>
                  {t('edit')}
                </button>
                {!addr.is_default && (
                  <button className={styles.setDefaultBtn} onClick={() => handleSetDefault(addr)}>
                    <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                      <path d="M7 1L8.8 4.6L12.8 5.2L9.9 8L10.6 12L7 10.2L3.4 12L4.1 8L1.2 5.2L5.2 4.6L7 1Z" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round"/>
                    </svg>
                    {t('setDefault')}
                  </button>
                )}
                <button className={styles.actionBtnDanger} onClick={() => handleDelete(addr.id)}>
                  <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                    <path d="M1.5 3.5H12.5M5 1.5H9M5.5 6V10.5M8.5 6V10.5M3 3.5L3.5 12C3.5 12.5523 3.94772 13 4.5 13H9.5C10.0523 13 10.5 12.5523 10.5 12L11 3.5" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" strokeLinejoin="round"/>
                  </svg>
                  {t('delete')}
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* ===== 地址表单弹窗 ===== */}
      {showModal && (
        <div className={styles.modalOverlay} onClick={closeModal}>
          <div className={styles.modal} onClick={e => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>{editingId ? t('editAddress') : t('createAddress')}</h2>
            <div className={styles.formGrid}>
              <div className={styles.formGroup}>
                <label className={styles.formLabel}>
                  {t('recipientNameTitle')}<span className={styles.formRequired}>*</span>
                </label>
                <input
                  className={styles.formInput}
                  placeholder={t('recipientName')}
                  value={form.contact_name}
                  onChange={e => updateField('contact_name', e.target.value)}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.formLabel}>
                  {t('phoneTitle')}<span className={styles.formRequired}>*</span>
                </label>
                <input
                  className={styles.formInput}
                  placeholder={t('phonePlaceholder')}
                  value={form.phone}
                  onChange={e => updateField('phone', e.target.value)}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.formLabel}>{t('email')}</label>
                <input
                  className={styles.formInput}
                  placeholder={t('optional')}
                  value={form.email}
                  onChange={e => updateField('email', e.target.value)}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.formLabel}>{t('country')}</label>
                <input
                  className={styles.formInput}
                  placeholder={t('countryPlaceholder')}
                  value={form.country}
                  onChange={e => updateField('country', e.target.value)}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.formLabel}>{t('stateProvince')}</label>
                <input
                  className={styles.formInput}
                  placeholder={t('stateProvincePlaceholder')}
                  value={form.province}
                  onChange={e => updateField('province', e.target.value)}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.formLabel}>{t('city')}</label>
                <input
                  className={styles.formInput}
                  placeholder={t('cityPlaceholder')}
                  value={form.city}
                  onChange={e => updateField('city', e.target.value)}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.formLabel}>{t('district')}</label>
                <input
                  className={styles.formInput}
                  placeholder={t('districtPlaceholder')}
                  value={form.district}
                  onChange={e => updateField('district', e.target.value)}
                />
              </div>
              <div className={styles.formGroup}>
                <label className={styles.formLabel}>{t('zipCode')}</label>
                <input
                  className={styles.formInput}
                  placeholder={t('zipCodePlaceholder')}
                  value={form.zip_code}
                  onChange={e => updateField('zip_code', e.target.value)}
                />
              </div>
              <div className={styles.formGroupFull}>
                <label className={styles.formLabel}>
                  {t('addressDetail')}<span className={styles.formRequired}>*</span>
                </label>
                <textarea
                  className={styles.formTextarea}
                  placeholder={t('addressDetailPlaceholder')}
                  value={form.address}
                  onChange={e => updateField('address', e.target.value)}
                />
              </div>
              <div className={styles.formCheckboxRow}>
                <input
                  type="checkbox"
                  className={styles.formCheckbox}
                  id="is_default"
                  checked={form.is_default}
                  onChange={e => updateField('is_default', e.target.checked)}
                />
                <label htmlFor="is_default" className={styles.formCheckboxLabel}>
                  {t('setDefaultAddress')}
                </label>
              </div>
            </div>
            <div className={styles.formActions}>
              <button className={styles.formCancelBtn} onClick={closeModal}>
                {t('cancel')}
              </button>
              <button
                className={styles.formSubmitBtn}
                onClick={handleSubmit}
                disabled={submitting}
              >
                {submitting ? t('saving') : t('save')}
              </button>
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
    </div>
  )
}
