'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, Modal, Form, Input,
  InputNumber, Popconfirm, message,
} from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined, CopyOutlined, EyeOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import type { ColumnsType } from 'antd/es/table'

const { Title } = Typography

interface Channel {
  id: number
  name: string
  code: string
  commission_rate: number
  status: string
  remark: string
  user_count: number
  order_count: number
  total_commission: number
  created_at: string
}

interface CommissionRecord {
  id: number
  order_no: string
  user_id: number
  order_amount: number
  commission_amount: number
  created_at: string
}

export default function ChannelsPage() {
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Channel | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const [detailChannel, setDetailChannel] = useState<any>(null)
  const [commPage, setCommPage] = useState(1)
  const [form] = Form.useForm()

  // ===== 列表 =====
  const { data, isLoading } = useQuery({
    queryKey: ['channels'],
    queryFn: async () => {
      const res = await adminApi.listChannels()
      return (res.data?.data || []) as Channel[]
    },
  })

  // ===== 详情 =====
  const { data: detailData, isLoading: detailLoading } = useQuery({
    queryKey: ['channelDetail', detailChannel?.id],
    enabled: !!detailChannel?.id,
    queryFn: async () => {
      const res = await adminApi.getChannel(detailChannel.id)
      return res.data?.data
    },
  })

  // ===== 佣金明细 =====
  const { data: commData } = useQuery({
    queryKey: ['channelCommissions', detailChannel?.id, commPage],
    enabled: !!detailChannel?.id,
    queryFn: async () => {
      const res = await adminApi.listChannelCommissions(detailChannel.id, { page: commPage, page_size: 20 })
      return res.data
    },
  })

  // ===== Mutations =====
  const createMut = useMutation({
    mutationFn: adminApi.createChannel,
    onSuccess: () => {
      message.success('创建成功')
      setModalOpen(false)
      form.resetFields()
      queryClient.invalidateQueries({ queryKey: ['channels'] })
    },
    onError: (err: any) => message.error(err.response?.data?.error || '创建失败'),
  })

  const updateMut = useMutation({
    mutationFn: ({ id, ...data }: any) => adminApi.updateChannel(id, data),
    onSuccess: () => {
      message.success('更新成功')
      setModalOpen(false)
      setEditing(null)
      form.resetFields()
      queryClient.invalidateQueries({ queryKey: ['channels'] })
      queryClient.invalidateQueries({ queryKey: ['channelDetail'] })
    },
    onError: (err: any) => message.error(err.response?.data?.error || '更新失败'),
  })

  const deleteMut = useMutation({
    mutationFn: adminApi.deleteChannel,
    onSuccess: () => {
      message.success('删除成功')
      queryClient.invalidateQueries({ queryKey: ['channels'] })
    },
    onError: (err: any) => message.error(err.response?.data?.error || '删除失败'),
  })

  // ===== Helpers =====
  const openEdit = (record: Channel) => {
    setEditing(record)
    form.setFieldsValue({
      name: record.name,
      commission_rate: record.commission_rate,
      status: record.status,
      remark: record.remark,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    const values = await form.validateFields()
    if (editing) {
      updateMut.mutate({ id: editing.id, ...values })
    } else {
      createMut.mutate(values)
    }
  }

  const handleCopyLink = (code: string) => {
    const link = `https://abchash.net?ref=${code}`
    navigator.clipboard.writeText(link).then(() => message.success('推广链接已复制'))
      .catch(() => message.info(link))
  }

  const columns: ColumnsType<Channel> = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '渠道名称', dataIndex: 'name' },
    { title: '标识码', dataIndex: 'code', render: (v: string) => <Tag>{v}</Tag> },
    {
      title: '佣金比例', dataIndex: 'commission_rate',
      render: (v: number) => `${(v * 100).toFixed(1)}%`,
    },
    {
      title: '状态', dataIndex: 'status',
      render: (v: string) => v === 'active' ? <Tag color="green">启用</Tag> : <Tag color="default">禁用</Tag>,
    },
    { title: '注册用户', dataIndex: 'user_count' },
    { title: '订单数', dataIndex: 'order_count' },
    {
      title: '佣金总额', dataIndex: 'total_commission',
      render: (v: number) => `$${v?.toFixed(2) || '0.00'}`,
    },
    {
      title: '操作', key: 'actions', width: 240,
      render: (_, record) => (
        <Space size="small">
          <Button size="small" icon={<EyeOutlined />} onClick={() => { setDetailChannel(record); setCommPage(1); setDetailOpen(true) }}>详情</Button>
          <Button size="small" icon={<CopyOutlined />} onClick={() => handleCopyLink(record.code)}>链接</Button>
          <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(record)}>编辑</Button>
          <Popconfirm title="确定删除？仅无绑定用户时可删" onConfirm={() => deleteMut.mutate(record.id)}>
            <Button size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const commColumns: ColumnsType<CommissionRecord> = [
    { title: '订单号', dataIndex: 'order_no' },
    { title: '用户ID', dataIndex: 'user_id', width: 80 },
    {
      title: '订单金额', dataIndex: 'order_amount',
      render: (v: number) => `$${v?.toFixed(2)}`,
    },
    {
      title: '佣金', dataIndex: 'commission_amount',
      render: (v: number) => `$${v?.toFixed(2)}`,
    },
    { title: '时间', dataIndex: 'created_at', render: (v: string) => v?.slice(0, 10) },
  ]

  return (
    <>
      <Card>
        <Space style={{ marginBottom: 16, justifyContent: 'space-between', width: '100%' }}>
          <Button type="primary" icon={<PlusOutlined />} onClick={() => {
            setEditing(null)
            form.resetFields()
            setModalOpen(true)
          }}>新建渠道</Button>
        </Space>

        <Table
          rowKey="id"
          columns={columns}
          dataSource={data || []}
          loading={isLoading}
          pagination={false}
        />
      </Card>

      {/* 新建/编辑弹窗 */}
      <Modal
        title={editing ? '编辑渠道' : '新建渠道'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => { setModalOpen(false); setEditing(null); form.resetFields() }}
        confirmLoading={createMut.isPending || updateMut.isPending}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="渠道名称" rules={[{ required: true, message: '请输入渠道名称' }]}>
            <Input placeholder="如：深圳矿工社区" />
          </Form.Item>
          <Form.Item name="commission_rate" label="佣金比例" rules={[{ required: true, message: '请输入佣金比例' }]}>
            <InputNumber min={0} max={1} step={0.001} style={{ width: '100%' }}
              addonAfter="如 0.05 = 5%"
              placeholder="0.05"
            />
          </Form.Item>
          {editing && (
            <Form.Item name="status" label="状态">
              <Input placeholder="active / disabled" />
            </Form.Item>
          )}
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} placeholder="可选备注" />
          </Form.Item>
        </Form>
      </Modal>

      {/* 详情弹窗 */}
      <Modal
        title={detailChannel ? `渠道详情 - ${detailChannel.name}` : '渠道详情'}
        open={detailOpen}
        onCancel={() => { setDetailOpen(false); setDetailChannel(null) }}
        footer={null}
        width={800}
      >
        {detailData && (
          <>
            <Card size="small" style={{ marginBottom: 16 }}>
              <Space direction="vertical">
                <span>标识码: <Tag>{detailData.channel?.code}</Tag></span>
                <span>佣金比例: {(detailData.channel?.commission_rate * 100).toFixed(1)}%</span>
                <span>推广链接: <Tag color="blue" style={{ cursor: 'pointer' }} onClick={() => handleCopyLink(detailData.channel?.code)}>{detailData.link}</Tag> <Button size="small" icon={<CopyOutlined />} onClick={() => handleCopyLink(detailData.channel?.code)}>复制</Button></span>
                <Space size="large">
                  <span>注册用户: <strong>{detailData.user_count}</strong></span>
                  <span>订单数: <strong>{detailData.order_count}</strong></span>
                  <span>佣金总额: <strong>${(detailData.total_commission || 0).toFixed(2)}</strong></span>
                </Space>
              </Space>
            </Card>
            <Title level={5}>佣金明细</Title>
            <Table
              rowKey="id"
              columns={commColumns}
              dataSource={commData?.data || []}
              loading={detailLoading}
              pagination={{
                current: commPage,
                total: commData?.total || 0,
                pageSize: 20,
                onChange: (p) => setCommPage(p),
              }}
              size="small"
            />
          </>
        )}
      </Modal>
    </>
  )
}
