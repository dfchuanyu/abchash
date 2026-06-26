'use client'

import { Fragment, useEffect, useMemo, useRef, useState } from 'react'
import { Link } from '@/i18n/navigation'
import { useLocale, useTranslations } from 'next-intl'
import { kycApi, resolveUploadUrl } from '@/lib/api'
import { countryCodes } from '@/lib/country-codes'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'

type KYCStatus = 'pending' | 'approved' | 'rejected'
type KYCViewStatus = KYCStatus | 'none'

interface KYCRecord {
  id: number
  status: KYCStatus
  full_name: string
  country: string
  id_type: string
  id_number: string
  id_front_url: string
  id_back_url?: string
  selfie_url: string
  address?: string
  admin_remark?: string
  created_at?: string
  reviewed_at?: string
}

export default function KYCPage() {
  const t = useTranslations('kyc')
  const locale = useLocale()
  const [loading, setLoading] = useState(true)
  const [kyc, setKyc] = useState<KYCRecord | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [uploading, setUploading] = useState<string | null>(null)
  const [showForm, setShowForm] = useState(false)
  const formRef = useRef<HTMLDivElement>(null)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  const splitName = (name: string) => {
    const trimmed = name.trim()
    if (!trimmed) {
      return { first: '', middle: '', last: '' }
    }
    const parts = trimmed.split(' ').filter(Boolean)
    if (parts.length === 1) {
      return { first: parts[0], middle: '', last: '' }
    }
    if (parts.length === 2) {
      return { first: parts[0], middle: '', last: parts[1] }
    }
    return { first: parts[0], middle: parts.slice(1, -1).join(' '), last: parts[parts.length - 1] }
  }

  const [step, setStep] = useState(1)
  const [form, setForm] = useState({
    country: '',
    id_type: '',
    id_front_url: '',
    id_back_url: '',
    first_name: '',
    middle_name: '',
    last_name: '',
    id_number: '',
    birth_date: '',
    residence_country: '',
    residence_state: '',
    residence_address: '',
    residence_postal: '',
    address_proof_url: '',
  })

  const status: KYCViewStatus = kyc?.status || 'none'
  const isLocked = status === 'pending' || status === 'approved'
  const countryOptions = useMemo(() => {
    const localeTag = locale === 'zh' ? 'zh-CN' : locale
    let display: Intl.DisplayNames | null = null
    try {
      if (typeof Intl !== 'undefined' && 'DisplayNames' in Intl) {
        display = new Intl.DisplayNames([localeTag], { type: 'region' })
      }
    } catch {
      display = null
    }
    let codes = countryCodes as readonly string[]
    try {
      if (typeof Intl !== 'undefined' && typeof Intl.supportedValuesOf === 'function') {
        const values = Intl.supportedValuesOf('region' as any)
        if (Array.isArray(values) && values.length > 0) {
          codes = values
        }
      }
    } catch {
      codes = countryCodes
    }
    const list = codes
      .map((code) => ({
        code,
        label: display?.of(code) || code,
      }))
      .filter((item) => item.label)
    list.sort((a, b) => a.label.localeCompare(b.label, localeTag, { sensitivity: 'base' }))
    return list
  }, [locale])
  const countrySet = useMemo(() => new Set(countryOptions.map((item) => item.label)), [countryOptions])

  useEffect(() => {
    fetchKYC()
  }, [])

  useEffect(() => {
    if (status === 'pending' || status === 'approved') {
      setShowForm(false)
    }
  }, [status])

  const fetchKYC = async () => {
    try {
      const res = await kycApi.getMy()
      const data = res.data?.data || null
      if (data) {
        const nameParts = splitName(data.full_name || '')
        setKyc(data)
        setForm({
          country: data.country || '',
          id_type: data.id_type || '',
          id_front_url: data.id_front_url || '',
          id_back_url: data.id_back_url || '',
          first_name: nameParts.first,
          middle_name: nameParts.middle,
          last_name: nameParts.last,
          id_number: data.id_number || '',
          birth_date: '',
          residence_country: data.country || '',
          residence_state: '',
          residence_address: data.address || '',
          residence_postal: '',
          address_proof_url: data.selfie_url || '',
        })
      }
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }

  const handleChange = (key: keyof typeof form, value: string) => {
    setForm((prev) => ({ ...prev, [key]: value }))
  }

  const handleUpload = async (key: 'id_front_url' | 'id_back_url' | 'address_proof_url', file?: File) => {
    if (!file) return
    setUploading(key)
    try {
      const res = await kycApi.upload(file)
      const url = resolveUploadUrl(res.data?.url || '')
      if (url) {
        setForm((prev) => ({ ...prev, [key]: url }))
      }
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || t('uploadFailed')
      setAlertInfo({ title: t('alert'), message: msg })
    } finally {
      setUploading(null)
    }
  }

  const step1Valid = !isLocked
    && form.country.trim()
    && form.id_type.trim()
    && form.id_front_url.trim()
  const step2Valid = !isLocked
    && form.first_name.trim()
    && form.last_name.trim()
    && form.id_number.trim()
  const step3Valid = !isLocked
    && form.residence_country.trim()
    && form.residence_state.trim()
    && form.residence_address.trim()
    && form.residence_postal.trim()
    && form.address_proof_url.trim()
  const canSubmit = step1Valid && step2Valid && step3Valid

  const handleSubmit = async () => {
    if (!canSubmit || submitting) return
    setSubmitting(true)
    try {
      const fullName = [form.first_name, form.middle_name, form.last_name]
        .map((v) => v.trim())
        .filter(Boolean)
        .join(' ')
      const address = [
        form.residence_country,
        form.residence_state,
        form.residence_address,
        form.residence_postal,
      ]
        .map((v) => v.trim())
        .filter(Boolean)
        .join(' ')
      const res = await kycApi.submit({
        full_name: fullName.trim(),
        country: form.country.trim(),
        id_type: form.id_type.trim(),
        id_number: form.id_number.trim(),
        id_front_url: form.id_front_url.trim(),
        id_back_url: form.id_back_url.trim() || undefined,
        selfie_url: form.address_proof_url.trim(),
        address: address || undefined,
      })
      setAlertInfo({ title: t('alert'), message: t('submitSuccess') })
      const next = res.data?.data || null
      setKyc(next)
      if (next?.status && next.status !== 'rejected') {
        setShowForm(false)
      }
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || t('submitFailed')
      setAlertInfo({ title: t('alert'), message: msg })
    } finally {
      setSubmitting(false)
    }
  }

  const handleStartVerify = () => {
    setShowForm(true)
    setStep(1)
    setTimeout(() => {
      formRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }, 50)
  }

  const submitLabel = isLocked
    ? t(`status_${status}`)
    : (status === 'rejected' ? t('resubmit') : t('submit'))

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>{t('breadcrumbMy')}</Link>
        <span className={styles.breadcrumbSep}>/</span>
        <Link href={`/${locale}/profile/account`} className={styles.breadcrumbLink}>{t('breadcrumbSettings')}</Link>
        <span className={styles.breadcrumbSep}>/</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbCurrent')}</span>
      </div>

      <div className={styles.pageTitle}>{t('title')}</div>

      {!showForm && (status === 'none' || status === 'rejected') && (
        <div className={styles.noticeCard}>
          <div className={styles.noticeContent}>
            {status === 'none' ? (
              <p className={styles.noticeText}>
                <span className={styles.noticeHighlight}>{t('notVerifiedHighlight')}</span>
                {t('notVerifiedDesc')}
              </p>
            ) : (
              <p className={styles.noticeText}>{t(`statusMessage_${status}`)}</p>
            )}
            <button className={styles.noticeButton} onClick={handleStartVerify}>
              {status === 'rejected' ? t('resubmit') : t('goVerify')}
            </button>
          </div>
          <img className={styles.noticeIllustration} src="/images/profile/kyc/kyc-unverified.png" />
        </div>
      )}

      {!showForm && status === 'pending' && (
        <div className={styles.noticeCard}>
          <div className={styles.noticeContent}>
            <p className={styles.noticeText}>
              <span className={styles.pendingticeHighlight}>{t('pendingStatus')}</span>
              {t('pendingStatusText')}
            </p>
            <p className={styles.pendingStatusDesc}>{t('pendingStatusDesc')}</p>
            <button className={styles.pendingButton} disabled>{t('pendingButton')}</button>
          </div>
          <img className={styles.noticeIllustration} src="/images/profile/kyc/kyc-pending.png" />
        </div>
      )}

      {!showForm && (status === 'approved') && (
        <div className={styles.noticeCard}>
          <div className={styles.noticeContent}>
            <p className={`${styles.noticeText} ${styles.approvedText}`}>
              <img src="/images/profile/kyc/kyc-icon.png" alt={t('statusApproved')} className={styles.statusIcon} />
              {t('statusApproved')}
            </p>
            <p className={styles.pendingStatusDesc}>{t('statusApprovedDesc')}</p>
            <button 
              className={`${styles.noticeButton} ${styles.approvedButton}`}
              onClick={() => window.location.href = `/${locale}/miners`}
            >
              {t('statusApprovedButton')}
            </button>
          </div>
        </div>
      )}

      {kyc?.status === 'rejected' && kyc.admin_remark && (
        <div className={styles.rejectedBox}>
          <span className={styles.rejectedTitle}>{t('rejectedReason')}</span>
          <span className={styles.rejectedText}>{kyc.admin_remark}</span>
        </div>
      )}

      {showForm && (
        <>
          <div className={styles.stepper}>
            {['01', '02', '03'].map((item, index) => {
              const current = index + 1
              const isActive = step >= current;
              let imgSrc = `/images/profile/kyc/step${current}${ (current > 1 && !isActive) ? '-no' : '' }.png`;
              return (
                <div key={item} className={styles.stepItem}>
                  <img 
                    src={imgSrc} 
                    alt={`Step ${item}`} 
                    className={styles.stepImage} 
                  />
                  {current < 3 && (
                    <div className={`${styles.grayArrowLine} ${step > current ? styles.blueArrowLine : ''}`} />
                  )}
                </div>
              )
            })}
          </div>

          <div ref={formRef} className={styles.formCard}>
            {loading ? (
              <div className={styles.loading}>{t('loading')}</div>
            ) : (
              <>
                <div className={styles.stepHint}><span className={styles.tip}>*</span>{t(`stepHint${step}`)}</div>
              {step === 1 && (
                <div className={styles.section}>
                  <div className={styles.formGrid}>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}><span className={styles.tip}>*</span>{t('nationality')}</label>
                      <select
                        className={styles.formSelect}
                        value={form.country}
                        onChange={(e) => handleChange('country', e.target.value)}
                        disabled={isLocked}
                      >
                        <option value="" disabled>{t('nationalityPlaceholder')}</option>
                        {form.country && !countrySet.has(form.country) && (
                          <option value={form.country}>{form.country}</option>
                        )}
                        {countryOptions.map((item) => (
                          <option key={item.code} value={item.label}>{item.label}</option>
                        ))}
                      </select>
                    </div>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}><span className={styles.tip}>*</span>{t('idType')}</label>
                      <select
                        className={styles.formSelect}
                        value={form.id_type}
                        onChange={(e) => handleChange('id_type', e.target.value)}
                        disabled={isLocked}
                      >
                        <option value="" disabled>{t('selectPlaceholder')}</option>
                        <option value="passport">{t('idTypePassport')}</option>
                        <option value="id_card">{t('idTypeIdCard')}</option>
                        <option value="driver_license">{t('idTypeDriver')}</option>
                      </select>
                    </div>
                  </div>
                  <div className={styles.uploadSingle}>
                    <div className={styles.uploadLabel}><span className={styles.tip}>*</span>{t('idPhoto')}</div>
                    <label className={styles.uploadDrop}>
                      {form.id_front_url ? (
                        <img src={form.id_front_url} alt="" className={styles.uploadPreview} />
                      ) : (
                        <div className={styles.uploadPlaceholder}>
                          <span className={styles.uploadPlus}>＋</span>
                          <span className={styles.uploadHintText}>
                            {uploading === 'id_front_url' ? t('uploading') : t('idUploadHint')}
                          </span>
                        </div>
                      )}
                      <input
                        type="file"
                        accept="image/*"
                        className={styles.fileInput}
                        disabled={isLocked || uploading !== null}
                        onChange={(e) => handleUpload('id_front_url', e.target.files?.[0])}
                      />
                    </label>
                    <div className={styles.uploadSpec}>{t('idUploadSpec')}</div>
                  </div>
                </div>
              )}

              {step === 2 && (
                <div className={styles.section}>
                  <div className={styles.formGrid}>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}><span className={styles.tip}>*</span>{t('firstName')}</label>
                      <input
                        className={styles.formInput}
                        value={form.first_name}
                        onChange={(e) => handleChange('first_name', e.target.value)}
                        disabled={isLocked}
                        placeholder={t('firstNamePlaceholder')}
                      />
                    </div>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}><span className={styles.tip}>*</span>{t('lastName')}</label>
                      <input
                        className={styles.formInput}
                        value={form.last_name}
                        onChange={(e) => handleChange('last_name', e.target.value)}
                        disabled={isLocked}
                        placeholder={t('lastNamePlaceholder')}
                      />
                    </div>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}>{t('middleName')}</label>
                      <input
                        className={styles.formInput}
                        value={form.middle_name}
                        onChange={(e) => handleChange('middle_name', e.target.value)}
                        disabled={isLocked}
                        placeholder={t('middleNamePlaceholder')}
                      />
                    </div>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}>
                        <span className={styles.tip}>*</span>
                        {t('idNumber')}
                        <span className={styles.idNumberTip}>{t('idNumberTip')}</span>
                      </label>
                      <input
                        className={styles.formInput}
                        value={form.id_number}
                        onChange={(e) => handleChange('id_number', e.target.value)}
                        disabled={isLocked}
                        placeholder={t('idNumberPlaceholder')}
                      />
                    </div>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}>{t('birthDate')}</label>
                      <input
                        className={styles.formInput}
                        type="date"
                        value={form.birth_date}
                        onChange={(e) => handleChange('birth_date', e.target.value)}
                        disabled={isLocked}
                      />
                    </div>
                  </div>
                </div>
              )}

              {step === 3 && (
                <div className={styles.section}>
                  <div className={styles.formGrid}>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}><span className={styles.tip}>*</span>{t('residenceCountry')}</label>
                      <select
                        className={styles.formSelect}
                        value={form.residence_country}
                        onChange={(e) => handleChange('residence_country', e.target.value)}
                        disabled={isLocked}
                      >
                        <option value="" disabled>{t('residenceCountryPlaceholder')}</option>
                        {form.residence_country && !countrySet.has(form.residence_country) && (
                          <option value={form.residence_country}>{form.residence_country}</option>
                        )}
                        {countryOptions.map((item) => (
                          <option key={item.code} value={item.label}>{item.label}</option>
                        ))}
                      </select>
                    </div>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}><span className={styles.tip}>*</span>{t('residenceState')}</label>
                      <input
                        className={styles.formInput}
                        value={form.residence_state}
                        onChange={(e) => handleChange('residence_state', e.target.value)}
                        disabled={isLocked}
                        placeholder={t('residenceStatePlaceholder')}
                      />
                    </div>
                    <div className={styles.formGroupWide}>
                      <label className={styles.formLabel}><span className={styles.tip}>*</span>{t('residenceAddress')}</label>
                      <input
                        className={styles.formInput}
                        value={form.residence_address}
                        onChange={(e) => handleChange('residence_address', e.target.value)}
                        disabled={isLocked}
                        placeholder={t('residenceAddressPlaceholder')}
                      />
                    </div>
                    <div className={styles.formGroup}>
                      <label className={styles.formLabel}><span className={styles.tip}>*</span>{t('residencePostal')}</label>
                      <input
                        className={styles.formInput}
                        value={form.residence_postal}
                        onChange={(e) => handleChange('residence_postal', e.target.value)}
                        disabled={isLocked}
                        placeholder={t('residencePostalPlaceholder')}
                      />
                    </div>
                  </div>
                  <div className={styles.uploadSingle}>
                    <div className={styles.uploadLabel}><span className={styles.tip}>*</span>{t('addressProof')}</div>
                    <label className={styles.uploadDrop}>
                      {form.address_proof_url ? (
                        <img src={form.address_proof_url} alt="" className={styles.uploadPreview} />
                      ) : (
                        <div className={styles.uploadPlaceholder}>
                          <span className={styles.uploadPlus}>＋</span>
                          <span className={styles.uploadHintText}>
                            {uploading === 'address_proof_url' ? t('uploading') : t('idUploadHint')}
                          </span>
                        </div>
                      )}
                      <input
                        type="file"
                        accept="image/*"
                        className={styles.fileInput}
                        disabled={isLocked || uploading !== null}
                        onChange={(e) => handleUpload('address_proof_url', e.target.files?.[0])}
                      />
                    </label>
                  </div>
                  <div className={styles.uploadSpec}>{t('addressProofTip')}</div>
                </div>
              )}

              {/*<div className={styles.noticeBox}>
                <p className={styles.noticeTitle}>{t('noticeTitle')}</p>
                <p className={styles.noticeTextSmall}>{t('noticeDesc')}</p>
              </div>
              */}

              <div className={styles.actions}>
                {step > 1 && (
                  <button
                    className={styles.prevBtn}
                    disabled={submitting}
                    onClick={() => setStep((prev) => Math.max(1, prev - 1))}
                  >
                    {t('prevStep')}
                  </button>
                )}
                {step < 3 && (
                  <button
                    className={styles.nextBtn}
                    disabled={!((step === 1 && step1Valid) || (step === 2 && step2Valid)) || submitting}
                    onClick={() => setStep((prev) => Math.min(3, prev + 1))}
                  >
                    {t('nextStep')}
                  </button>
                )}
                {step === 3 && (
                  <button
                    className={styles.submitBtn}
                    disabled={!canSubmit || submitting}
                    onClick={handleSubmit}
                  >
                    {submitting ? t('submitting') : submitLabel}
                  </button>
                )}
              </div>
            </>
          )}
        </div>
      </>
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
