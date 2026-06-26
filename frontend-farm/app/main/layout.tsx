'use client'

import { useState, useEffect } from 'react'
import { useRouter, usePathname } from '@/i18n/navigation'
import { useTranslations, useLocale } from 'next-intl'
import { Layout, Menu, Avatar, Dropdown, Typography, Space, Spin, Button } from 'antd'
import type { MenuProps } from 'antd'
import {
  DashboardOutlined,
  UserOutlined,
  LogoutOutlined,
  GlobalOutlined,
  CloudServerOutlined,
  HddOutlined,
  ToolOutlined,
  ScanOutlined,
  ClusterOutlined,
} from '@ant-design/icons'
import { authApi } from '@/lib/api'

const { Header, Sider, Content } = Layout
const { Text } = Typography

type MenuItem = Required<MenuProps>['items'][number]

export default function MainLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter()
  const pathname = usePathname()
  const t = useTranslations('sidebar')
  const tc = useTranslations('common')
  const locale = useLocale()
  const [collapsed, setCollapsed] = useState(false)
  const [loading, setLoading] = useState(true)

  const switchLocale = (newLocale: string) => {
    document.cookie = `NEXT_LOCALE=${newLocale};path=/;max-age=${365 * 24 * 60 * 60}`
    window.location.reload()
  }

  const languageMenuItems = [
    { key: 'zh', label: t('chinese'), onClick: () => switchLocale('zh') },
    { key: 'en', label: t('english'), onClick: () => switchLocale('en') },
  ]

  useEffect(() => {
    const token = localStorage.getItem('farm_token')
    if (!token) {
      router.push('/login')
    } else {
      setLoading(false)
    }
  }, [router])

  const handleLogout = async () => {
    try {
      await authApi.logout()
    } catch (_) {
      // ignore
    }
    localStorage.removeItem('farm_token')
    router.push('/login')
  }

  const menuItems: MenuItem[] = [
    {
      key: '/main/dashboard',
      icon: <DashboardOutlined />,
      label: t('dashboard'),
    },
    {
      key: '/main/farms',
      icon: <ClusterOutlined />,
      label: t('farmManagement'),
    },
    {
      key: '/main/miners',
      icon: <HddOutlined />,
      label: t('minerResources'),
    },
    {
      key: '/main/firmware',
      icon: <ToolOutlined />,
      label: t('firmwareManagement'),
    },
    {
      key: '/main/scans',
      icon: <ScanOutlined />,
      label: t('scanTasks'),
    },
  ]

  const userMenuItems = [
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: tc('logout'),
      onClick: handleLogout,
    },
  ]

  const getSelectedKey = () => {
    if (pathname.startsWith('/main/farms')) return '/main/farms'
    if (pathname.startsWith('/main/miners')) return '/main/miners'
    if (pathname.startsWith('/main/firmware')) return '/main/firmware'
    if (pathname.startsWith('/main/scans')) return '/main/scans'
    return pathname
  }

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '100vh' }}>
        <Spin size="large" />
      </div>
    )
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed} theme="dark" width={220}>
        <div style={{
          height: 64, display: 'flex', alignItems: 'center', justifyContent: 'center',
          borderBottom: '1px solid rgba(255,255,255,0.1)',
        }}>
          <Text strong style={{ fontSize: collapsed ? 14 : 16, color: '#fff' }}>
            {collapsed ? t('farm') : t('farmDashboard')}
          </Text>
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[getSelectedKey()]}
          items={menuItems}
          onClick={({ key }) => router.push(key)}
        />
      </Sider>
      <Layout>
        <Header style={{
          background: '#fff', padding: '0 24px',
          display: 'flex', justifyContent: 'flex-end', alignItems: 'center',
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
                <Avatar icon={<UserOutlined />} style={{ backgroundColor: '#52c41a' }} />
                <Text>{t('administrator')}</Text>
              </Space>
            </Dropdown>
          </Space>
        </Header>
        <Content style={{ margin: 24, padding: 24, background: '#fff', borderRadius: 8, minHeight: 280 }}>
          {children}
        </Content>
      </Layout>
    </Layout>
  )
}
