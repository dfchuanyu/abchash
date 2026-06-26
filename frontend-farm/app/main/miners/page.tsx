'use client'

import { useState } from 'react'
import { Card, Table, Tag, Select, Space, Button } from 'antd'
import { useTranslations } from 'next-intl'
import { useQuery } from '@tanstack/react-query'
import { useRouter } from '@/i18n/navigation'
import { farmApi } from '@/lib/api'

const STATUS_COLORS: Record<string, string> = {
  unbound: 'blue', bound: 'green', overdue: 'orange',
  upgrade: 'purple', maintain: 'red', downline: 'default',
}

export default function MinersPage() {
  const t = useTranslations('miners')
  const router = useRouter()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(50)
  const [statusFilter, setStatusFilter] = useState<string>('')
  const [farmFilter, setFarmFilter] = useState<string>('')

  const { data, isLoading } = useQuery({
    queryKey: ['all-miners', page, pageSize, statusFilter, farmFilter],
    queryFn: async () => {
      const params: any = { page, page_size: pageSize }
      if (statusFilter) params.status = statusFilter
      if (farmFilter) params.farm_id = farmFilter
      const res = await farmApi.listMiners(params)
      return res.data
    },
  })

  const { data: farms } = useQuery({
    queryKey: ['farms-list'],
    queryFn: async () => {
      const res = await farmApi.listFarms()
      return res.data.data || []
    },
  })

  const columns = [
    { title: t('no'), dataIndex: 'no', width: 140, render: (v: string) => v || '-' },
    { title: t('ip'), dataIndex: 'ip', width: 130 },
    { title: t('mac'), dataIndex: 'mac', width: 150 },
    { title: t('code'), dataIndex: 'code', width: 100 },
    {
      title: t('status'), dataIndex: 'status', width: 100,
      render: (s: string) => <Tag color={STATUS_COLORS[s] || 'default'}>{s}</Tag>,
    },
    { title: t('ghs5s'), dataIndex: 'ghs5s', width: 120, render: (v: number) => v?.toFixed(2) || '0.00' },
    { title: t('ghsav'), dataIndex: 'ghsav', width: 120, render: (v: number) => v?.toFixed(2) || '0.00' },
    {
      title: t('heartbeat'), dataIndex: 'heartbeat_time', width: 160,
      render: (v: string) => v ? new Date(v).toLocaleString() : '-',
    },
    {
      title: t('actions'), width: 80,
      render: (_: any, record: any) => (
        <Button size="small" onClick={() => router.push(`/main/miners/${record.id}`)}>{t('detail')}</Button>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>{t('title')}</h2>
        <Space>
          <Select
            allowClear placeholder={t('farmFilter')} style={{ width: 160 }}
            value={farmFilter || undefined}
            onChange={v => { setFarmFilter(v || ''); setPage(1) }}
            options={(farms || []).map((f: any) => ({ label: f.name, value: String(f.id) }))}
          />
          <Select
            allowClear placeholder={t('statusFilter')} style={{ width: 140 }}
            value={statusFilter || undefined}
            onChange={v => { setStatusFilter(v || ''); setPage(1) }}
            options={[
              { label: t('unbound'), value: 'unbound' },
              { label: t('bound'), value: 'bound' },
              { label: t('maintain'), value: 'maintain' },
              { label: t('upgrade'), value: 'upgrade' },
              { label: t('downline'), value: 'downline' },
            ]}
          />
        </Space>
      </div>
      <Card>
        <Table
          columns={columns} dataSource={data?.data || []} rowKey="id"
          loading={isLoading} scroll={{ x: 1200 }}
          pagination={{
            current: page, pageSize, total: data?.total || 0,
            onChange: (p, ps) => { setPage(p); setPageSize(ps || 50) },
            showSizeChanger: true,
          }}
        />
      </Card>
    </div>
  )
}
