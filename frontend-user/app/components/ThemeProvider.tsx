'use client'

import { useState, useEffect } from 'react'
import { ConfigProvider, theme as antdTheme } from 'antd'
import { carbonTheme } from '@/lib/theme-v2'

/**
 * ThemeProvider — switches between default and Carbon v2 theme
 * based on ?theme=v2 URL parameter.
 *
 * - No parameter / ?theme=anything-else → current production theme (no-op)
 * - ?theme=v2 → Carbon Design System theme
 */
export default function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [isV2, setIsV2] = useState(false)

  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const themeValue = params.get('theme')
    const v2 = themeValue === 'v2'

    setIsV2(v2)

    if (v2) {
      document.documentElement.setAttribute('data-theme', 'v2')
    } else {
      document.documentElement.removeAttribute('data-theme')
    }
  }, [])

  if (!isV2) {
    // V1: no change to current behavior
    return <>{children}</>
  }

  return (
    <ConfigProvider
      theme={{
        algorithm: undefined, // Light, not dark
        ...carbonTheme,
        algorithm: undefined,
      }}
    >
      {children}
    </ConfigProvider>
  )
}
