'use client'

import { useEffect } from 'react'
import { useRouter } from '@/i18n/navigation'
import { Spin } from 'antd'

export default function Home() {
  const router = useRouter()

  useEffect(() => {
    const token = localStorage.getItem('admin_token')
    if (token) {
      router.push('/main/dashboard')
    } else {
      router.push('/login')
    }
  }, [router])

  return (
    <div style={{ 
      display: 'flex', 
      justifyContent: 'center', 
      alignItems: 'center', 
      height: '100vh' 
    }}>
      <Spin size="large" />
    </div>
  )
}
