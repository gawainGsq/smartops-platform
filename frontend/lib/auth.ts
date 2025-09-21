import { cookies } from 'next/headers'

export async function getServerSession() {
  const cookieStore = cookies()
  const token = cookieStore.get('token')
  
  if (!token) {
    return null
  }

  // 这里可以验证token的有效性
  // 暂时简单返回一个session对象
  return {
    token: token.value,
    user: {
      id: 1,
      username: 'admin',
      role: 'admin'
    }
  }
}
