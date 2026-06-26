'use client'

import { useEffect } from 'react'
import { useRouter } from '@/i18n/navigation'
import { useLocale } from 'next-intl'

export default function RegisterRedirect() {
  const router = useRouter()
  const locale = useLocale()
  useEffect(() => {
    router.replace(`/${locale}/register`)
  }, [router, locale])
  return null
}
