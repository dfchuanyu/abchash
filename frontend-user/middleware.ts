import { NextResponse } from 'next/server'
import type { NextRequest } from 'next/server'

const locales = ['zh', 'en']
const defaultLocale = 'zh'

export function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl

  // Check if path starts with a valid locale (e.g. /zh, /en, /zh/miners)
  const pathnameLocale = locales.find(
    (locale) => pathname === `/${locale}` || pathname.startsWith(`/${locale}/`)
  )

  if (pathnameLocale) {
    // Rewrite /zh/... → /locale/... (internal), URL stays as /zh/...
    const newPathname = pathname.replace(new RegExp(`^/${pathnameLocale}`), '/locale')
    const url = request.nextUrl.clone()
    url.pathname = newPathname

    const requestHeaders = new Headers(request.headers)
    requestHeaders.set('x-locale', pathnameLocale)

    const response = NextResponse.rewrite(url, { request: { headers: requestHeaders } })
    response.cookies.set('NEXT_LOCALE', pathnameLocale, {
      path: '/',
      maxAge: 365 * 24 * 60 * 60,
    })
    return response
  }

  // For other paths (like /main/, /login, etc.), detect locale from cookie
  const locale = request.cookies.get('NEXT_LOCALE')?.value
  if (!locale) {
    const acceptLanguage = request.headers.get('accept-language') || ''
    const detectedLocale = acceptLanguage.includes('zh') ? 'zh' : 'en'
    const requestHeaders = new Headers(request.headers)
    requestHeaders.set('x-locale', detectedLocale)
    const response = NextResponse.next({ request: { headers: requestHeaders } })
    response.cookies.set('NEXT_LOCALE', detectedLocale, {
      path: '/',
      maxAge: 365 * 24 * 60 * 60,
    })
    return response
  }

  // Pass existing locale via header
  const requestHeaders = new Headers(request.headers)
  requestHeaders.set('x-locale', locale)
  return NextResponse.next({ request: { headers: requestHeaders } })
}

export const config = {
  matcher: ['/((?!api|_next|.*\\..*).*)'],
}
