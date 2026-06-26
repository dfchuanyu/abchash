'use client'

import { useTranslations } from 'next-intl'
import styles from '../page.module.css'

export default function PrivacyPage() {
  const t = useTranslations('privacy')

  return (
    <div className={styles.page} style={{ paddingTop: 120, minHeight: '100vh', maxWidth: 800, margin: '0 auto', padding: '120px 24px 60px' }}>
      <h1 style={{ fontSize: 32, fontWeight: 700, marginBottom: 32 }}>{t('title')}</h1>
      <div style={{ color: 'rgba(255,255,255,0.75)', lineHeight: 1.8, fontSize: 14 }}>
        <p style={{ marginBottom: 16 }}>{t('lastUpdated')}</p>

        <h2 style={{ fontSize: 18, fontWeight: 600, margin: '24px 0 12px' }}>{t('section1Title')}</h2>
        <p style={{ marginBottom: 16 }}>{t('section1Content')}</p>

        <h2 style={{ fontSize: 18, fontWeight: 600, margin: '24px 0 12px' }}>{t('section2Title')}</h2>
        <p style={{ marginBottom: 16 }}>{t('section2Content')}</p>

        <h2 style={{ fontSize: 18, fontWeight: 600, margin: '24px 0 12px' }}>{t('section3Title')}</h2>
        <p style={{ marginBottom: 16 }}>{t('section3Content')}</p>

        <h2 style={{ fontSize: 18, fontWeight: 600, margin: '24px 0 12px' }}>{t('section4Title')}</h2>
        <p style={{ marginBottom: 16 }}>{t('section4Content')}</p>

        <h2 style={{ fontSize: 18, fontWeight: 600, margin: '24px 0 12px' }}>{t('section5Title')}</h2>
        <p style={{ marginBottom: 16 }}>{t('section5Content')}</p>
      </div>
    </div>
  )
}
