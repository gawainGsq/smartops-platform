'use client'

import { useEffect, useState } from 'react'
import { Card, Row, Col, Statistic, Typography, Spin } from 'antd'
import { 
  DesktopOutlined, 
  AlertOutlined, 
  CheckCircleOutlined,
  UserOutlined 
} from '@ant-design/icons'
import { useAuthStore } from '@/stores/authStore'
import { api } from '@/lib/api'

const { Title } = Typography

interface DashboardStats {
  totalServers: number
  onlineServers: number
  activeAlerts: number
  totalUsers: number
}

export default function DashboardPage() {
  const [stats, setStats] = useState<DashboardStats | null>(null)
  const [loading, setLoading] = useState(true)
  const { user } = useAuthStore()

  useEffect(() => {
    fetchDashboardStats()
  }, [])

  const fetchDashboardStats = async () => {
    try {
      setLoading(true)
      
      // 并行获取各项统计数据
      const [serversRes, alertsRes, usersRes] = await Promise.all([
        api.get('/servers'),
        api.get('/monitor/alerts?status=active'),
        api.get('/users')
      ])

      const servers = serversRes.data.data || []
      const onlineServers = servers.filter((server: any) => server.status === 'online')
      const alerts = alertsRes.data.data || []
      const users = usersRes.data.data || []

      setStats({
        totalServers: servers.length,
        onlineServers: onlineServers.length,
        activeAlerts: alerts.length,
        totalUsers: users.length,
      })
    } catch (error) {
      console.error('Failed to fetch dashboard stats:', error)
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <Spin size="large" />
      </div>
    )
  }

  return (
    <div className="p-6">
      <div className="mb-6">
        <Title level={2}>欢迎回来，{user?.username}</Title>
        <p className="text-gray-600">这里是您的运维管理控制台</p>
      </div>

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card className="card hover:shadow-md transition-shadow">
            <Statistic
              title="总服务器数"
              value={stats?.totalServers || 0}
              prefix={<DesktopOutlined className="text-primary-600" />}
              valueStyle={{ color: '#0369a1' }}
            />
          </Card>
        </Col>

        <Col xs={24} sm={12} lg={6}>
          <Card className="card hover:shadow-md transition-shadow">
            <Statistic
              title="在线服务器"
              value={stats?.onlineServers || 0}
              prefix={<CheckCircleOutlined className="text-green-600" />}
              valueStyle={{ color: '#059669' }}
            />
          </Card>
        </Col>

        <Col xs={24} sm={12} lg={6}>
          <Card className="card hover:shadow-md transition-shadow">
            <Statistic
              title="活跃告警"
              value={stats?.activeAlerts || 0}
              prefix={<AlertOutlined className="text-red-600" />}
              valueStyle={{ color: '#dc2626' }}
            />
          </Card>
        </Col>

        <Col xs={24} sm={12} lg={6}>
          <Card className="card hover:shadow-md transition-shadow">
            <Statistic
              title="用户总数"
              value={stats?.totalUsers || 0}
              prefix={<UserOutlined className="text-purple-600" />}
              valueStyle={{ color: '#7c3aed' }}
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} className="mt-6">
        <Col xs={24} lg={12}>
          <Card title="最近活动" className="card">
            <div className="text-gray-500 text-center py-8">
              暂无最近活动记录
            </div>
          </Card>
        </Col>

        <Col xs={24} lg={12}>
          <Card title="系统状态" className="card">
            <div className="space-y-4">
              <div className="flex justify-between items-center">
                <span className="text-gray-600">数据库连接</span>
                <span className="text-green-600">正常</span>
              </div>
              <div className="flex justify-between items-center">
                <span className="text-gray-600">Redis连接</span>
                <span className="text-green-600">正常</span>
              </div>
              <div className="flex justify-between items-center">
                <span className="text-gray-600">AI服务</span>
                <span className="text-green-600">正常</span>
              </div>
            </div>
          </Card>
        </Col>
      </Row>
    </div>
  )
}
