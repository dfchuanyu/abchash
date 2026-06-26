'use client'

import { useState, useEffect } from 'react'
import { useRouter, Link, useSearchParams } from '@/i18n/navigation'
import { App } from 'antd'
import { EyeOutlined, EyeInvisibleOutlined } from '@ant-design/icons'
import { useTranslations, useLocale } from 'next-intl'
import { api } from '@/lib/api'
import styles from './page.module.css'

function extractErrorMessage(error: any, fallback: string): string {
  const data = error?.response?.data
  if (typeof data?.error === 'string') return data.error
  if (typeof data?.message === 'string') return data.message
  if (typeof error?.message === 'string' && error.message !== 'Request failed with status code 400') return error.message
  return fallback
}

export default function RegisterPage() {
  const router = useRouter()
  const t = useTranslations('register')
  const locale = useLocale()
  const { message } = App.useApp()
  const [loading, setLoading] = useState(false)
  const [showPassword, setShowPassword] = useState(false)
  const [refCode, setRefCode] = useState('')

  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const ref = params.get('ref')
    if (ref) {
      localStorage.setItem('channel_ref', ref)
      setRefCode(ref)
    } else {
      const stored = localStorage.getItem('channel_ref')
      if (stored) setRefCode(stored)
    }
  }, [])
  const [showConfirmPassword, setShowConfirmPassword] = useState(false)
  const [countdown, setCountdown] = useState(0)
  const [agreed, setAgreed] = useState(false)
  const [formData, setFormData] = useState({
    email: '',
    code: '',
    password: '',
    confirmPassword: '',
  })

  const handleSendCode = async () => {
    if (!formData.email) {
      message.error(t('pleaseEnterEmailOrPhone'))
      return
    }

    try {
      await api.post('/auth/send-code', { email: formData.email })
      message.success(t('codeSent'))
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
      message.error(extractErrorMessage(error, t('sendCodeFailed')))
    }
  }

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault()

    if (!formData.email || !formData.code || !formData.password || !formData.confirmPassword) {
      message.error(t('fillAllFields'))
      return
    }

    if (formData.password !== formData.confirmPassword) {
      message.error(t('passwordMismatch'))
      return
    }

    if (formData.password.length < 8 || formData.password.length > 20) {
      message.error(t('passwordLength'))
      return
    }

    if (!agreed) {
      message.error(t('pleaseAgree'))
      return
    }

    setLoading(true)
    try {
      await api.post('/auth/register', {
        email: formData.email,
        code: formData.code,
        password: formData.password,
        ref: refCode || undefined,
      })
    } catch (error: any) {
      message.error(extractErrorMessage(error, t('registerFailed')))
      setLoading(false)
      return
    }

    try {
      const loginRes = await api.post('/auth/login', {
        email: formData.email,
        password: formData.password,
      })
      localStorage.setItem('token', loginRes.data.token)
      message.success(t('registerSuccess'))
      router.push(`/${locale}/profile/assets`)
    } catch {
      message.success(t('registerSuccess'))
      router.push(`/${locale}/login`)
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
        <img 
          src="/images/logo/logo-icon.svg" 
          alt="ABCHash" 
          className={styles.logoIcon}
        />
        <span className={styles.logoText}>ABCHash</span>
      </div>

      <div className={styles.registerCard}>
        <div className={styles.header}>
          <h1 className={styles.title}>{t('welcomeJoin')}</h1>
          <p className={styles.subtitle}>{t('platformName')}</p>
        </div>

        <form className={styles.form} onSubmit={handleRegister}>
          <div className={styles.formGroup}>
            <div className={styles.inputWrapper}>
              <input
                type="text"
                className={styles.input}
                placeholder={t('emailOrPhonePlaceholder')}
                value={formData.email}
                onChange={(e) => setFormData({ ...formData, email: e.target.value })}
              />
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
              <button
                type="button"
                className={styles.codeButton}
                onClick={handleSendCode}
                disabled={countdown > 0}
              >
                {countdown > 0 ? `${countdown}s` : t('getCode')}
              </button>
            </div>
          </div>

          <div className={styles.formGroup}>
            <div className={styles.inputWrapper}>
              <input
                type={showPassword ? 'text' : 'password'}
                className={`${styles.input} ${styles.inputWithIcon}`}
                placeholder={t('setPasswordPlaceholder')}
                value={formData.password}
                onChange={(e) => setFormData({ ...formData, password: e.target.value })}
              />
              <button
                type="button"
                className={styles.passwordToggle}
                onClick={() => setShowPassword(!showPassword)}
              >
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
              <button
                type="button"
                className={styles.passwordToggle}
                onClick={() => setShowConfirmPassword(!showConfirmPassword)}
              >
                {showConfirmPassword ? <EyeOutlined /> : <EyeInvisibleOutlined />}
              </button>
            </div>
            <p className={styles.passwordHint}>{t('passwordHint')}</p>
          </div>

          <div className={styles.agreement}>
            <input
              type="checkbox"
              className={styles.checkbox}
              checked={agreed}
              onChange={(e) => setAgreed(e.target.checked)}
            />
            <span className={styles.agreementText}>
              {t('agreementText')}
              <Link href={`/${locale}/terms`} className={styles.agreementLink} target="_blank">{t('userAgreement')}</Link>
              {t('and')}
              <Link href={`/${locale}/privacy`} className={styles.agreementLink} target="_blank">{t('privacyAgreement')}</Link>
            </span>
          </div>

          <button
            type="submit"
            className={styles.submitButton}
            disabled={loading}
          >
            {loading ? t('registering') : t('registerAndLogin')}
          </button>
        </form>

        <div className={styles.loginLink}>
          {t('hasAccount')}
          <Link href={`/${locale}/login`}>{t('goLogin')}</Link>
        </div>
      </div>
    </div>
  )
}
