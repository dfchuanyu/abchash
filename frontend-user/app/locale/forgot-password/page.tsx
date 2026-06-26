'use client'

import { useState } from 'react'
import { useRouter, Link } from '@/i18n/navigation'
import { message } from 'antd'
import { EyeOutlined, EyeInvisibleOutlined } from '@ant-design/icons'
import { useTranslations, useLocale } from 'next-intl'
import { api } from '@/lib/api'
import styles from './page.module.css'

type Step = 'email' | 'reset'

export default function ForgotPasswordPage() {
  const router = useRouter()
  const t = useTranslations('forgotPassword')
  const locale = useLocale()
  const [loading, setLoading] = useState(false)
  const [step, setStep] = useState<Step>('email')
  const [showPassword, setShowPassword] = useState(false)
  const [showConfirmPassword, setShowConfirmPassword] = useState(false)
  const [countdown, setCountdown] = useState(0)
  const [formData, setFormData] = useState({
    email: '',
    code: '',
    newPassword: '',
    confirmPassword: '',
  })

  const handleSendCode = async () => {
    if (!formData.email) {
      message.error(t('pleaseEnterEmail'))
      return
    }

    try {
      await api.post('/auth/forgot-password', { email: formData.email })
      message.success(t('codeSentToEmail'))

      if (step === 'email') {
        setStep('reset')
      }

      setCountdown(60)
      const timer = setInterval(() => {
        setCountdown((prev) => {
          if (prev <= 1) {
            clearInterval(timer)
            return 0
          }
          return prev - 1
        })
      }, 1000)
    } catch (error: any) {
      message.error(error.response?.data?.error || t('sendCodeFailed'))
    }
  }

  const handleResetPassword = async (e: React.FormEvent) => {
    e.preventDefault()

    if (!formData.code || !formData.newPassword || !formData.confirmPassword) {
      message.error(t('fillAllFields'))
      return
    }

    if (formData.newPassword !== formData.confirmPassword) {
      message.error(t('passwordMismatch'))
      return
    }

    if (formData.newPassword.length < 8 || formData.newPassword.length > 20) {
      message.error(t('passwordLength'))
      return
    }

    setLoading(true)
    try {
      await api.post('/auth/reset-password', {
        email: formData.email,
        code: formData.code,
        new_password: formData.newPassword,
      })
      message.success(t('resetSuccess'))
      router.push(`/${locale}/login`)
    } catch (error: any) {
      message.error(error.response?.data?.error || t('resetFailed'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className={styles.container}>
      <div className={styles.backgroundEffects}>
        <div className={styles.glow1} />
        <div className={styles.glow2} />
      </div>

      <div className={styles.logo}>
        <img src="/images/logo/logo-icon.svg" alt="ABCHash" className={styles.logoIcon} />
        <span className={styles.logoText}>ABCHash</span>
      </div>

      <div className={styles.card}>
        <div className={styles.header}>
          <h1 className={styles.title}>{t('title')}</h1>
          <p className={styles.subtitle}>
            {step === 'email' ? t('enterEmail') : t('setNewPassword')}
          </p>
        </div>

        {step === 'email' ? (
          <div className={styles.form}>
            <div className={styles.formGroup}>
              <div className={styles.inputWrapper}>
                <input
                  type="email"
                  className={styles.input}
                  placeholder={t('emailPlaceholder')}
                  value={formData.email}
                  onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                />
              </div>
            </div>
            <button type="button" className={styles.submitButton} onClick={handleSendCode}>
              {t('sendCode')}
            </button>
          </div>
        ) : (
          <form className={styles.form} onSubmit={handleResetPassword}>
            <div className={styles.formGroup}>
              <div className={styles.inputWrapper}>
                <input type="email" className={`${styles.input} ${styles.inputDisabled}`} value={formData.email} disabled />
              </div>
            </div>

            <div className={styles.formGroup}>
              <div className={styles.inputWrapper}>
                <input
                  type="text"
                  className={styles.input}
                  placeholder={t('codePlaceholder')}
                  value={formData.code}
                  onChange={(e) => setFormData({ ...formData, code: e.target.value })}
                />
                <button type="button" className={styles.codeButton} onClick={handleSendCode} disabled={countdown > 0}>
                  {countdown > 0 ? `${countdown}s` : t('resend')}
                </button>
              </div>
            </div>

            <div className={styles.formGroup}>
              <div className={styles.inputWrapper}>
                <input
                  type={showPassword ? 'text' : 'password'}
                  className={`${styles.input} ${styles.inputWithIcon}`}
                  placeholder={t('newPasswordPlaceholder')}
                  value={formData.newPassword}
                  onChange={(e) => setFormData({ ...formData, newPassword: e.target.value })}
                />
                <button type="button" className={styles.passwordToggle} onClick={() => setShowPassword(!showPassword)}>
                  {showPassword ? <EyeOutlined /> : <EyeInvisibleOutlined />}
                </button>
              </div>
            </div>

            <div className={styles.formGroup}>
              <div className={styles.inputWrapper}>
                <input
                  type={showConfirmPassword ? 'text' : 'password'}
                  className={`${styles.input} ${styles.inputWithIcon}`}
                  placeholder={t('confirmPasswordPlaceholder')}
                  value={formData.confirmPassword}
                  onChange={(e) => setFormData({ ...formData, confirmPassword: e.target.value })}
                />
                <button type="button" className={styles.passwordToggle} onClick={() => setShowConfirmPassword(!showConfirmPassword)}>
                  {showConfirmPassword ? <EyeOutlined /> : <EyeInvisibleOutlined />}
                </button>
              </div>
              <p className={styles.passwordHint}>{t('passwordHint')}</p>
            </div>

            <button type="submit" className={styles.submitButton} disabled={loading}>
              {loading ? t('resetting') : t('confirmReset')}
            </button>
          </form>
        )}

        <div className={styles.loginLink}>
          {t('rememberPassword')}
          <Link href={`/${locale}/login`}>{t('backToLogin')}</Link>
        </div>
      </div>
    </div>
  )
}
