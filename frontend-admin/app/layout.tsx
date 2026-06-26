import type { Metadata } from 'next'
import { AntdRegistry } from '@ant-design/nextjs-registry'
import { NextIntlClientProvider } from 'next-intl'
import { getMessages, getLocale } from 'next-intl/server'
import { AntdLocaleProvider } from './antd-locale-provider'
import { Providers } from './providers'
import './globals.css'

export const metadata: Metadata = {
  title: 'ABCHash Admin',
  description: 'Admin Dashboard',
}

export default async function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const locale = await getLocale()
  const messages = await getMessages()

  return (
    <html lang={locale}>
      <body>
        <NextIntlClientProvider messages={messages}>
          <AntdRegistry>
            <AntdLocaleProvider>
              <Providers>{children}</Providers>
            </AntdLocaleProvider>
          </AntdRegistry>
        </NextIntlClientProvider>
      </body>
    </html>
  )
}
