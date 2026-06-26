import { getRequestConfig } from 'next-intl/server'
import { cookies, headers } from 'next/headers'

export default getRequestConfig(async () => {
  const headersList = await headers()
  const cookieStore = await cookies()

  // Priority: x-locale header (set by middleware from URL) > cookie > default
  let locale =
    headersList.get('x-locale') ||
    cookieStore.get('NEXT_LOCALE')?.value

  if (!locale || !['zh', 'en'].includes(locale)) {
    locale = 'zh'
  }

  return {
    locale,
    messages: (await import(`../messages/${locale}.json`)).default,
  }
})
