'use client'
import { useMessages } from 'next-intl'

/**
 * Translates database text values using the 'fields' i18n namespace.
 * Falls back to the raw value if no translation is found.
 */
export function useFieldTranslate() {
  const messages = useMessages()
  const fieldMsgs = (messages as any)?.fields as Record<string, string> | undefined

  return (value: string | undefined | null, fallback?: string): string => {
    if (!value || value === '-') return fallback || value || '-'
    if (fieldMsgs && fieldMsgs[value]) return fieldMsgs[value]
    return value
  }
}
