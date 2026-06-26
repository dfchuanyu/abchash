'use client'

import { usePathname, useRouter } from 'next/navigation'
import { Tabs, Typography } from 'antd'
import { AppstoreOutlined, UserOutlined, ShoppingOutlined } from '@ant-design/icons'

const { Title } = Typography

const tabs = [
  { key: '/main/channels', label: '渠道管理', icon: <AppstoreOutlined /> },
  { key: '/main/channels/users', label: '渠道用户', icon: <UserOutlined /> },
  { key: '/main/channels/orders', label: '渠道订单', icon: <ShoppingOutlined /> },
]

export default function ChannelsLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname()
  const router = useRouter()

  // 匹配当前 tab：去掉末尾斜杠，处理 /main/channels 和 /main/channels/
  const activeKey = tabs.find(t => pathname === t.key || pathname === t.key + '/')?.key || tabs[0].key

  return (
    <>
      <Title level={4} style={{ marginBottom: 16 }}>分销渠道</Title>
      <Tabs
        activeKey={activeKey}
        onChange={(key) => router.push(key)}
        items={tabs.map(t => ({ key: t.key, label: <span>{t.icon} {t.label}</span> }))}
      />
      {children}
    </>
  )
}
