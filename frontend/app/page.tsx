'use client'

import { useEffect } from 'react'
import { useRouter } from 'next/navigation'
import { useAuthStore } from '@/stores/authStore'

export default function HomePage() {
  const router = useRouter()
  const { user, token } = useAuthStore()

  useEffect(() => {
    // 检查用户是否已登录
    if (token && user) {
      router.push('/dashboard')
    } else {
      router.push('/login')
    }
  }, [user, token, router])

  return null
}
