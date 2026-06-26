'use client'

import { Card, Row, Col, Statistic, Typography } from 'antd'
import { ClusterOutlined, HddOutlined, CheckCircleOutlined, ThunderboltOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery } from '@tanstack/react-query'
import { farmApi } from '@/lib/api'

const { Title } = Typography

export default function DashboardPage() {
  const t = useTranslations('dashboard')

  const { data } = useQuery({
    queryKey: ['farm-dashboard'],
    queryFn: async () => {
      const res = await farmApi.getDashboard()
      return res.data.data
    },
  })

  return (
    <div>
      <Title level={3}>{t('title')}</Title>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('totalFarms')}
              value={data?.total_farms || 0}
              prefix={<ClusterOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('runningFarms')}
              value={data?.running_farms || 0}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('totalMiners')}
              value={data?.total_miners || 0}
              prefix={<HddOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('boundMiners')}
              value={data?.bound_miners || 0}
              prefix={<ThunderboltOutlined />}
              valueStyle={{ color: '#fa8c16' }}
            />
          </Card>
        </Col>
      </Row>
    </div>
  )
}
