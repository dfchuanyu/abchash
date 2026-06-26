'use client'

import { useState } from 'react'
import { useRouter, Link } from '@/i18n/navigation'
import { App } from 'antd'
import { EyeOutlined, EyeInvisibleOutlined, UserOutlined, LockOutlined, ArrowRightOutlined } from '@ant-design/icons'
import { useTranslations, useLocale } from 'next-intl'
import { api } from '@/lib/api'
import styles from './page.module.css'

function extractErrorMessage(error: any, fallback: string): string {
  const data = error?.response?.data
  if (typeof data?.error === 'string') return data.error
  if (typeof data?.message === 'string') return data.message
  if (typeof error?.message === 'string' && !error.message.startsWith('Request failed')) return error.message
  return fallback
}

export default function LoginPage() {
  const router = useRouter()
  const t = useTranslations('login')
  const locale = useLocale()
  const { message } = App.useApp()
  const [loading, setLoading] = useState(false)
  const [showPassword, setShowPassword] = useState(false)
  const [formData, setFormData] = useState({
    email: '',
    password: '',
  })

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault()
    
    if (!formData.email || !formData.password) {
      message.error(t('pleaseEnterEmailAndPassword'))
      return
    }

    setLoading(true)
    try {
      const res = await api.post('/auth/login', {
        email: formData.email,
        password: formData.password,
      })
      localStorage.setItem('token', res.data.token)
      message.success(t('loginSuccess'))
      router.push(`/${locale}/profile/assets`)
    } catch (error: any) {
      message.error(extractErrorMessage(error, t('loginFailed')))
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

      <div className={styles.header}>
        <h1 className={styles.pageTitle}>{t('personalCenter')}</h1>
        <p className={styles.pageDesc}>{t('personalCenterDesc')}</p>
      </div>
      
      <div className={styles.loginCard}>
        <div className={styles.logo}>
          <img 
            src="/images/logo/logo-icon.svg" 
            alt="ABCHash" 
            className={styles.logoIcon}
          />
          <span className={styles.logoText}>ABCHash</span>
        </div>

        <form className={styles.form} onSubmit={handleLogin}>
          <div className={styles.formGroup}>
            <label className={styles.label}>{t('account')}</label>
            <div className={styles.inputWrapper}>
              <UserOutlined className={styles.inputIcon} />
              <input
                type="email"
                className={`${styles.input} ${styles.inputWithIconLeft}`}
                placeholder={t('emailPlaceholder')}
                value={formData.email}
                onChange={(e) => setFormData({ ...formData, email: e.target.value })}
              />
            </div>
          </div>

          <div className={styles.formGroup}>
            <label className={styles.label}>{t('password')}</label>
            <div className={styles.inputWrapper}>
              <LockOutlined className={styles.inputIcon} />
              <input
                type={showPassword ? 'text' : 'password'}
                className={`${styles.input} ${styles.inputWithIconLeft} ${styles.inputWithIconRight}`}
                placeholder={t('passwordPlaceholder')}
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

          <div className={styles.buttonGroup}>
            <button 
              type="submit" 
              className={styles.submitButton}
              disabled={loading}
            >
              {loading ? t('loggingIn') : (
                <>
                  {t('login')}
                  <svg 
                    width="18" 
                    height="18" 
                    viewBox="0 0 24 24" 
                    fill="none" 
                    stroke="currentColor" 
                    strokeWidth="2.5" 
                    strokeLinecap="round" 
                    strokeLinejoin="round" 
                    className={styles.btnIcon}
                  >
                    <line x1="7" y1="17" x2="17" y2="7"></line>
                    <polyline points="7 7 17 7 17 17"></polyline>
                  </svg>
                </>
              )}
            </button>
            <Link href={`/${locale}/register`} className={styles.registerButton}>
              {t('goRegister')}
            </Link>
          </div>
        </form>

        <div className={styles.forgotPassword}>
          <Link href={`/${locale}/forgot-password`}>{t('forgotPassword')}</Link>
        </div>

        {/* Third-party login temporarily hidden */}
        {false && (<div className={styles.divider}>
          <div className={styles.dividerLine} />
          <span className={styles.dividerText}>{t('or')}</span>
          <div className={styles.dividerLine} />
        </div>)}

        {false && (<div className={styles.socialLogin}>
          <button className={`${styles.socialButton} ${styles.google}`}>
            <svg className={styles.socialIcon} viewBox="0 0 24 24">
              <path fill="#6E9FEE" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
              <path fill="#6E9FEE" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
              <path fill="#6E9FEE" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
              <path fill="#6E9FEE" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
            </svg>
          </button>
          <button className={`${styles.socialButton} ${styles.twitter}`}>
            <svg className={styles.socialIcon} viewBox="0 0 24 24" fill="#6E9FEE">
              <path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"/>
            </svg>
          </button>
          <button className={`${styles.socialButton} ${styles.facebook}`}>
            <svg className={styles.socialIcon} viewBox="0 0 24 24" fill="#6E9FEE">
              <path d="M24 12.073c0-6.627-5.373-12-12-12s-12 5.373-12 12c0 5.99 4.388 10.954 10.125 11.854v-8.385H7.078v-3.47h3.047V9.43c0-3.007 1.792-4.669 4.533-4.669 1.312 0 2.686.235 2.686.235v2.953H15.83c-1.491 0-1.956.925-1.956 1.874v2.25h3.328l-.532 3.47h-2.796v8.385C19.612 23.027 24 18.062 24 12.073z"/>
            </svg>
          </button>
        </div>)}
        
        {/* hidden
        <div className={styles.registerLink}>
          {t('noAccount')}
          <Link href={`/${locale}/register`}>{t('goRegister')}</Link>
        </div>
        */}
      </div>
    </div>
  )
}
