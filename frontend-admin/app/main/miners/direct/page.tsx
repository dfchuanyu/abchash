'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Modal, Form, Input,
  InputNumber, Select, Popconfirm,
} from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'

const { Title } = Typography

const statusColors: Record<string, string> = {
  active: 'green',
  sold_out: 'red',
  offline: 'default',
  futures: 'blue',
}

export default function DirectMinersPage() {
  const t = useTranslations('directMiners')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({
    queryKey: ['directMiners'],
    queryFn: async () => {
      const res = await adminApi.listDirectMiners()
      return res.data
    },
  })

  const { data: minersData } = useQuery({
    queryKey: ['miners'],
    queryFn: async () => {
      const res = await adminApi.listMiners()
      return res.data
    },
  })

  const saveMutation = useMutation({
    mutationFn: (values: any) =>
      editing
        ? adminApi.updateDirectMiner(editing.id, values)
        : adminApi.createDirectMiner(values),
    onSuccess: () => {
      message.success(editing ? t('updateSuccess') : t('createSuccess'))
      setModalOpen(false)
      form.resetFields()
      setEditing(null)
      queryClient.invalidateQueries({ queryKey: ['directMiners'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deleteDirectMiner(id),
    onSuccess: () => {
      message.success(t('deleteSuccess'))
      queryClient.invalidateQueries({ queryKey: ['directMiners'] })
    },
  })

  const handleEdit = (record: any) => {
    setEditing(record)
    form.setFieldsValue(record)
    setModalOpen(true)
  }

  const handleAdd = () => {
    setEditing(null)
    form.resetFields()
    setModalOpen(true)
  }

  const list = data?.direct_miners || data || []
  const minerOptions = (minersData?.miners || minersData || []).map((m: any) => ({
    label: m.name,
    value: m.id,
  }))

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 70 },
    { title: t('minerName'), dataIndex: ['miner', 'name'], key: 'miner_name', render: (_: any, r: any) => r.miner?.name || r.miner_id },
    { title: t('price'), dataIndex: 'price', key: 'price', render: (v: number) => v ? `$${v}` : '-' },
    { title: t('originalPrice'), dataIndex: 'original_price', key: 'original_price', render: (v: number) => v ? `$${v}` : '-' },
    { title: t('specification'), dataIndex: 'specification', key: 'specification', ellipsis: true },
    { title: t('shippingDate'), dataIndex: 'shipping_date', key: 'shipping_date' },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      render: (s: string) => <Tag color={statusColors[s] || 'default'}>{s}</Tag>,
    },
    {
      title: t('actions'),
      key: 'action',
      width: 160,
      render: (record: any) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => handleEdit(record)}>{tc('edit')}</Button>
          <Popconfirm title={t('confirmDelete')} onConfirm={() => deleteMutation.mutate(record.id)} okText={tc('confirm')} cancelText={tc('cancel')}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>{tc('delete')}</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>{t('title')}</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>{tc('add')}</Button>
      </div>

      <Card>
        <Table columns={columns} dataSource={list} rowKey="id" loading={isLoading} />
      </Card>

      <Modal
        title={editing ? t('editDirect') : t('addDirect')}
        open={modalOpen}
        width={720}
        onCancel={() => { setModalOpen(false); form.resetFields(); setEditing(null) }}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
      >
        <Form form={form} layout="vertical" onFinish={(values) => saveMutation.mutate(values)}>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px' }}>
            <Form.Item name="miner_id" label={t('minerProduct')} rules={[{ required: true }]}>
              <Select options={minerOptions} placeholder={t('selectMiner')} />
            </Form.Item>
            <Form.Item name="slug" label="Slug" rules={[{ required: true }]}>
              <Input />
            </Form.Item>
            <Form.Item name="price" label={t('price')}>
              <InputNumber style={{ width: '100%' }} prefix="$" />
            </Form.Item>
            <Form.Item name="original_price" label={t('originalPrice')}>
              <InputNumber style={{ width: '100%' }} prefix="$" />
            </Form.Item>
            <Form.Item name="specification" label={t('specification')}>
              <Input />
            </Form.Item>
            <Form.Item name="shipping_date" label={t('shippingDate')}>
              <Input />
            </Form.Item>
            <Form.Item name="status" label={t('status')}>
              <Select>
                <Select.Option value="active">{t('statusActive')}</Select.Option>
                <Select.Option value="sold_out">{t('statusSoldOut')}</Select.Option>
                <Select.Option value="offline">{t('statusOffline')}</Select.Option>
                <Select.Option value="futures">{t('statusFutures')}</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item name="payment_methods" label={t('paymentMethods')}>
              <Input />
            </Form.Item>
          </div>
        </Form>
      </Modal>
    </div>
  )
}
