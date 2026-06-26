'use client'

import { useState } from 'react'
import Image from 'next/image'
import { CaretDownFilled } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import styles from './page.module.css'

export default function SupportPage() {
  const t = useTranslations('support')
  const [expandedId, setExpandedId] = useState<number | null>(4)

  const faqData = [
    { id: 1, question: t('faq1q'), answer: t('faq1a') },
    { id: 2, question: t('faq2q'), answer: t('faq2a') },
    { id: 3, question: t('faq3q'), answer: t('faq3a') },
    { id: 4, question: t('faq4q'), answer: t('faq4a'), isExpanded: true },
    { id: 5, question: t('faq5q'), answer: t('faq5a') },
    { id: 6, question: t('faq6q'), answer: t('faq6a') },
    { id: 7, question: t('faq7q'), answer: t('faq7a') },
    { id: 8, question: t('faq8q'), answer: t('faq8a') },
    { id: 9, question: t('faq9q'), answer: t('faq9a') },
    { id: 10, question: t('faq10q'), answer: t('faq10a') },
  ]

  const toggleExpand = (id: number) => {
    setExpandedId(expandedId === id ? null : id)
  }

  return (
    <div className={styles.page}>
      <section className={styles.banner}>
        <div className={styles.bannerBg} />
        <div className={styles.bannerContent}>
          <h1 className={styles.bannerTitle}>{t('title')}</h1>
          <p className={styles.bannerSubtitle}>{t('subtitle')}</p>
        </div>
      </section>

      <section className={styles.qaSection}>
        <h2 className={styles.sectionTitle}>{t('qna')}</h2>
        <div className={styles.qaList}>
          {faqData.map((item) => (
            <div key={item.id} className={styles.qaItem}>
              <div className={styles.qaQuestion} onClick={() => toggleExpand(item.id)}>
                <p className={styles.qaQuestionText}>{item.question}</p>
                <CaretDownFilled className={`${styles.qaArrow} ${expandedId === item.id ? styles.qaArrowOpen : ''}`} />
              </div>
              <div className={`${styles.qaAnswer} ${expandedId === item.id ? styles.qaAnswerOpen : ''}`}>
                <div className={styles.qaAnswerText}>
                  {item.answer.split('\n').map((line, index) => (
                    <p key={index}>{line}</p>
                  ))}
                </div>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className={styles.contactSection}>
        <h2 className={styles.sectionTitle}>{t('contactUs')}</h2>
        <div className={styles.contactGrid}>
          <div className={styles.contactCard}>
            <div className={styles.contactIcon}>
              <Image src="/images/help/online.png" alt="Chat" width={140} height={140} />
            </div>
            <div className={styles.contactInfo}>
              <h3 className={styles.contactTitle}>{t('onlineSupport')}</h3>
              <p className={styles.contactDesc}>{t('onlineSupportDesc')}</p>
              <div className={styles.qrContainer}>
                <Image src="/images/help/online-QR.png" alt="QR Code" width={67} height={77} className={styles.qrImage} />
              </div>
            </div>
          </div>

          <div className={styles.contactCard}>
            <div className={styles.contactIcon}>
              <Image src="/images/help/email.png" alt="Email" width={140} height={140} />
            </div>
            <div className={styles.contactInfo}>
              <h3 className={styles.contactTitle}>{t('emailTitle')}</h3>
              <p className={styles.contactDesc}>{t('emailDesc')}</p>
              <p className={styles.emailAddress}>support@ABCHash.net</p>
            </div>
          </div>

          <div className={styles.contactCard}>
            <div className={styles.contactIcon}>
              <Image src="/images/help/media.png" alt="Media" width={140} height={140} />
            </div>
            <div className={styles.contactInfo}>
              <h3 className={styles.contactTitle}>{t('socialMedia')}</h3>
              <p className={styles.contactDesc}>{t('socialMediaDesc')}</p>
              <div className={styles.qrGroup}>
                <Image src="/images/help/media-QR.png" alt="QR Code 1" width={67} height={77} className={styles.qrImage} />
                <Image src="/images/help/media-QR2.png" alt="QR Code 2" width={67} height={77} className={styles.qrImage} />
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>
  )
}
