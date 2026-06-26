'use client'

import { useState } from 'react'
import { Card, Table, Select, Space, Typography } from 'antd'
import { useQuery } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import type { ColumnsType } from 'antd/es/table'

const { Text } = Typography

interface ChannelUser {
  id: number
  channel_id: number
  channel_name: string
  user_id: number
  user_email: string
  registered_at: string
}

interface Channel {
  id: number
  name: string
}

export default function ChannelUsersPage() {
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
    queryKey: ['channelUsers', channelFilter, page],
    queryFn: async () => {
      const params: any = { page, page_size: 20 }
      if (channelFilter) params.channel_id = channelFilter
      const res = await adminApi.listChannelUsers(params)
      return res.data
    },
  })

  const columns: ColumnsType<ChannelUser> = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '渠道', dataIndex: 'channel_name', render: (v: string) => <Text strong>{v}</Text> },
    { title: '用户ID', dataIndex: 'user_id' },
    { title: '邮箱', dataIndex: 'user_email' },
    { title: '注册时间', dataIndex: 'registered_at', render: (v: string) => v?.slice(0, 19) },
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
          showTotal: (total) => `共 ${total} 个用户`,
        }}
      />
    </Card>
  )
}
