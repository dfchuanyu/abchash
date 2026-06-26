'use client'

import { Card, Descriptions, Tag, Table, Button, Space, message, Typography } from 'antd'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation } from '@tanstack/react-query'
import { farmApi } from '@/lib/api'
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Legend } from 'recharts'

const { Title } = Typography

const STATUS_COLORS: Record<string, string> = {
  unbound: 'blue', bound: 'green', overdue: 'orange',
  upgrade: 'purple', maintain: 'red', downline: 'default',
}

export default function MinerDetailPage({ params }: { params: { id: string } }) {
  const t = useTranslations('miners')
  const minerId = parseInt(params.id)

  const { data: miner } = useQuery({
    queryKey: ['miner', minerId],
    queryFn: async () => {
      const res = await farmApi.getMiner(minerId)
      return res.data.data
    },
  })

  const { data: statuses } = useQuery({
    queryKey: ['miner-statuses', minerId],
    queryFn: async () => {
      const res = await farmApi.getMinerStatuses(minerId, 200)
      return res.data.data || []
    },
  })

  const { data: events } = useQuery({
    queryKey: ['miner-events', minerId],
    queryFn: async () => {
      const res = await farmApi.getMinerEvents(minerId, { page: 1, page_size: 50 })
      return res.data.data || []
    },
  })

  const upgradeMutation = useMutation({
    mutationFn: (category: string) => farmApi.upgradeMiner(minerId, category),
    onSuccess: () => message.success(t('upgradeSent')),
    onError: (err: any) => message.error(err.response?.data?.error || 'Failed'),
  })

  const chartData = (statuses || []).map((s: any) => ({
    time: new Date(s.created_at).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }),
    'GHs 5s': s.ghs5s,
    'GHs Avg': s.ghsav,
  })).reverse()

  const eventColumns = [
    { title: t('createdAt'), dataIndex: 'created_at', width: 160, render: (v: string) => new Date(v).toLocaleString() },
    { title: t('source'), dataIndex: 'source', width: 80 },
    { title: 'IP', dataIndex: 'ip', width: 130 },
    { title: t('afterConf'), dataIndex: 'after_conf', ellipsis: true },
  ]

  if (!miner) return null

  return (
    <div>
      <Title level={3}>{miner.code || 'Miner'} - {miner.ip}</Title>

      <Card title={t('currentStatus')} style={{ marginBottom: 16 }} extra={
        <Space>
          <Button size="small" onClick={() => upgradeMutation.mutate('bit')}>{t('upgradeFirmware')}</Button>
          <Button size="small" onClick={() => upgradeMutation.mutate('rootfs')}>{t('upgradeRootfs')}</Button>
        </Space>
      }>
        <Descriptions bordered size="small" column={3}>
          <Descriptions.Item label={t('no')}>{miner.no || '-'}</Descriptions.Item>
          <Descriptions.Item label={t('ip')}>{miner.ip}</Descriptions.Item>
          <Descriptions.Item label={t('mac')}>{miner.mac || '-'}</Descriptions.Item>
          <Descriptions.Item label={t('code')}>{miner.code || '-'}</Descriptions.Item>
          <Descriptions.Item label={t('status')}>
            <Tag color={STATUS_COLORS[miner.status] || 'default'}>{miner.status}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label={t('ghs5s')}>{miner.ghs5s?.toFixed(2) || '0.00'}</Descriptions.Item>
          <Descriptions.Item label={t('ghsav')}>{miner.ghsav?.toFixed(2) || '0.00'}</Descriptions.Item>
          <Descriptions.Item label={t('heartbeat')}>
            {miner.heartbeat_time ? new Date(miner.heartbeat_time).toLocaleString() : '-'}
          </Descriptions.Item>
        </Descriptions>
      </Card>

      {chartData.length > 0 && (
        <Card title={t('statusHistory')} style={{ marginBottom: 16 }}>
          <div style={{ height: 300 }}>
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="time" fontSize={12} />
                <YAxis fontSize={12} />
                <Tooltip />
                <Legend />
                <Line type="monotone" dataKey="GHs 5s" stroke="#1890ff" strokeWidth={2} dot={false} />
                <Line type="monotone" dataKey="GHs Avg" stroke="#52c41a" strokeWidth={2} dot={false} />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </Card>
      )}

      <Card title={t('eventLog')}>
        <Table columns={eventColumns} dataSource={events || []} rowKey="id" size="small" />
      </Card>
    </div>
  )
}
