'use client'

import Image from 'next/image'
import { useRouter, Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { useSearchParams } from 'next/navigation'
import styles from './page.module.css'

export default function OrderSuccessPage() {
  const router = useRouter()
  const t = useTranslations('orderSuccess')
  const locale = useLocale()
  const searchParams = useSearchParams()
  const orderId = searchParams.get('orderId')

  const orderDetailHref = orderId
    ? `/${locale}/profile/orders/id?id=${orderId}`
    : `/${locale}/profile/orders`

  return (
    <div className={styles.page}>
      <div className={styles.confettiBg}>
        <Image src="/images/order/confetti-bg.png" alt="" width={1364} height={931} className={styles.confettiLeft} priority />
        <Image src="/images/order/confetti-bg.png" alt="" width={1407} height={960} className={styles.confettiRight} priority />
      </div>

      <div className={styles.modalOverlay}>
        <div className={styles.modal}>
          <div className={styles.successIcon}>
            <Image src="/images/order/payment-success.png" alt={t('paymentSuccess')} width={147} height={121} className={styles.successImg} priority />
          </div>

          <button className={styles.closeBtn} onClick={() => router.push(`/${locale}`)} aria-label={t('backToHome')}>
            ✕
          </button>

          <h1 className={styles.title}>{t('paymentSuccess')}</h1>

          <p className={styles.message}>{t('message')}</p>
          <p className={styles.messageRow}>
            <span className={styles.linkBlue}>{t('orderDetailsLink')} </span>
            {t('goToOrderDetails')}
          </p>
          <p className={styles.messageRow}>
            <span className={styles.linkOrange}>{t('onlineMinersLink')} </span>
            {t('goToMinerOrders')}
          </p>

          <div className={styles.buttonGroup}>
            <Link href={orderDetailHref}>
              <button className={styles.btnPrimary}>{t('viewOrderDetails')}</button>
            </Link>
            <Link href={`/${locale}`}>
              <button className={styles.btnSecondary}>{t('backToHome')}</button>
            </Link>
          </div>
        </div>

        <div className={styles.glowEffect} />
      </div>
    </div>
  )
}
