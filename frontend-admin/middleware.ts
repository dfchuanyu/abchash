import { NextResponse } from 'next/server'
import type { NextRequest } from 'next/server'

export function middleware(request: NextRequest) {
  const locale = request.cookies.get('NEXT_LOCALE')?.value
  if (!locale) {
    const acceptLanguage = request.headers.get('accept-language') || ''
    const detectedLocale = acceptLanguage.includes('zh') ? 'zh' : 'en'
    const response = NextResponse.next()
    response.cookies.set('NEXT_LOCALE', detectedLocale, {
      path: '/',
      maxAge: 365 * 24 * 60 * 60,
    })
    return response
  }
  return NextResponse.next()
}

export const config = {
  matcher: ['/((?!api|_next|.*\\..*).*)'],
}
