'use client'

import { useState, useEffect, useRef } from 'react'
import { useRouter, usePathname, Link } from '@/i18n/navigation'
import { Dropdown } from 'antd'
import {
  GlobalOutlined,
  CaretDownFilled,
  UserOutlined,
  ShoppingCartOutlined,
  WalletOutlined,
  FileTextOutlined,
  ThunderboltOutlined,
  SettingOutlined,
  LogoutOutlined,
  ToolOutlined,
} from '@ant-design/icons'
import { useTranslations, useLocale } from 'next-intl'
import { api, authApi, cartApi } from '@/lib/api'
import styles from './layout.module.css'

const languageItems = [
  { key: 'en', label: 'English' },
  { key: 'zh', label: '中文' },
]

interface UserInfo {
  id: number
  username: string
  email: string
  avatar?: string
  role: string
}

export default function HomeLayout({
  children,
}: {
  children: React.ReactNode
}) {
  // 捕获推广链接 ref 参数，写入 localStorage
  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const ref = params.get('ref')
    if (ref) localStorage.setItem('channel_ref', ref)
  }, [])

  const router = useRouter()
  const pathname = usePathname()
  const locale = useLocale()
  const t = useTranslations('nav')
  const tf = useTranslations('footer')
  const tc = useTranslations('common')
  const tp = useTranslations('profile')
  const [scrolled, setScrolled] = useState(false)
  const [user, setUser] = useState<UserInfo | null>(null)
  const [cartCount, setCartCount] = useState(0)
  const [dropdownOpen, setDropdownOpen] = useState(false)
  const dropdownRef = useRef<HTMLDivElement>(null)

  const navItems = [
    { key: 'miners', label: t('onlineMiners'), href: `/${locale}/miners` },
    // { key: 'market', label: t('tradingMarket'), href: `/${locale}/market`, hasDropdown: true },
    // { key: 'profile', label: t('personalCenter'), href: `/${locale}/profile/assets`, hasDropdown: true },
    { key: 'calculator', label: t('calculator'), href: `/${locale}/calculator` },
    { key: 'help', label: t('helpCenter'), href: `/${locale}/support` },
  ]

  useEffect(() => {
    const handleScroll = () => {
      setScrolled(window.scrollY > 50)
    }
    window.addEventListener('scroll', handleScroll)
    return () => window.removeEventListener('scroll', handleScroll)
  }, [])

  useEffect(() => {
    const token = localStorage.getItem('token')
    if (token) {
      api.get('/users/me')
        .then((res) => {
          setUser(res.data.user)
          return cartApi.get()
        })
        .then((res) => {
          const items = res?.data?.cart_items || res?.data?.items || []
          setCartCount(Array.isArray(items) ? items.length : 0)
        })
        .catch(() => {
          localStorage.removeItem('token')
          setUser(null)
          setCartCount(0)
        })
    } else {
      setUser(null)
      setCartCount(0)
    }
  }, [pathname])

  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (dropdownRef.current && !dropdownRef.current.contains(e.target as Node)) {
        setDropdownOpen(false)
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [])

  const handleLogout = async () => {
    setDropdownOpen(false)
    try {
      await authApi.logout()
    } catch (_) {
      // ignore — token may already be expired
    }
    localStorage.removeItem('token')
    setUser(null)
    router.push(`/${locale}/login`)
  }

  const userMenuItems = [
    {
      key: 'orders',
      icon: <ShoppingCartOutlined />,
      label: tp('orderManagement'),
      onClick: () => router.push(`/${locale}/profile/orders`),
    },
    {
      key: 'wallet',
      icon: <WalletOutlined />,
      label: tp('myAssets'),
      onClick: () => router.push(`/${locale}/profile/assets`),
    },
    {
      key: 'contracts',
      icon: <FileTextOutlined />,
      label: tp('myContracts'),
      onClick: () => router.push(`/${locale}/profile/contracts`),
    },
    {
      key: 'electricity',
      icon: <ThunderboltOutlined />,
      label: tp('electricityBill'),
      onClick: () => router.push(`/${locale}/profile/electricity`),
    },
    {
      key: 'settings',
      icon: <SettingOutlined />,
      label: tp('accountSettings'),
      onClick: () => router.push(`/${locale}/profile/account`),
    },
    { type: 'divider' as const },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: tc('logout'),
      onClick: handleLogout,
    },
  ]

  const switchLocale = (newLocale: string) => {
    document.cookie = `NEXT_LOCALE=${newLocale};path=/;max-age=${365 * 24 * 60 * 60}`
    window.location.href = pathname.replace(/^\/(zh|en)/, '/' + newLocale)
  }

  const isNavActive = (href: string) => {
    if (href === `/${locale}`) {
      return pathname === `/${locale}` || pathname === `/${locale}/`
    }
    if (href === `/${locale}/profile/assets`) {
      return pathname.startsWith(`/${locale}/profile`)
    }
    return pathname.startsWith(href)
  }

  return (
    <div className={styles.container}>
      {/* Header */}
      <header className={`${styles.header} ${scrolled ? styles.headerScrolled : ''}`}>
        <div className={styles.headerContent}>
          {/* Logo */}
          <Link href="/" className={styles.logo}>
            <img 
              src="/images/logo/logo-icon.svg" 
              alt="ABCHash Logo" 
              width={36} 
              height={24}
              className={styles.logoIcon}
            />
            <img 
              src="/images/logo/logo-text.svg" 
              alt="ABCHash" 
              width={131} 
              height={23}
              className={styles.logoTextImage}
            />
          </Link>

          {/* Navigation */}
          <nav className={styles.nav}>
            {navItems.map((item) => {
              const content = (
                <Link
                  href={item.href}
                  className={`${styles.navItem} ${isNavActive(item.href) ? styles.navItemActive : ''}`}
                >
                  {item.label}
                  {item.hasDropdown && <CaretDownFilled className={styles.dropdownIcon} />}
                </Link>
              );
              if (item.hasDropdown) {
                return (
                  <Dropdown 
                    key={item.key} 
                    menu={{ items: [] }}
                    placement="bottom"
                  >
                    {/* 这里必须包裹一层 span 或 div，否则 Dropdown 可能无法正确识别 Link */}
                    <span style={{ cursor: 'pointer' }}>{content}</span>
                  </Dropdown>
                );
              }
              return <div key={item.key}>{content}</div>;
            })}
          </nav>

          {/* Right Actions */}
          <div className={styles.actions}>
            {user ? (
              <>
                {/* 已登录状态 */}
                <Dropdown
                  menu={{ items: userMenuItems }}
                  placement="bottomRight"
                  trigger={['click']}
                >
                  <div className={styles.userInfo}>
                    <div className={styles.avatar}>
                      {user.avatar ? (
                        <img src={user.avatar} alt={user.username} />
                      ) : (
                        <UserOutlined />
                      )}
                    </div>
                    <span className={styles.userName}>{user.username}</span>
                  </div>
                </Dropdown>
              </>
            ) : (
              <>
                {/* 未登录状态 */}
                <button 
                  className={styles.loginButton}
                  onClick={() => router.push(`/${locale}/login`)}
                >
                  {tc('login')}
                </button>
              </>
            )}

            {/* 购物车 - 始终显示 */}
            <Link
              href={user ? `/${locale}/cart` : `/${locale}/login`}
              className={styles.cartButton}
            >
              <ShoppingCartOutlined />
              {cartCount > 0 && (
                <span className={styles.cartBadge}>{cartCount}</span>
              )}
            </Link>

            {/* 语言切换 - 始终显示最右侧 */}
            <button 
              className={styles.iconButton}
              onClick={() => switchLocale(locale === 'zh' ? 'en' : 'zh')}
              title={locale === 'zh' ? 'Switch to English' : '切换为中文'}
            >
              <img 
                src="/images/icons/languages.png" 
                alt="Language" 
                width={20} 
                height={20}
                className={styles.langIcon}
              />
            </button>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main>{children}</main>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerContent}>
          {/* Logo */}
          <div className={styles.footerSection}>
            <div className={styles.footerLogo}>
              <img
                src="/images/logo/logo-icon.svg"
                alt="ABCHash Logo"
                width={36}
                height={24}
              />
              <img
                src="/images/logo/logo-text.svg"
                alt="ABCHash"
                width={131}
                height={23}
              />
            </div>
            <div className={styles.socialLinks}>
              <a href="https://discord.gg/mhF44T8fzf" target="_blank" className={styles.socialLink}>
                <img src="/images/icons/discord.svg" alt="Discord" width={28} height={28} />
                <span>Discord</span>
              </a>
              <a href="https://t.me/Easterxixi" target="_blank" className={styles.socialLink}>
                <img src="/images/icons/telegram.svg" alt="Telegram" width={28} height={28} />
                <span>Telegram</span>
              </a>
              <a href="https://www.youtube.com/@yuabchash" target="_blank" className={styles.socialLink}>
                <img src="/images/icons/youtube.svg" alt="Youtube" width={28} height={28} />
                <span>Youtube</span>
              </a>
              <a href="https://x.com/teckvia28779" target="_blank" className={styles.socialLink}>
                <img src="/images/icons/twitter.svg" alt="Twitter" width={28} height={28} />
                <span>Twitter</span>
              </a>
            </div>
          </div>

          {/* Partners */}
          <div className={styles.footerSection}>
            <h4>{tf('partner')}</h4>
            <ul>
              <li><a href="https://www.punkhash.com" target="_blank">PunkHash</a></li>
              <li><a href="https://cn.onestopmining.com" target="_blank">One-Stop Mining</a></li>
              <li><a href="https://www.teckvia.com" target="_blank">Teckvia</a></li>
            </ul>
          </div>

          {/* Product Links */}
          <div className={styles.footerSection}>
            <h4>{tf('product')}</h4>
            <ul>
              {/*<li><a href="#">{tf('cloudMining')}</a></li>*/}
              <li><a href={`/${locale}/miners`}>{tf('miner')}</a></li>
              {/*<li><a href="#">{tf('tradingMarket')}</a></li>*/}
              <li><a href={`/${locale}/calculator`}>{tf('profitabilityCalculator')}</a></li>
            </ul>
          </div>

          {/* Contact */}
          <div className={styles.footerSection}>
            <h4>{tf('contactUs')}</h4>
            <ul>
              {/*<li><a href="mailto:support@abchash.net">{tf('afterSaleEmail')}</a></li>*/}
              <li><a href="https://t.me/Easterxixi" target="_blank">{tf('telegram')}</a></li>
              <li><a href="/">{tf('website')}</a></li>
            </ul> 
          </div>
        </div>

        <div className={styles.footerBottom}>
          <p>{tf('copyright')}</p>
          <div className={styles.footerLinks}>
            <Link href={`/${locale}/privacy`}>{tf('privacyPolicy')}</Link>
            <Link href={`/${locale}/terms`}>{tf('termsOfService')}</Link>
          </div>
        </div>
      </footer>
    </div>
  )
}
