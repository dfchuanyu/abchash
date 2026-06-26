import type { Metadata } from 'next'
import { AntdRegistry } from '@ant-design/nextjs-registry'
import { NextIntlClientProvider } from 'next-intl'
import { getMessages, getLocale } from 'next-intl/server'
import { AntdLocaleProvider } from './antd-locale-provider'
import { Providers } from './providers'
import ThemeProvider from './components/ThemeProvider'
import './globals.css'

export const metadata: Metadata = {
  title: 'ABCHash - Mining Platform',
  description: 'ABCHash Mining Platform',
  icons: {
    icon: '/favicon.ico',
  },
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
              <ThemeProvider>
                <Providers>{children}</Providers>
              </ThemeProvider>
            </AntdLocaleProvider>
          </AntdRegistry>
        </NextIntlClientProvider>
      </body>
    </html>
  )
}
