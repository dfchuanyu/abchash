'use client'

import { useState, useEffect } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Modal, Form, Input,
  InputNumber, Select, Popconfirm, Radio,
} from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import { farmApi } from '@/lib/farm-api'

const { Title } = Typography

const rentalTypeColors: Record<string, string> = {
  package: 'blue',
  daily: 'orange',
}

const rentalTypeLabels: Record<string, string> = {
  package: '打包价',
  daily: '分开算',
}

const statusColors: Record<string, string> = {
  active: 'green',
  sold_out: 'red',
  offline: 'default',
}

export default function RentalsPage() {
  const t = useTranslations('rentals')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()
  const [typeFilter, setTypeFilter] = useState<string>('')
  const [farms, setFarms] = useState<any[]>([])

  useEffect(() => {
    farmApi.listFarms({ status: '' }).then(res => {
      setFarms(res.data?.data || res.data || [])
    }).catch(() => {})
  }, [])

  const { data, isLoading } = useQuery({
    queryKey: ['rentals', typeFilter],
    queryFn: async () => {
      const params: any = { page: 1, page_size: 200 }
      if (typeFilter) params.type = typeFilter
      const res = await adminApi.listRentals(params)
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

  const rentalType = Form.useWatch('rental_type', form)

  const saveMutation = useMutation({
    mutationFn: (values: any) =>
      editing
        ? adminApi.updateRental(editing.id, values)
        : adminApi.createRental(values),
    onSuccess: () => {
      message.success(editing ? t('updateSuccess') : t('createSuccess'))
      setModalOpen(false)
      form.resetFields()
      setEditing(null)
      queryClient.invalidateQueries({ queryKey: ['rentals'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deleteRental(id),
    onSuccess: () => {
      message.success(t('deleteSuccess'))
      queryClient.invalidateQueries({ queryKey: ['rentals'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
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

  const list = data?.rentals || data?.data || data || []
  const minerOptions = (minersData?.miners || minersData || []).map((m: any) => ({
    label: m.name,
    value: m.id,
  }))

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 70 },
    {
      title: t('baseMiner'),
      dataIndex: ['miner', 'name'],
      key: 'miner_name',
      render: (_: any, r: any) => r.miner?.name || r.miner_id || '-',
    },
    {
      title: t('rentalType'),
      dataIndex: 'rental_type',
      key: 'rental_type',
      render: (s: string) => (
        <Tag color={rentalTypeColors[s] || 'default'}>
          {rentalTypeLabels[s] || s}
        </Tag>
      ),
    },
    {
      title: t('days'),
      dataIndex: 'days',
      key: 'days',
      render: (v: number) => (v != null ? v : '-'),
    },
    {
      title: t('priceOrRent'),
      dataIndex: 'price',
      key: 'price',
      render: (_: any, r: any) => {
        if (r.rental_type === 'package') {
          return r.price != null ? `$${r.price}` : '-'
        }
        return r.total_rent != null ? `$${r.total_rent}` : '-'
      },
    },
    {
      title: t('hostingFee'),
      dataIndex: 'hosting_fee',
      key: 'hosting_fee',
      render: (_: any, r: any) => {
        if (r.rental_type === 'daily') {
          return r.hosting_fee != null ? `$${r.hosting_fee}/kWh` : '-'
        }
        return '-'
      },
    },
    {
      title: t('availableQty'),
      dataIndex: 'available_qty',
      key: 'available_qty',
      render: (v: number) => (v != null ? v : '-'),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      render: (s: string) => <Tag color={statusColors[s] || 'default'}>{s}</Tag>,
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
    {
      title: t('actions'),
      key: 'action',
      width: 160,
      render: (_: any, record: any) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => handleEdit(record)}>
            {tc('edit')}
          </Button>
          <Popconfirm
            title={t('confirmDelete')}
            onConfirm={() => deleteMutation.mutate(record.id)}
            okText={tc('confirm')}
            cancelText={tc('cancel')}
          >
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              {tc('delete')}
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>{t('title')}</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
          {tc('add')}
        </Button>
      </div>

      <div style={{ marginBottom: 16 }}>
        <Radio.Group
          value={typeFilter}
          onChange={(e) => setTypeFilter(e.target.value)}
          optionType="button"
          buttonStyle="solid"
        >
          <Radio.Button value="">{t('allTypes')}</Radio.Button>
          <Radio.Button value="package">{rentalTypeLabels.package}</Radio.Button>
          <Radio.Button value="daily">{rentalTypeLabels.daily}</Radio.Button>
        </Radio.Group>
      </div>

      <Card>
        <Table columns={columns} dataSource={list} rowKey="id" loading={isLoading} />
      </Card>

      <Modal
        title={editing ? t('editRental') : t('addRental')}
        open={modalOpen}
        width={720}
        onCancel={() => {
          setModalOpen(false)
          form.resetFields()
          setEditing(null)
        }}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(values) => {
            // Convert InputNumber values to strings for backend Go string fields
            if (values.hosting_fee != null && typeof values.hosting_fee === 'number') {
              values.hosting_fee = String(values.hosting_fee)
            }
            if (values.hosting_daily != null && typeof values.hosting_daily === 'number') {
              values.hosting_daily = String(values.hosting_daily)
            }
            saveMutation.mutate(values)
          }}
        >
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px' }}>
            <Form.Item name="miner_id" label={t('baseMiner')} rules={[{ required: true }]}>
              <Select options={minerOptions} placeholder={t('selectMiner')} showSearch optionFilterProp="label" />
            </Form.Item>
            <Form.Item name="slug" label="Slug">
              <Input placeholder={t('slugPlaceholder')} />
            </Form.Item>
            <Form.Item name="rental_type" label={t('rentalType')} rules={[{ required: true }]}>
              <Radio.Group>
                <Radio.Button value="package">{rentalTypeLabels.package}</Radio.Button>
                <Radio.Button value="daily">{rentalTypeLabels.daily}</Radio.Button>
              </Radio.Group>
            </Form.Item>
            <Form.Item name="days" label={t('days')}>
              <InputNumber style={{ width: '100%' }} min={1} />
            </Form.Item>
            {rentalType === 'package' && (
              <Form.Item name="price" label={t('price')}>
                <InputNumber style={{ width: '100%' }} prefix="$" min={0} />
              </Form.Item>
            )}
            {rentalType === 'daily' && (
              <>
                <Form.Item name="total_rent" label={t('totalRent')}>
                  <InputNumber style={{ width: '100%' }} prefix="$" min={0} />
                </Form.Item>
                <Form.Item name="hosting_fee" label={t('hostingFee')}>
                  <InputNumber style={{ width: '100%' }} prefix="$" addonAfter="/kWh" min={0} />
                </Form.Item>
                <Form.Item name="hosting_daily" label={t('hostingDaily')}>
                  <InputNumber style={{ width: '100%' }} prefix="$" addonAfter="/day" min={0} />
                </Form.Item>
              </>
            )}
            <Form.Item name="available_qty" label={t('availableQty')}>
              <InputNumber style={{ width: '100%' }} min={0} />
            </Form.Item>
            <Form.Item name="status" label={t('status')}>
              <Select>
                <Select.Option value="active">{t('statusActive')}</Select.Option>
                <Select.Option value="sold_out">{t('statusSoldOut')}</Select.Option>
                <Select.Option value="offline">{t('statusOffline')}</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item name="pool" label={t('pool')}>
              <Input placeholder={t('poolPlaceholder')} />
            </Form.Item>
            <Form.Item name="location" label={t('location')} rules={[{ required: true }]}>
              <Select placeholder={t('locationPlaceholder')} showSearch optionFilterProp="label">
                {farms.map((f: any) => (
                  <Select.Option key={f.code} value={f.code} label={f.code}>
                    {f.code} ({f.name})
                  </Select.Option>
                ))}
              </Select>
            </Form.Item>
            <Form.Item name="badge" label={t('badge')}>
              <Input placeholder="e.g. HOT, NEW" />
            </Form.Item>
          </div>
        </Form>
      </Modal>
    </div>
  )
}
