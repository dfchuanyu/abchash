import { redirect } from 'next/navigation'
import { getLocale } from 'next-intl/server'

export default async function RootPage({ searchParams }: { searchParams: Record<string, string> }) {
  const locale = await getLocale()
  const qs = new URLSearchParams(searchParams).toString()
  redirect(`/${locale}${qs ? '?' + qs : ''}`)
}
