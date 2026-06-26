'use client'

import { useState, useEffect } from 'react'
import { useRouter, usePathname } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { Layout, Menu, Avatar, Dropdown, Typography, Space, Spin, Button } from 'antd'
import type { MenuProps } from 'antd'
import {
  DashboardOutlined,
  UserOutlined,
  TeamOutlined,
  CloudServerOutlined,
  LogoutOutlined,
  SettingOutlined,
  GlobalOutlined,
  ShoppingOutlined,
  ShoppingCartOutlined,
  GiftOutlined,
  ShareAltOutlined,
  DollarOutlined,
  HddOutlined,
  RocketOutlined,
  WalletOutlined,
  CreditCardOutlined,
  BankOutlined,
  MoneyCollectOutlined,
  ThunderboltOutlined,
  GoldOutlined,
  ApiOutlined,
  ClusterOutlined,
  RobotOutlined,
  DesktopOutlined,
  ToolOutlined,
  ControlOutlined,
  ScanOutlined,
  AlertOutlined,
  HistoryOutlined,
  DashboardFilled,
  AppstoreOutlined,
  SafetyOutlined,
  TagsOutlined,
  BugOutlined,
  CloudUploadOutlined,
} from '@ant-design/icons'
import { authApi } from '@/lib/api'

const { Header, Sider, Content } = Layout
const { Text } = Typography

type MenuItem = Required<MenuProps>['items'][number]

export default function MainLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const router = useRouter()
  const pathname = usePathname()
  const t = useTranslations('sidebar')
  const tc = useTranslations('common')
  const locale = useLocale()
  const [collapsed, setCollapsed] = useState(false)
  const [loading, setLoading] = useState(true)
  const [openKeys, setOpenKeys] = useState<string[]>([])

  const switchLocale = (newLocale: string) => {
    document.cookie = `NEXT_LOCALE=${newLocale};path=/;max-age=${365 * 24 * 60 * 60}`
    window.location.reload()
  }

  const languageMenuItems = [
    {
      key: 'zh',
      label: t('chinese'),
      onClick: () => switchLocale('zh'),
    },
    {
      key: 'en',
      label: t('english'),
      onClick: () => switchLocale('en'),
    },
  ]

  useEffect(() => {
    const token = localStorage.getItem('admin_token')
    if (!token) {
      router.push('/login')
    } else {
      setLoading(false)
    }
  }, [router])

  // Auto-open the submenu that contains the current path
  useEffect(() => {
    if (pathname.startsWith('/main/users') || pathname.startsWith('/main/admins')) {
      setOpenKeys((prev) => Array.from(new Set([...prev, 'user-center'])))
    }
    if (pathname.startsWith('/main/kyc')) {
      setOpenKeys((prev) => Array.from(new Set([...prev, 'user-center'])))
    }
    if (pathname.startsWith('/main/miners') || pathname.startsWith('/main/rentals')) {
      setOpenKeys((prev) => Array.from(new Set([...prev, 'product-center'])))
    }
    if (pathname.startsWith('/main/payment')) {
      setOpenKeys((prev) => Array.from(new Set([...prev, 'payment-center'])))
    }
    if (pathname.startsWith('/main/billing') || pathname.startsWith('/main/wallet')) {
      setOpenKeys((prev) => Array.from(new Set([...prev, 'billing-center'])))
    }
    if (pathname.startsWith('/main/coins') || pathname.startsWith('/main/pools')) {
      setOpenKeys((prev) => Array.from(new Set([...prev, 'mining-config'])))
    }
    if (pathname.startsWith('/main/farm')) {
      setOpenKeys((prev) => Array.from(new Set([...prev, 'farm-center'])))
    }
  }, [pathname])

  const handleLogout = async () => {
    try {
      await authApi.logout()
    } catch (_) {
      // ignore
    }
    localStorage.removeItem('admin_token')
    router.push('/login')
  }

  const menuItems: MenuItem[] = [
    {
      key: '/main/dashboard',
      icon: <DashboardOutlined />,
      label: t('dashboard'),
    },
    {
      key: 'user-center',
      icon: <UserOutlined />,
      label: t('userCenter'),
      children: [
        {
          key: '/main/users',
          icon: <UserOutlined />,
          label: t('userManagement'),
        },
        {
          key: '/main/kyc',
          icon: <SafetyOutlined />,
          label: t('kycManagement'),
        },
        {
          key: '/main/admins',
          icon: <TeamOutlined />,
          label: t('adminManagement'),
        },
      ],
    },
    {
      key: 'product-center',
      icon: <ShoppingOutlined />,
      label: t('productCenter'),
      children: [
        {
          key: '/main/miners',
          icon: <HddOutlined />,
          label: t('minerProducts'),
        },
        {
          key: '/main/miners/hosted',
          icon: <CloudServerOutlined />,
          label: t('hostedMiners'),
        },
        {
          key: '/main/miners/direct',
          icon: <RocketOutlined />,
          label: t('directMiners'),
        },
        {
          key: '/main/rentals',
          icon: <ShoppingOutlined />,
          label: t('rentals'),
        },
      ],
    },
    {
      key: '/main/orders',
      icon: <ShoppingCartOutlined />,
      label: t('orderManagement'),
    },
    {
      key: '/main/contracts',
      icon: <HddOutlined />,
      label: t('contractManagement'),
    },
    {
      key: 'mining-config',
      icon: <GoldOutlined />,
      label: t('miningConfig'),
      children: [
        {
          key: '/main/coins',
          icon: <DollarOutlined />,
          label: t('coinManagement'),
        },
        {
          key: '/main/pools',
          icon: <ApiOutlined />,
          label: t('poolManagement'),
        },
      ],
    },
    {
      key: '/main/coupons',
      icon: <GiftOutlined />,
      label: t('couponManagement'),
    },
    {
      key: '/main/channels',
      icon: <ShareAltOutlined />,
      label: '分销渠道',
    },
    {
      key: '/main/deposits',
      icon: <MoneyCollectOutlined />,
      label: t('depositManagement'),
    },
    {
      key: 'payment-center',
      icon: <WalletOutlined />,
      label: t('paymentCenter'),
      children: [
        {
          key: '/main/payment/methods',
          icon: <CreditCardOutlined />,
          label: t('paymentMethods'),
        },
        {
          key: '/main/wallet/hd',
          icon: <SafetyOutlined />,
          label: 'HD 钱包',
        },
      ],
    },
    {
      key: 'billing-center',
      icon: <DollarOutlined />,
      label: t('billingManagement'),
      children: [
        {
          key: '/main/wallet/recharges',
          icon: <WalletOutlined />,
          label: t('walletRecharges'),
        },
        {
          key: '/main/wallet/transactions',
          icon: <DollarOutlined />,
          label: t('walletTransactions'),
        },
        {
          key: '/main/billing/electricity',
          icon: <ThunderboltOutlined />,
          label: t('electricityRecharge'),
        },
      ],
    },
    {
      key: 'farm-center',
      icon: <ClusterOutlined />,
      label: t('farmCenter'),
      children: [
        {
          key: '/main/farm/dashboard',
          icon: <DashboardOutlined />,
          label: t('farmDashboard'),
        },
        {
          key: '/main/farm/workers',
          icon: <TeamOutlined />,
          label: '矿工分布',
        },
        {
          key: '/main/farm/agents',
          icon: <RobotOutlined />,
          label: t('farmAgents'),
        },
        {
          key: '/main/farm/agent-versions',
          icon: <CloudUploadOutlined />,
          label: 'Agent 版本',
        },
        {
          key: '/main/farm/farms',
          icon: <BankOutlined />,
          label: t('farmFarms'),
        },
        {
          key: '/main/farm/brands',
          icon: <TagsOutlined />,
          label: t('farmBrands'),
        },
        {
          key: '/main/farm/miners',
          icon: <DesktopOutlined />,
          label: t('farmMiners'),
        },
        {
          key: '/main/farm/scans',
          icon: <ScanOutlined />,
          label: t('farmScans'),
        },
        {
          key: '/main/farm/firmware',
          icon: <ToolOutlined />,
          label: t('farmFirmware'),
        },
        {
          key: '/main/farm/temperature',
          icon: <DashboardFilled />,
          label: t('farmTemperature'),
        },
        {
          key: '/main/farm/groups',
          icon: <AppstoreOutlined />,
          label: t('farmGroups'),
        },
        {
          key: '/main/farm/alerts',
          icon: <AlertOutlined />,
          label: t('farmAlerts'),
        },
        {
          key: '/main/farm/alerts/history',
          icon: <HistoryOutlined />,
          label: t('farmAlertHistory'),
        },
        {
          key: '/main/farm/advanced',
          icon: <ControlOutlined />,
          label: t('farmAdvanced'),
        },
        {
          key: '/main/farm/debug',
          icon: <BugOutlined />,
          label: t('farmDebug'),
        },
      ],
    },
  ]

  const bottomMenuItems: MenuItem[] = [
    {
      key: '/main/banners',
      icon: <RocketOutlined />,
      label: t('bannerManagement') || 'Banner 管理',
      onClick: () => router.push('/main/banners'),
    },
  ]

  const userMenuItems = [
    {
      key: 'settings',
      icon: <SettingOutlined />,
      label: t('systemSettings'),
      onClick: () => router.push('/main/settings'),
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: tc('logout'),
      onClick: handleLogout,
    },
  ]

  // Determine which menu key is selected
  const getSelectedKey = () => {
    if (pathname.startsWith('/main/farm/dashboard')) return '/main/farm/dashboard'
    if (pathname.startsWith('/main/farm/workers')) return '/main/farm/workers'
    if (pathname.startsWith('/main/farm/agent-versions')) return '/main/farm/agent-versions'
    if (pathname.startsWith('/main/farm/agents')) return '/main/farm/agents'
    if (pathname.startsWith('/main/farm/farms')) return '/main/farm/farms'
    if (pathname.startsWith('/main/farm/brands')) return '/main/farm/brands'
    if (pathname.startsWith('/main/farm/miners')) return '/main/farm/miners'
    if (pathname.startsWith('/main/farm/groups')) return '/main/farm/groups'
    if (pathname.startsWith('/main/farm/temperature')) return '/main/farm/temperature'
    if (pathname.startsWith('/main/channels')) return '/main/channels'
    if (pathname.startsWith('/main/farm/alerts/history')) return '/main/farm/alerts/history'
    if (pathname.startsWith('/main/farm/alerts')) return '/main/farm/alerts'
    if (pathname.startsWith('/main/farm/scans')) return '/main/farm/scans'
    if (pathname.startsWith('/main/farm/firmware')) return '/main/farm/firmware'
    if (pathname.startsWith('/main/farm/advanced')) return '/main/farm/advanced'
    if (pathname.startsWith('/main/farm/debug')) return '/main/farm/debug'
    if (pathname.startsWith('/main/miners/hosted')) return '/main/miners/hosted'
    if (pathname.startsWith('/main/miners/direct')) return '/main/miners/direct'
    if (pathname.startsWith('/main/rentals')) return '/main/rentals'
    if (pathname.startsWith('/main/kyc')) return '/main/kyc'
    if (pathname.startsWith('/main/miners')) return '/main/miners'
    if (pathname.startsWith('/main/payment/methods')) return '/main/payment/methods'
    if (pathname.startsWith('/main/wallet/hd')) return '/main/wallet/hd'
    if (pathname.startsWith('/main/wallet/transactions')) return '/main/wallet/transactions'
    if (pathname.startsWith('/main/wallet/recharges')) return '/main/wallet/recharges'
    if (pathname.startsWith('/main/billing/electricity')) return '/main/billing/electricity'
    if (pathname.startsWith('/main/contracts')) return '/main/contracts'
    return pathname
  }

  if (loading) {
    return (
      <div style={{ 
        display: 'flex', 
        justifyContent: 'center', 
        alignItems: 'center', 
        height: '100vh' 
      }}>
        <Spin size="large" />
      </div>
    )
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider
        collapsible
        collapsed={collapsed}
        onCollapse={setCollapsed}
        theme="dark"
        width={220}
      >
        <div style={{
          height: 64,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          borderBottom: '1px solid rgba(255,255,255,0.1)',
        }}>
          <Text strong style={{ fontSize: collapsed ? 14 : 16, color: '#fff' }}>
            {collapsed ? t('admin') : t('adminDashboard')}
          </Text>
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[getSelectedKey()]}
          openKeys={collapsed ? [] : openKeys}
          onOpenChange={(keys) => setOpenKeys(keys)}
          items={[...menuItems, ...bottomMenuItems]}
          onClick={({ key }) => {
            if (!key.startsWith('user-center') && !key.startsWith('product-center') && !key.startsWith('payment-center') && !key.startsWith('billing-center') && !key.startsWith('mining-config') && !key.startsWith('farm-center')) {
              router.push(key)
            }
          }}
        />
      </Sider>
      <Layout>
        <Header style={{
          background: '#fff',
          padding: '0 24px',
          display: 'flex',
          justifyContent: 'flex-end',
          alignItems: 'center',
          boxShadow: '0 2px 8px rgba(0,0,0,0.05)',
        }}>
          <Space size={16}>
            <Dropdown menu={{ items: languageMenuItems, selectedKeys: [locale] }} placement="bottomRight">
              <Button type="text" icon={<GlobalOutlined />}>
                {locale === 'zh' ? t('chinese') : t('english')}
              </Button>
            </Dropdown>
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <Space style={{ cursor: 'pointer' }}>
                <Avatar icon={<UserOutlined />} style={{ backgroundColor: '#1890ff' }} />
                <Text>{t('administrator')}</Text>
              </Space>
            </Dropdown>
          </Space>
        </Header>
        <Content style={{
          margin: 24,
          padding: 24,
          background: '#fff',
          borderRadius: 8,
          minHeight: 280,
        }}>
          {children}
        </Content>
      </Layout>
    </Layout>
  )
}
