'use client'

import { useState, useEffect, useRef } from 'react'
import { Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { userApi, addressApi, authApi } from '@/lib/api'
import styles from './page.module.css'
import Alert from '@/app/components/Alert'

interface UserInfo {
  id: number
  uid: string
  username: string
  email: string
  phone: string
  avatar: string
  status: string
}

interface ShippingAddress {
  id: number
  contact_name: string
  phone: string
  address: string
  city: string
  province: string
  country: string
  zip_code: string
  is_default: boolean
}

type ModalType = 'loginPwd' | 'fundPwd' | 'email' | 'phone' | 'username' | null

export default function AccountSettingsPage() {
  const t = useTranslations('account')
  const tc = useTranslations('common')
  const locale = useLocale()

  const [user, setUser] = useState<UserInfo | null>(null)
  const [hasFundPassword, setHasFundPassword] = useState(false)
  const [defaultAddress, setDefaultAddress] = useState<ShippingAddress | null>(null)
  const [loading, setLoading] = useState(true)
  const [activeModal, setActiveModal] = useState<ModalType>(null)
  const [submitting, setSubmitting] = useState(false)
  const [alertInfo, setAlertInfo] = useState<{ title: string; message: string } | null>(null)

  // Form states
  const [oldPwd, setOldPwd] = useState('')
  const [newPwd, setNewPwd] = useState('')
  const [confirmPwd, setConfirmPwd] = useState('')
  const [newEmail, setNewEmail] = useState('')
  const [emailCode, setEmailCode] = useState('')
  const [phoneNum, setPhoneNum] = useState('')
  const [newUsername, setNewUsername] = useState('')
  const [codeCooldown, setCodeCooldown] = useState(0)

  const avatarInputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    fetchData()
  }, [])

  useEffect(() => {
    if (codeCooldown > 0) {
      const timer = setTimeout(() => setCodeCooldown(codeCooldown - 1), 1000)
      return () => clearTimeout(timer)
    }
  }, [codeCooldown])

  const fetchData = async () => {
    try {
      const [userRes, addrRes] = await Promise.all([
        userApi.getMe(),
        addressApi.list(),
      ])
      const userData = userRes.data
      setUser(userData?.user || null)
      setHasFundPassword(userData?.has_fund_password || false)

      const addresses: ShippingAddress[] = addrRes.data?.data || addrRes.data?.addresses || []
      const def = addresses.find((a) => a.is_default) || addresses[0] || null
      setDefaultAddress(def)
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }

  const handleCopy = (text: string) => {
    navigator.clipboard.writeText(text.replace(/\s/g, ''))
    setAlertInfo({ title: t('alert'), message: tc('copied') })
  }

  const maskEmail = (email: string) => {
    const [local, domain] = email.split('@')
    if (!domain) return email
    return `${local[0]}${'*'.repeat(Math.max(local.length - 1, 4))}@${domain}`
  }

  const maskPhone = (phone: string) => {
    if (phone.length <= 4) return phone
    return phone.slice(0, 3) + '****' + phone.slice(-4)
  }

  const resetForm = () => {
    setOldPwd('')
    setNewPwd('')
    setConfirmPwd('')
    setNewEmail('')
    setEmailCode('')
    setPhoneNum('')
    setNewUsername('')
  }

  const openModal = (type: ModalType) => {
    resetForm()
    setActiveModal(type)
  }

  const closeModal = () => {
    setActiveModal(null)
    resetForm()
  }

  const handleSendCode = async () => {
    if (!newEmail || codeCooldown > 0) return
    try {
      await authApi.sendCode(newEmail)
      setCodeCooldown(60)
      setAlertInfo({ title: t('alert'), message: t('codeSent') })
    } catch {
      // ignore
    }
  }

  const handleSubmitLoginPwd = async () => {
    if (newPwd !== confirmPwd) { setAlertInfo({ title: t('alert'), message: t('passwordMismatch') }); return }
    setSubmitting(true)
    try {
      await userApi.changePassword(oldPwd, newPwd)
      setAlertInfo({ title: t('alert'), message: t('changeSuccess') })
      closeModal()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Error'
      setAlertInfo({ title: t('alert'), message: msg })
    } finally { setSubmitting(false) }
  }

  const handleSubmitFundPwd = async () => {
    if (newPwd !== confirmPwd) { setAlertInfo({ title: t('alert'), message: t('passwordMismatch') }); return }
    setSubmitting(true)
    try {
      await userApi.setFundPassword({
        old_password: hasFundPassword ? oldPwd : undefined,
        new_password: newPwd,
      })
      setAlertInfo({ title: t('alert'), message: hasFundPassword ? t('changeSuccess') : t('setSuccess') })
      setHasFundPassword(true)
      closeModal()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Error'
      setAlertInfo({ title: t('alert'), message: msg })
    } finally { setSubmitting(false) }
  }

  const handleSubmitEmail = async () => {
    setSubmitting(true)
    try {
      await userApi.changeEmail({ new_email: newEmail, code: emailCode })
      setAlertInfo({ title: t('alert'), message: t('changeSuccess') })
      closeModal()
      fetchData()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Error'
      setAlertInfo({ title: t('alert'), message: msg })
    } finally { setSubmitting(false) }
  }

  const handleSubmitPhone = async () => {
    setSubmitting(true)
    try {
      await userApi.changePhone({ phone: phoneNum })
      setAlertInfo({ title: t('alert'), message: t('bindSuccess') })
      closeModal()
      fetchData()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Error'
      setAlertInfo({ title: t('alert'), message: msg })
    } finally { setSubmitting(false) }
  }

  const handleSubmitUsername = async () => {
    setSubmitting(true)
    try {
      await userApi.updateMe({ username: newUsername })
      setAlertInfo({ title: t('alert'), message: t('changeSuccess') })
      closeModal()
      fetchData()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Error'
      setAlertInfo({ title: t('alert'), message: msg })
    } finally { setSubmitting(false) }
  }

  const handleAvatarChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    try {
      await userApi.uploadAvatar(file)
      setAlertInfo({ title:t('alert'), message:t('uploadSuccess')})
      fetchData()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Error'
      setAlertInfo({ title: t('alert'), message: msg })
    }
  }

  const formatAddress = (addr: ShippingAddress) => {
    return [addr.address, addr.city, addr.province, addr.country].filter(Boolean).join(', ')
  }

  if (loading) {
    return <div className={styles.page}><p style={{ color: 'rgba(255,255,255,0.5)', padding: 40 }}>{t('loading')}</p></div>
  }

  return (
    <div className={styles.page}>
      {/* Breadcrumb */}
      <div className={styles.breadcrumb}>
        <Link href={`/${locale}/profile/assets`} className={styles.breadcrumbLink}>{t('breadcrumbMy')}</Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <Link href={`/${locale}/profile/account`} className={styles.breadcrumbLink}>{t('breadcrumbSettings')}</Link>
        <span className={styles.breadcrumbLink}>{' / '}</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbCurrent')}</span>
      </div>

      {/* A. 基础信息 */}
      <div className={styles.sectionCard}>
        <h2 className={styles.sectionTitle}>{t('basicInfo')}</h2>
        <div className={styles.infoGrid}>
          <div className={styles.infoItem}>
            <span className={styles.infoLabel}>{t('username')}</span>
            <span className={styles.infoValue}>{user?.email || '-'}</span>
          </div>
          <div className={styles.infoItem}>
            <span className={styles.infoLabel}>{t('uid')}</span>
            <span className={styles.infoValue}>{user?.uid || '-'}</span>
            {user?.uid && (
              <span className={styles.copyIcon} onClick={() => handleCopy(user.uid)} title={tc('copy')}>
                📋
              </span>
            )}
          </div>
        </div>
      </div>

      {/* B. 邮寄信息 */}
      <div className={styles.sectionCard}>
        <div className={styles.mailingHeader}>
          <h2 className={styles.sectionTitle} style={{ margin: 0 }}>{t('mailingInfo')}</h2>
          <Link href={`/${locale}/profile/addresses`} className={styles.manageAddressBtn}>
            <span className={styles.manageAddressIcon}>
              <img src="/images/profile/address-icon.png" alt={t('manageAddress')} width={18} height={18} />
            </span>
            {t('manageAddress')}
          </Link>
        </div>
        {defaultAddress ? (
          <div className={styles.mailingGrid}>
            <div className={styles.mailingItem}>
              <span className={styles.mailingLabel}>{t('recipientName')}</span>
              <span className={styles.mailingValue}>{defaultAddress.contact_name}</span>
            </div>
            <div className={styles.mailingItem}>
              <span className={styles.mailingLabel}>{t('recipientAddress')}</span>
              <span className={styles.mailingValue}>{formatAddress(defaultAddress)}</span>
            </div>
            <div className={styles.mailingItem}>
              <span className={styles.mailingLabel}>{t('postalCode')}</span>
              <span className={styles.mailingValue}>{defaultAddress.zip_code || '-'}</span>
            </div>
            <div className={styles.mailingItem}>
              <span className={styles.mailingLabel}>{t('phone')}</span>
              <span className={styles.mailingValue}>{defaultAddress.phone || '-'}</span>
            </div>
          </div>
        ) : (
          <p style={{ color: 'rgba(255,255,255,0.5)', fontSize: 14 }}>{t('noAddress')}</p>
        )}
      </div>

      {/* C. 安全密码 */}
      <div className={styles.securityCard}>
        <div className={`${styles.securityLeftPanel} ${styles.securityLeftPanelBlue}`}>
          <div className={styles.securityLeftPattern} />
          <span className={styles.securityLeftTitle}>{t('securityPassword')}</span>
        </div>
        <div className={styles.securityContent}>
          <div className={styles.securityRow}>
            <div className={styles.securityInfo}>
              <span className={`${styles.securityItemTitle} ${styles.securityItemTitleBlue}`}>{t('loginPassword')}</span>
              <span className={styles.securityItemDesc}>{t('protectAccount')}</span>
            </div>
            <div className={styles.securityActions}>
              <span className={`${styles.securityStatus} ${styles.statusSet}`}>
                {tc('notSet')}
              </span>
              <button className={styles.settingBtn} onClick={() => openModal('loginPwd')}>{tc('set')}</button>
            </div>
          </div>
          <div className={styles.securityDivider} />
          <div className={styles.securityRow}>
            <div className={styles.securityInfo}>
              <span className={`${styles.securityItemTitle} ${styles.securityItemTitleBlue}`}>{t('fundPassword')}</span>
              <span className={styles.securityItemDesc}>{t('protectAssets')}</span>
            </div>
            <div className={styles.securityActions}>
              <span className={`${styles.securityStatus} ${hasFundPassword ? styles.statusSet : styles.statusNotSet}`}>
                {hasFundPassword ? tc('set') : tc('notSet')}
              </span>
              <button className={styles.settingBtn} onClick={() => openModal('fundPwd')}>
                {hasFundPassword ? tc('change') : tc('set')}
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* D. 安全验证 */}
      <div className={styles.securityCard}>
        <div className={`${styles.securityLeftPanel} ${styles.securityLeftPanelCyan}`}>
          <div className={styles.securityLeftPattern} />
          <span className={styles.securityLeftTitle}>{t('securityVerification')}</span>
        </div>
        <div className={styles.securityContent}>
          <div className={styles.securityRow}>
            <div className={styles.securityInfo}>
              <span className={`${styles.securityItemTitle} ${styles.securityItemTitleCyan}`}>{t('email')}</span>
              <span className={styles.securityItemDesc}>{t('protectTransaction')}</span>
            </div>
            <div className={styles.securityActions}>
              <span className={`${styles.securityStatus} ${styles.statusSet}`}>
                {user?.email ? maskEmail(user.email) : '-'}
              </span>
              <button className={styles.settingBtn} onClick={() => openModal('email')}>{tc('change')}</button>
            </div>
          </div>
          <div className={styles.securityDivider} />
          <div className={styles.securityRow}>
            <div className={styles.securityInfo}>
              <span className={`${styles.securityItemTitle} ${styles.securityItemTitleCyan}`}>{t('phone2')}</span>
              <span className={styles.securityItemDesc}>{t('protectTransaction')}</span>
            </div>
            <div className={styles.securityActions}>
              <span className={`${styles.securityStatus} ${user?.phone ? styles.statusSet : styles.statusNotSet}`}>
                {user?.phone ? maskPhone(user.phone) : tc('notBound')}
              </span>
              <button className={styles.settingBtn} onClick={() => openModal('phone')}>
                {user?.phone ? tc('change') : tc('set')}
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* E. 账户信息 */}
      <div className={styles.securityCard}>
        <div className={`${styles.securityLeftPanel} ${styles.securityLeftPanelOrange}`}>
          <div className={styles.securityLeftPattern} />
          <span className={styles.securityLeftTitle}>{t('accountInfo')}</span>
        </div>
        <div className={styles.securityContent}>
          <div className={styles.securityRow}>
            <div className={styles.securityInfo}>
              <span className={`${styles.securityItemTitle} ${styles.securityItemTitleOrange}`}>{t('accountName')}</span>
              <span className={styles.securityItemDesc}>{t('accountNameDesc')}</span>
            </div>
            <div className={styles.securityActions}>
              <span className={`${styles.securityStatus} ${styles.statusSet}`}>{user?.username || '-'}</span>
              <button className={styles.settingBtn} onClick={() => openModal('username')}>{tc('change')}</button>
            </div>
          </div>
          <div className={styles.securityDivider} />
          <div className={styles.securityRow}>
            <div className={styles.securityInfo}>
              <span className={`${styles.securityItemTitle} ${styles.securityItemTitleOrange}`}>{t('accountAvatar')}</span>
              <span className={styles.securityItemDesc}>{t('accountAvatarDesc')}</span>
            </div>
            <div className={styles.securityActions}>
              <div className={styles.avatarWrapper}>
                {user?.avatar ? (
                  <img src={user.avatar.startsWith('http') ? user.avatar : `http://localhost:8080${user.avatar}`} alt="" className={styles.avatar} />
                ) : (
                  <div className={styles.avatarPlaceholder}>👤</div>
                )}
              </div>
              <button className={styles.settingBtn} onClick={() => avatarInputRef.current?.click()}>{tc('change')}</button>
              <input
                ref={avatarInputRef}
                type="file"
                accept="image/*"
                className={styles.hiddenInput}
                onChange={handleAvatarChange}
              />
            </div>
          </div>
        </div>
      </div>

      {/* ===== Modals ===== */}

      {/* 修改登录密码 */}
      {activeModal === 'loginPwd' && (
        <div className={styles.modalOverlay} onClick={closeModal}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <button className={styles.modalClose} onClick={closeModal}>✕</button>
            <h2 className={styles.modalTitle}>{t('modalChangeLoginPwd')}</h2>
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('oldPassword')}</label>
              <input type="password" className={styles.formInput} value={oldPwd} onChange={(e) => setOldPwd(e.target.value)} />
            </div>
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('newPassword')}</label>
              <input type="password" className={styles.formInput} value={newPwd} onChange={(e) => setNewPwd(e.target.value)} />
            </div>
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('confirmPassword')}</label>
              <input type="password" className={styles.formInput} value={confirmPwd} onChange={(e) => setConfirmPwd(e.target.value)} />
            </div>
            <div className={styles.modalActions}>
              <button className={styles.modalCancelBtn} onClick={closeModal}>{t('cancel')}</button>
              <button className={styles.modalConfirmBtn} onClick={handleSubmitLoginPwd} disabled={submitting || !oldPwd || !newPwd || !confirmPwd}>
                {t('confirm')}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* 设置/修改资金密码 */}
      {activeModal === 'fundPwd' && (
        <div className={styles.modalOverlay} onClick={closeModal}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <button className={styles.modalClose} onClick={closeModal}>✕</button>
            <h2 className={styles.modalTitle}>{hasFundPassword ? t('modalChangeFundPwd') : t('modalSetFundPwd')}</h2>
            {hasFundPassword && (
              <div className={styles.formGroup}>
                <label className={styles.formGroupLabel}>{t('oldPassword')}</label>
                <input type="password" className={styles.formInput} value={oldPwd} onChange={(e) => setOldPwd(e.target.value)} />
              </div>
            )}
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('newPassword')}</label>
              <input type="password" className={styles.formInput} value={newPwd} onChange={(e) => setNewPwd(e.target.value)} />
            </div>
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('confirmPassword')}</label>
              <input type="password" className={styles.formInput} value={confirmPwd} onChange={(e) => setConfirmPwd(e.target.value)} />
            </div>
            <div className={styles.modalActions}>
              <button className={styles.modalCancelBtn} onClick={closeModal}>{t('cancel')}</button>
              <button className={styles.modalConfirmBtn} onClick={handleSubmitFundPwd} disabled={submitting || !newPwd || !confirmPwd || (hasFundPassword && !oldPwd)}>
                {t('confirm')}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* 更改邮箱 */}
      {activeModal === 'email' && (
        <div className={styles.modalOverlay} onClick={closeModal}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <button className={styles.modalClose} onClick={closeModal}>✕</button>
            <h2 className={styles.modalTitle}>{t('modalChangeEmail')}</h2>
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('newEmail')}</label>
              <input type="email" className={styles.formInput} value={newEmail} onChange={(e) => setNewEmail(e.target.value)} />
            </div>
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('verifyCode')}</label>
              <div className={styles.codeRow}>
                <input type="text" className={`${styles.formInput} ${styles.codeInput}`} value={emailCode} onChange={(e) => setEmailCode(e.target.value)} />
                <button className={styles.sendCodeBtn} onClick={handleSendCode} disabled={!newEmail || codeCooldown > 0}>
                  {codeCooldown > 0 ? `${codeCooldown}s` : t('sendCode')}
                </button>
              </div>
            </div>
            <div className={styles.modalActions}>
              <button className={styles.modalCancelBtn} onClick={closeModal}>{t('cancel')}</button>
              <button className={styles.modalConfirmBtn} onClick={handleSubmitEmail} disabled={submitting || !newEmail || !emailCode}>
                {t('confirm')}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* 绑定手机 */}
      {activeModal === 'phone' && (
        <div className={styles.modalOverlay} onClick={closeModal}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <button className={styles.modalClose} onClick={closeModal}>✕</button>
            <h2 className={styles.modalTitle}>{user?.phone ? t('modalChangePhone') : t('modalBindPhone')}</h2>
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('phoneNumber')}</label>
              <input type="tel" className={styles.formInput} value={phoneNum} onChange={(e) => setPhoneNum(e.target.value)} />
            </div>
            <div className={styles.modalActions}>
              <button className={styles.modalCancelBtn} onClick={closeModal}>{t('cancel')}</button>
              <button className={styles.modalConfirmBtn} onClick={handleSubmitPhone} disabled={submitting || !phoneNum}>
                {t('confirm')}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* 修改用户名 */}
      {activeModal === 'username' && (
        <div className={styles.modalOverlay} onClick={closeModal}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <button className={styles.modalClose} onClick={closeModal}>✕</button>
            <h2 className={styles.modalTitle}>{t('modalChangeUsername')}</h2>
            <div className={styles.formGroup}>
              <label className={styles.formGroupLabel}>{t('newUsername')}</label>
              <input type="text" className={styles.formInput} value={newUsername} onChange={(e) => setNewUsername(e.target.value)} />
            </div>
            <div className={styles.modalActions}>
              <button className={styles.modalCancelBtn} onClick={closeModal}>{t('cancel')}</button>
              <button className={styles.modalConfirmBtn} onClick={handleSubmitUsername} disabled={submitting || !newUsername}>
                {t('confirm')}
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
