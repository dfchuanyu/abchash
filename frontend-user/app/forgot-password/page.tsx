'use client'

import { useEffect } from 'react'
import { useRouter } from '@/i18n/navigation'
import { useLocale } from 'next-intl'

export default function ForgotPasswordRedirect() {
  const router = useRouter()
  const locale = useLocale()
  useEffect(() => {
    router.replace(`/${locale}/forgot-password`)
  }, [router, locale])
  return null
}
