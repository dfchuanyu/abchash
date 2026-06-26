'use client'

import { useState } from 'react'
import { Card, Table, Select, Space, Typography, Tag } from 'antd'
import { useQuery } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import type { ColumnsType } from 'antd/es/table'

const { Text } = Typography

interface ChannelOrder {
  id: number
  channel_id: number
  channel_name: string
  user_id: number
  user_email: string
  order_no: string
  order_amount: number
  commission_amount: number
  created_at: string
}

interface Channel {
  id: number
  name: string
}

export default function ChannelOrdersPage() {
  const [channelFilter, setChannelFilter] = useState<number | undefined>(undefined)
  const [page, setPage] = useState(1)

  const { data: channels } = useQuery({
    queryKey: ['channels'],
    queryFn: async () => {
      const res = await adminApi.listChannels()
      return (res.data?.data || []) as Channel[]
    },
  })

  const { data, isLoading } = useQuery({
    queryKey: ['channelOrders', channelFilter, page],
    queryFn: async () => {
      const params: any = { page, page_size: 20 }
      if (channelFilter) params.channel_id = channelFilter
      const res = await adminApi.listChannelOrders(params)
      return res.data
    },
  })

  const columns: ColumnsType<ChannelOrder> = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    {
      title: '渠道', dataIndex: 'channel_name',
      render: (v: string) => <Tag color="blue">{v}</Tag>,
    },
    { title: '用户', dataIndex: 'user_email' },
    { title: '订单号', dataIndex: 'order_no', render: (v: string) => <Text code>{v}</Text> },
    {
      title: '订单金额', dataIndex: 'order_amount',
      render: (v: number) => `$${v?.toFixed(2)}`,
    },
    {
      title: '佣金', dataIndex: 'commission_amount',
      render: (v: number) => <Text type="success" strong>${v?.toFixed(2)}</Text>,
    },
    {
      title: '佣金比例',
      key: 'rate',
      render: (_, r) => r.order_amount > 0 ? `${((r.commission_amount / r.order_amount) * 100).toFixed(1)}%` : '-',
    },
    { title: '时间', dataIndex: 'created_at', render: (v: string) => v?.slice(0, 19) },
  ]

  return (
    <Card>
      <Space style={{ marginBottom: 16 }}>
        <Select
          allowClear
          placeholder="筛选渠道"
          style={{ width: 200 }}
          value={channelFilter}
          onChange={(v) => { setChannelFilter(v); setPage(1) }}
          options={(channels || []).map(c => ({ value: c.id, label: c.name }))}
        />
      </Space>

      <Table
        rowKey="id"
        columns={columns}
        dataSource={data?.data || []}
        loading={isLoading}
        pagination={{
          current: page,
          total: data?.total || 0,
          pageSize: 20,
          onChange: (p) => setPage(p),
          showTotal: (total) => `共 ${total} 条记录`,
        }}
        summary={() => {
          const list = (data?.data || []) as ChannelOrder[]
          const totalCommission = list.reduce((sum, r) => sum + (r.commission_amount || 0), 0)
          return list.length > 0 ? (
            <Table.Summary.Row>
              <Table.Summary.Cell index={0} colSpan={5} align="right">
                <Text strong>本页佣金合计：</Text>
              </Table.Summary.Cell>
              <Table.Summary.Cell index={5}>
                <Text type="success" strong>${totalCommission.toFixed(2)}</Text>
              </Table.Summary.Cell>
              <Table.Summary.Cell index={6} colSpan={2} />
            </Table.Summary.Row>
          ) : null
        }}
      />
    </Card>
  )
}
