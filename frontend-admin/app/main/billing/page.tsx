'use client'

import { useState } from 'react'
import { Card, Row, Col, Statistic, Table, Typography, Tag, DatePicker } from 'antd'
import { DollarOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, PieChart, Pie, Cell, Legend } from 'recharts'

const { Title } = Typography
const { RangePicker } = DatePicker

// Mock data for charts
const revenueData = [
  { date: '01/01', revenue: 15000, spend: 12000 },
  { date: '01/02', revenue: 18000, spend: 14000 },
  { date: '01/03', revenue: 22000, spend: 16000 },
  { date: '01/04', revenue: 25000, spend: 18000 },
  { date: '01/05', revenue: 20000, spend: 15000 },
  { date: '01/06', revenue: 28000, spend: 20000 },
  { date: '01/07', revenue: 30000, spend: 22000 },
]

const gpuUsageData = [
  { name: 'A100', value: 45, color: '#1890ff' },
  { name: 'V100', value: 25, color: '#52c41a' },
  { name: 'RTX4090', value: 20, color: '#faad14' },
  { name: 'RTX3090', value: 10, color: '#722ed1' },
]

const topUsersData = [
  { rank: 1, username: 'user_001', spent: 15680.50, jobs: 45 },
  { rank: 2, username: 'user_023', spent: 12350.00, jobs: 38 },
  { rank: 3, username: 'user_089', spent: 9800.25, jobs: 29 },
  { rank: 4, username: 'user_156', spent: 7650.00, jobs: 22 },
  { rank: 5, username: 'user_234', spent: 5400.75, jobs: 18 },
]

export default function BillingPage() {
  const t = useTranslations('billing')
  const tc = useTranslations('common')
  
  const { data: stats } = useQuery({
    queryKey: ['dashboardStats'],
    queryFn: async () => {
      const res = await adminApi.getDashboard()
      return res.data.stats
    },
  })

  const topUsersColumns = [
    {
      title: t('rank'),
      dataIndex: 'rank',
      key: 'rank',
      width: 60,
      render: (rank: number) => (
        <Tag color={rank <= 3 ? 'gold' : 'default'}>{rank}</Tag>
      ),
    },
    {
      title: t('username'),
      dataIndex: 'username',
      key: 'username',
    },
    {
      title: t('spentAmount'),
      dataIndex: 'spent',
      key: 'spent',
      render: (spent: number) => `¥${spent.toFixed(2)}`,
    },
    {
      title: t('jobCount'),
      dataIndex: 'jobs',
      key: 'jobs',
    },
  ]

  return (
    <div>
      <Title level={4}>{t('title')}</Title>

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('totalRevenue')}
              value={stats?.total_revenue || 0}
              precision={2}
              prefix={<DollarOutlined />}
              suffix={tc('yuan')}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('monthlyRevenue')}
              value={stats?.monthly_revenue || 0}
              precision={2}
              suffix={tc('yuan')}
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('runningJobs')}
              value={stats?.running_jobs || 0}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title={t('pendingJobs')}
              value={stats?.pending_jobs || 0}
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24} lg={16}>
          <Card title={t('revenueTrend')}>
            <ResponsiveContainer width="100%" height={300}>
              <LineChart data={revenueData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="date" />
                <YAxis />
                <Tooltip />
                <Legend />
                <Line type="monotone" dataKey="revenue" stroke="#1890ff" name={t('revenue')} strokeWidth={2} />
                <Line type="monotone" dataKey="spend" stroke="#52c41a" name={t('spending')} strokeWidth={2} />
              </LineChart>
            </ResponsiveContainer>
          </Card>
        </Col>
        <Col xs={24} lg={8}>
          <Card title={t('gpuUsage')}>
            <ResponsiveContainer width="100%" height={300}>
              <PieChart>
                <Pie
                  data={gpuUsageData}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={100}
                  dataKey="value"
                  label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}
                >
                  {gpuUsageData.map((entry, index) => (
                    <Cell key={`cell-${index}`} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip />
              </PieChart>
            </ResponsiveContainer>
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24}>
          <Card title={t('topUsers')}>
            <Table
              columns={topUsersColumns}
              dataSource={topUsersData}
              rowKey="rank"
              pagination={false}
            />
          </Card>
        </Col>
      </Row>
    </div>
  )
}
