'use client'

import { useState, useEffect, useRef } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Modal, Form, Input,
  InputNumber, Select, Popconfirm, Switch,
} from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined, StarOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import { farmApi } from '@/lib/farm-api'

const { Title } = Typography

const statusColors: Record<string, string> = {
  active: 'green',
  sold_out: 'red',
  offline: 'default',
  futures: 'blue',
}

export default function HostedMinersPage() {
  const t = useTranslations('hostedMiners')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({
    queryKey: ['hostedMiners'],
    queryFn: async () => {
      const res = await adminApi.listHostedMiners()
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

  const { data: farmsData } = useQuery({
    queryKey: ['farms', 'running'],
    queryFn: async () => {
      const res = await farmApi.listFarms({ status: 'running' })
      return (res.data as { data?: any[] })?.data ?? []
    },
  })

  // 自动计算日托管费用：hosting_fee × (power / 1000) × 24
  const hostingFee = Form.useWatch('hosting_fee', form)
  const selectedMinerId = Form.useWatch('miner_id', form)
  const lastAutoCalcRef = useRef<number>(0)

  // 提取选中矿机的功率，触发精确重算
  const selectedMinerPower = (() => {
    if (!selectedMinerId) return null
    const miner = (minersData?.miners || minersData || []).find((m: any) => m.id === selectedMinerId)
    return miner?.power_value || null
  })()

  useEffect(() => {
    if (hostingFee == null || hostingFee === '' || !selectedMinerPower) return
    const powerKW = selectedMinerPower / 1000
    const daily = Number(hostingFee) * powerKW * 24
    if (daily > 0 && Math.abs(daily - lastAutoCalcRef.current) > 0.00001) {
      lastAutoCalcRef.current = daily
      form.setFieldsValue({ hosting_daily: daily.toFixed(5) })
    }
  }, [hostingFee, selectedMinerPower, form])

  const saveMutation = useMutation({
    mutationFn: (values: any) =>
      editing
        ? adminApi.updateHostedMiner(editing.id, values)
        : adminApi.createHostedMiner(values),
    onSuccess: () => {
      message.success(editing ? t('updateSuccess') : t('createSuccess'))
      setModalOpen(false)
      form.resetFields()
      setEditing(null)
      queryClient.invalidateQueries({ queryKey: ['hostedMiners'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deleteHostedMiner(id),
    onSuccess: () => {
      message.success(t('deleteSuccess'))
      queryClient.invalidateQueries({ queryKey: ['hostedMiners'] })
    },
  })

  // 切换首页推荐状态（发送完整记录，避免 AllCols 更新导致字段丢失）
  const toggleFeaturedMutation = useMutation({
    mutationFn: ({ record, featured }: { record: any; featured: boolean }) =>
      adminApi.updateHostedMiner(record.id, { ...record, featured, miner: undefined }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['hostedMiners'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const parseNumeric = (v: string | number | undefined | null): number | undefined => {
    if (v === undefined || v === null) return undefined
    if (typeof v === 'number') return v
    // 从 "$0.0780/kWh" 这类格式化字符串中提取数字
    const match = String(v).match(/[\d.]+/)
    return match ? Number(match[0]) : undefined
  }

  const handleEdit = (record: any) => {
    setEditing(record)
    form.setFieldsValue({
      ...record,
      hosting_fee: parseNumeric(record.hosting_fee),
      hosting_daily: parseNumeric(record.hosting_daily),
      deposit: parseNumeric(record.deposit),
    })
    setModalOpen(true)
  }

  const handleAdd = () => {
    setEditing(null)
    form.resetFields()
    setModalOpen(true)
  }

  const list = data?.hosted_miners || data || []
  const minerOptions = (minersData?.miners || minersData || []).map((m: any) => ({
    label: m.name,
    value: m.id,
  }))
  const farmOptions = (farmsData || []).map((f: any) => ({
    label: f.name ? `${f.name} (${f.code})` : f.code,
    value: f.code,
  }))

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 70 },
    { title: t('minerName'), dataIndex: ['miner', 'name'], key: 'miner_name', render: (_: any, r: any) => r.miner?.name || r.miner_id },
    { title: t('price'), dataIndex: 'price', key: 'price', render: (v: number, r: any) => v ? `$${v} ${r.price_unit || ''}` : '-' },
    { title: t('hostingFee'), dataIndex: 'hosting_fee', key: 'hosting_fee', render: (v: any) => { const n = Number(v); return n ? `$${n.toFixed(4)}/kWh` : '-' } },
    { title: t('location'), dataIndex: 'location', key: 'location' },
    { title: t('available'), dataIndex: 'available_qty', key: 'available_qty' },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      render: (s: string) => <Tag color={statusColors[s] || 'default'}>{s}</Tag>,
    },
    {
      title: t('featured'),
      dataIndex: 'featured',
      key: 'featured',
      width: 100,
      render: (val: boolean, record: any) => (
        <Switch
          checked={val}
          checkedChildren={<StarOutlined />}
          onChange={(checked) => toggleFeaturedMutation.mutate({ record, featured: checked })}
          loading={toggleFeaturedMutation.isPending}
        />
      ),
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
        title={editing ? t('editHosted') : t('addHosted')}
        open={modalOpen}
        width={720}
        onCancel={() => { setModalOpen(false); form.resetFields(); setEditing(null) }}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
      >
        <Form 
          form={form} 
          layout="vertical" 
          onFinish={(values) => {
            const payload = {
              ...values,
              hosting_fee: values.hosting_fee !== undefined && values.hosting_fee !== null ? String(values.hosting_fee) : undefined,
              deposit: values.deposit !== undefined && values.deposit !== null ? String(values.deposit) : undefined,
            }
            saveMutation.mutate(payload)
          }}
        >
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px' }}>
            <Form.Item name="miner_id" label={t('minerProduct')} rules={[{ required: true }]}>
              <Select options={minerOptions} placeholder={t('selectMiner')} />
            </Form.Item>
            <Form.Item name="slug" label="Slug" rules={[{ required: true }]}>
              <Input />
            </Form.Item>
            <Form.Item name="price" label={t('price')}>
              <InputNumber style={{ width: '100%' }} prefix="$" addonAfter={t('unitPerMiner')} />
            </Form.Item>
            <Form.Item name="hosting_fee" label={t('hostingFee')}>
              <InputNumber style={{ width: '100%' }} prefix="$" addonAfter={t('unitPerKwh')} />
            </Form.Item>
            <Form.Item name="deposit" label={t('deposit')}>
              <InputNumber style={{ width: '100%' }} prefix="$" addonAfter={t('unitPerMiner')} />
            </Form.Item>
            <Form.Item name="location" label={t('location')}>
              <Select
                options={farmOptions}
                placeholder={t('selectFarm')}
                showSearch
                optionFilterProp="label"
                allowClear
              />
            </Form.Item>
            <Form.Item name="available_qty" label={t('available')}>
              <InputNumber style={{ width: '100%' }} min={0} />
            </Form.Item>
            <Form.Item name="batch_total" label={t('batchTotal')}>
              <InputNumber style={{ width: '100%' }} min={0} />
            </Form.Item>
            <Form.Item name="status" label={t('status')}>
              <Select>
                <Select.Option value="active">{t('statusActive')}</Select.Option>
                <Select.Option value="sold_out">{t('statusSoldOut')}</Select.Option>
                <Select.Option value="offline">{t('statusOffline')}</Select.Option>
                <Select.Option value="futures">{t('statusFutures')}</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item name="pool" label={t('pool')}>
              <Input />
            </Form.Item>
            <Form.Item name="featured" label={t('featured')} valuePropName="checked">
              <Switch checkedChildren={t('featuredOn')} unCheckedChildren={t('featuredOff')} />
            </Form.Item>
            <Form.Item name="featured_sort" label={t('featuredSort')}>
              <InputNumber style={{ width: '100%' }} min={0} placeholder={t('featuredSortHint')} />
            </Form.Item>
            <Form.Item name="badge" label={t('badge')}>
              <Input placeholder="e.g. HOT, FUTURES" />
            </Form.Item>
            <Form.Item name="hosting_daily" label={t('hostingDaily')} extra={t('hostingDailyHint')}>
              <InputNumber style={{ width: '100%' }} prefix="$" min={0} />
            </Form.Item>
            <Form.Item name="effective_date" label={t('effectiveDate')}>
              <Input placeholder={t('effectiveDate')} />
            </Form.Item>
            <Form.Item name="estimated_delivery" label={t('estimatedDelivery')}>
              <Input placeholder={t('estimatedDelivery')} />
            </Form.Item>
            <Form.Item name="sort_order" label={t('sortOrder')}>
              <InputNumber style={{ width: '100%' }} min={0} />
            </Form.Item>
          </div>
        </Form>
      </Modal>
    </div>
  )
}
