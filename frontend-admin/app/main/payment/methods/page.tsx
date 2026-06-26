'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Modal, Form, Input,
  InputNumber, Switch, Popconfirm,
} from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title } = Typography
const { TextArea } = Input

export default function PaymentMethodsPage() {
  const t = useTranslations('paymentMethods')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({
    queryKey: ['paymentMethods'],
    queryFn: async () => {
      const res = await adminApi.listPaymentMethods()
      return res.data
    },
  })

  const saveMutation = useMutation({
    mutationFn: (values: any) => {
      // 将 networks 字符串转为 JSON
      const payload = {
        ...values,
        networks: typeof values.networks === 'string'
          ? JSON.stringify(values.networks.split('\n').map((s: string) => s.trim()).filter(Boolean))
          : values.networks,
      }
      return editing
        ? adminApi.updatePaymentMethod(editing.id, payload)
        : adminApi.createPaymentMethod(payload)
    },
    onSuccess: () => {
      message.success(editing ? t('updateSuccess') : t('createSuccess'))
      setModalOpen(false)
      form.resetFields()
      setEditing(null)
      queryClient.invalidateQueries({ queryKey: ['paymentMethods'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deletePaymentMethod(id),
    onSuccess: () => {
      message.success(t('deleteSuccess'))
      queryClient.invalidateQueries({ queryKey: ['paymentMethods'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const handleEdit = (record: any) => {
    setEditing(record)
    // 解析 networks JSON 为多行文本
    let networksText = ''
    if (record.networks) {
      try {
        const arr = JSON.parse(record.networks)
        networksText = Array.isArray(arr) ? arr.join('\n') : record.networks
      } catch {
        networksText = record.networks
      }
    }
    form.setFieldsValue({
      ...record,
      networks: networksText,
    })
    setModalOpen(true)
  }

  const handleAdd = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ enabled: true, sort_order: 0, exchange_rate: 1 })
    setModalOpen(true)
  }

  const parseNetworks = (networks: string): string[] => {
    if (!networks) return []
    try {
      const arr = JSON.parse(networks)
      return Array.isArray(arr) ? arr : []
    } catch {
      return []
    }
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 60 },
    {
      title: t('icon'),
      key: 'icon',
      width: 60,
      render: (record: any) => (
        <span style={{
          display: 'inline-flex', width: 32, height: 32, borderRadius: '50%',
          background: '#1890ff', color: '#fff', alignItems: 'center', justifyContent: 'center',
          fontWeight: 700, fontSize: 14,
        }}>
          {record.icon}
        </span>
      ),
    },
    { title: t('currency'), dataIndex: 'currency', key: 'currency', width: 100 },
    { title: t('name'), dataIndex: 'name', key: 'name', width: 120 },
    {
      title: t('exchangeRate'),
      dataIndex: 'exchange_rate',
      key: 'exchange_rate',
      width: 150,
      render: (v: number) => v?.toLocaleString('en-US', { maximumFractionDigits: 8 }),
    },
    { title: t('rateDesc'), dataIndex: 'rate_desc', key: 'rate_desc', width: 200 },
    {
      title: t('networks'),
      dataIndex: 'networks',
      key: 'networks',
      render: (v: string) => {
        const list = parseNetworks(v)
        return list.length > 0 ? (
          <Space wrap>
            {list.map((n, i) => <Tag key={i}>{n}</Tag>)}
          </Space>
        ) : '-'
      },
    },
    {
      title: t('enabled'),
      dataIndex: 'enabled',
      key: 'enabled',
      width: 80,
      render: (v: boolean) => <Tag color={v ? 'green' : 'default'}>{v ? t('yes') : t('no')}</Tag>,
    },
    { title: t('sortOrder'), dataIndex: 'sort_order', key: 'sort_order', width: 80 },
    {
      title: t('updatedAt'),
      dataIndex: 'updated_at',
      key: 'updated_at',
      width: 160,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: t('actions'),
      key: 'action',
      width: 140,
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
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>{t('addMethod')}</Button>
      </div>

      <Card>
        <Table
          columns={columns}
          dataSource={data?.data || []}
          rowKey="id"
          loading={isLoading}
          pagination={false}
          scroll={{ x: 1200 }}
        />
      </Card>

      <Modal
        title={editing ? t('editMethod') : t('addMethod')}
        open={modalOpen}
        width={640}
        onCancel={() => { setModalOpen(false); form.resetFields(); setEditing(null) }}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
      >
        <Form form={form} layout="vertical" onFinish={(values) => saveMutation.mutate(values)}>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px' }}>
            <Form.Item name="currency" label={t('currency')} rules={[{ required: true, message: t('currencyRequired') }]}>
              <Input placeholder={t('currencyPlaceholder')} />
            </Form.Item>
            <Form.Item name="name" label={t('name')} rules={[{ required: true, message: t('nameRequired') }]}>
              <Input placeholder={t('namePlaceholder')} />
            </Form.Item>
            <Form.Item name="icon" label={t('icon')}>
              <Input placeholder={t('iconPlaceholder')} maxLength={5} />
            </Form.Item>
            <Form.Item name="icon_class" label={t('iconClass')}>
              <Input placeholder={t('iconClassPlaceholder')} />
            </Form.Item>
            <Form.Item name="exchange_rate" label={t('exchangeRate')} rules={[{ required: true, message: t('exchangeRateRequired') }]}>
              <InputNumber style={{ width: '100%' }} min={0} step={0.01} />
            </Form.Item>
            <Form.Item name="rate_desc" label={t('rateDesc')}>
              <Input placeholder={t('rateDescPlaceholder')} />
            </Form.Item>
            <Form.Item name="sort_order" label={t('sortOrder')}>
              <InputNumber style={{ width: '100%' }} min={0} />
            </Form.Item>
            <Form.Item name="enabled" label={t('enabled')} valuePropName="checked">
              <Switch />
            </Form.Item>
          </div>
          <Form.Item name="networks" label={t('networks')} extra={t('networksHint')}>
            <TextArea rows={5} placeholder={t('networksPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
