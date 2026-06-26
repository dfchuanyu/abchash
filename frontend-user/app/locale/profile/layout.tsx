'use client'

import { useState, useEffect } from 'react'
import { usePathname, useRouter, Link } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import styles from './layout.module.css'

interface MenuItem {
  key: string
  label: string
  href: string
  icon: string
}

interface MenuSection {
  key: string
  title: string
  icon: string
  items: MenuItem[]
}

export default function ProfileLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const pathname = usePathname()
  const router = useRouter()
  const locale = useLocale()
  const t = useTranslations('profile')
  const [openSections, setOpenSections] = useState<Record<string, boolean>>({
    my: true,
    settings: true,
  })

  const menuSections: MenuSection[] = [
    {
      key: 'my',
      title: t('my'),
      icon: '/images/profile/menus/my.png',
      items: [
        { key: 'assets', label: t('myAssets'), href: `/${locale}/profile/assets`, icon: '/images/profile/menus/assets.png' },
        { key: 'contracts', label: t('myContracts'), href: `/${locale}/profile/contracts`, icon: '/images/profile/menus/contracts.png' },
        { key: 'electricity', label: t('electricityBill'), href: `/${locale}/profile/electricity`, icon: '/images/profile/menus/electricity.png' },
        { key: 'coupons', label: t('coupons'), href: `/${locale}/profile/coupons`, icon: '/images/profile/menus/coupons.png' },
        { key: 'deposit', label: t('myDeposit'), href: `/${locale}/profile/deposit`, icon: '/images/profile/menus/deposit.png' },
        { key: 'orders', label: t('orderManagement'), href: `/${locale}/profile/orders`, icon: '/images/profile/menus/orders.png' },
        { key: 'transactions', label: t('transactions'), href: `/${locale}/profile/transactions`, icon: '/images/profile/menus/transactions.png' },
      ],
    },
    {
      key: 'settings',
      title: t('settings'),
      icon: '/images/profile/menus/setting.png',
      items: [
        { key: 'account', label: t('accountSettings'), href: `/${locale}/profile/account`, icon: '/images/profile/menus/account.png' },
        { key: 'kyc', label: t('kycVerification'), href: `/${locale}/profile/kyc`, icon: '/images/profile/menus/kyc.png' },
        { key: 'strategy', label: t('miningStrategy'), href: `/${locale}/profile/strategy`, icon: '/images/profile/menus/strategy.png' },
        { key: 'addresses', label: t('myAddresses'), href: `/${locale}/profile/addresses`, icon: '/images/profile/menus/addresses.png' },
      ],
    },
  ]

  useEffect(() => {
    const token = localStorage.getItem('token')
    if (!token) {
      router.push(`/${locale}/login`)
    }
  }, [router, locale])

  const toggleSection = (key: string) => {
    setOpenSections(prev => ({ ...prev, [key]: !prev[key] }))
  }

  return (
    <div className={styles.profileLayout}>
      <aside className={styles.sidebar}>
        {menuSections.map((section) => (
          <div key={section.key} className={styles.sidebarSection}>
            <div
              className={styles.sidebarSectionHeader}
              onClick={() => toggleSection(section.key)}
            >
              <span className={styles.sidebarSectionTitle}>
                <img src={section.icon} alt={section.title} className={styles.sidebarSectionIcon} />
                {section.title}
              </span>
              <span
                className={`${styles.sidebarSectionArrow} ${
                  openSections[section.key] ? styles.sidebarSectionArrowOpen : ''
                }`}
              >
                <svg width="14" height="8" viewBox="0 0 14 8" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M1 1L7 7L13 1" stroke="#64A6FC" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
                </svg>
              </span>
            </div>
            {openSections[section.key] &&
              section.items.map((item) => (
                <Link
                  key={item.key}
                  href={item.href}
                  className={`${styles.sidebarItem} ${
                    pathname === item.href ? styles.sidebarItemActive : ''
                  }`}
                >
                  <span className={styles.sidebarItemIcon}>
                    <img src={item.icon} alt={item.label} className={styles.sidebarItemIconImg} />
                  </span>
                  {item.label}
                </Link>
              ))}
          </div>
        ))}
      </aside>

      <div className={styles.mainContent}>{children}</div>
    </div>
  )
}
