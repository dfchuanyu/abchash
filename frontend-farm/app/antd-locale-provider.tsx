'use client'

import { ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import enUS from 'antd/locale/en_US'
import { useLocale } from 'next-intl'

export function AntdLocaleProvider({ children }: { children: React.ReactNode }) {
  const locale = useLocale()
  const antdLocale = locale === 'en' ? enUS : zhCN

  return (
    <ConfigProvider locale={antdLocale}>
      {children}
    </ConfigProvider>
  )
}
