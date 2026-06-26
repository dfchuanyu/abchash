'use client'

import { useEffect, useState } from 'react'
import { Card, Row, Col, Statistic, Spin, Typography } from 'antd'
import {
  ApartmentOutlined,
  ThunderboltOutlined,
  TeamOutlined,
} from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { PieChart, Pie, Cell, ResponsiveContainer, Tooltip, Legend } from 'recharts'
import { farmApi } from '@/lib/farm-api'

const { Title } = Typography

interface DashboardData {
  total_farms: number
  running_farms: number
  total_miners: number
  bound_miners: number
  total_agents: number
  online_agents: number
}

const COLORS = {
  running: '#52c41a',
  stopped: '#ff4d4f',
  online: '#52c41a',
  offline: '#ff4d4f',
}

export default function FarmDashboardPage() {
  const t = useTranslations('farmDashboard')
  const [loading, setLoading] = useState(true)
  const [data, setData] = useState<DashboardData | null>(null)

  useEffect(() => {
    let mounted = true
    const load = async () => {
      try {
        const res = await farmApi.getDashboard()
        if (mounted && res.data?.data) {
          setData(res.data.data as DashboardData)
        }
      } catch {
        if (mounted) setData(null)
      } finally {
        if (mounted) setLoading(false)
      }
    }
    load()
    return () => { mounted = false }
  }, [])

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: 300 }}>
        <Spin size="large" />
      </div>
    )
  }

  const d = data ?? {
    total_farms: 0,
    running_farms: 0,
    total_miners: 0,
    bound_miners: 0,
    total_agents: 0,
    online_agents: 0,
  }

  const farmStatusData = [
    { name: t('running'), value: d.running_farms, color: COLORS.running },
    { name: t('stopped'), value: Math.max(0, d.total_farms - d.running_farms), color: COLORS.stopped },
  ].filter((item) => item.value > 0)

  const agentStatusData = [
    { name: t('online'), value: d.online_agents, color: COLORS.online },
    { name: t('offline'), value: Math.max(0, d.total_agents - d.online_agents), color: COLORS.offline },
  ].filter((item) => item.value > 0)

  return (
    <div>
      <Title level={4}>{t('title')}</Title>

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={8}>
          <Card>
            <Statistic
              title={t('totalFarms')}
              value={d.total_farms}
              prefix={<ApartmentOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={8}>
          <Card>
            <Statistic
              title={t('runningFarms')}
              value={d.running_farms}
              prefix={<ApartmentOutlined style={{ color: COLORS.running }} />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={8}>
          <Card>
            <Statistic
              title={t('totalMiners')}
              value={d.total_miners}
              prefix={<ThunderboltOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={8}>
          <Card>
            <Statistic
              title={t('boundMiners')}
              value={d.bound_miners}
              prefix={<ThunderboltOutlined style={{ color: COLORS.running }} />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={8}>
          <Card>
            <Statistic
              title={t('totalAgents')}
              value={d.total_agents}
              prefix={<TeamOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={8}>
          <Card>
            <Statistic
              title={t('onlineAgents')}
              value={d.online_agents}
              prefix={<TeamOutlined style={{ color: COLORS.online }} />}
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24} lg={12}>
          <Card title={t('farmStatusDistribution')}>
            <ResponsiveContainer width="100%" height={300}>
              <PieChart>
                <Pie
                  data={farmStatusData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={100}
                  paddingAngle={2}
                  dataKey="value"
                >
                  {farmStatusData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip />
                <Legend />
              </PieChart>
            </ResponsiveContainer>
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title={t('agentStatusDistribution')}>
            <ResponsiveContainer width="100%" height={300}>
              <PieChart>
                <Pie
                  data={agentStatusData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={100}
                  paddingAngle={2}
                  dataKey="value"
                >
                  {agentStatusData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip />
                <Legend />
              </PieChart>
            </ResponsiveContainer>
          </Card>
        </Col>
      </Row>
    </div>
  )
}
