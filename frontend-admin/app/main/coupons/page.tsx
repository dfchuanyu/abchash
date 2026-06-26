'use client'

import { useState, useCallback, useRef } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Modal, Form, Input,
  InputNumber, Select, DatePicker, Popconfirm, Radio, Switch,
} from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined, SendOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'
import type { RadioChangeEvent } from 'antd'

const { Title } = Typography

const typeColors: Record<string, string> = {
  computing: 'blue',
  service: 'purple',
  electricity: 'orange',
  general: 'green',
}

const statusColors: Record<string, string> = {
  active: 'green',
  inactive: 'default',
}

export default function CouponsPage() {
  const t = useTranslations('couponsPage')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()

  const typeText: Record<string, string> = {
    computing: t('typeComputing'),
    service: t('typeService'),
    electricity: t('typeElectricity'),
    general: t('typeGeneral'),
  }

  const { data, isLoading } = useQuery({
    queryKey: ['coupons', page],
    queryFn: async () => {
      const res = await adminApi.listCoupons({ page, page_size: 10 })
      return res.data
    },
  })

  const saveMutation = useMutation({
    mutationFn: (values: any) => {
      const payload = {
        ...values,
        product_type: Array.isArray(values.product_type) ? values.product_type.join(',') : (values.product_type || ''),
        miner_ids: Array.isArray(values.miner_ids) && values.miner_ids.length > 0 ? JSON.stringify(values.miner_ids) : '',
        auto_issue: values.auto_issue === true ? true : false,
        start_date: values.start_date ? dayjs(values.start_date).toISOString() : values.start_date,
        end_date: values.end_date ? dayjs(values.end_date).toISOString() : values.end_date,
      }
      return editing
        ? adminApi.updateCoupon(editing.id, payload)
        : adminApi.createCoupon(payload)
    },
    onSuccess: () => {
      message.success(editing ? t('updateSuccess') : t('createSuccess'))
      setModalOpen(false)
      form.resetFields()
      setEditing(null)
      queryClient.invalidateQueries({ queryKey: ['coupons'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deleteCoupon(id),
    onSuccess: () => {
      message.success(t('deleteSuccess'))
      queryClient.invalidateQueries({ queryKey: ['coupons'] })
    },
  })

  // === Issue coupon logic ===
  const [issueModalOpen, setIssueModalOpen] = useState(false)
  const [issuingCoupon, setIssuingCoupon] = useState<any>(null)
  const [issueMode, setIssueMode] = useState<'users' | 'all'>('users')
  const [selectedUserIds, setSelectedUserIds] = useState<number[]>([])
  const [userOptions, setUserOptions] = useState<{ label: string; value: number }[]>([])
  const [userSearchLoading, setUserSearchLoading] = useState(false)
  const searchTimer = useRef<ReturnType<typeof setTimeout>>()
  const [minerOptions, setMinerOptions] = useState<{ label: string; value: number }[]>([])
  const [minerOptionsLoading, setMinerOptionsLoading] = useState(false)
  const minerTimer = useRef<ReturnType<typeof setTimeout>>()

  const handleIssue = (record: any) => {
    setIssuingCoupon(record)
    setIssueMode('users')
    setSelectedUserIds([])
    setUserOptions([])
    setIssueModalOpen(true)
  }

  const handleUserSearch = useCallback((search: string) => {
    if (searchTimer.current) clearTimeout(searchTimer.current)
    if (!search || search.length < 1) {
      setUserOptions([])
      return
    }
    searchTimer.current = setTimeout(async () => {
      setUserSearchLoading(true)
      try {
        const res = await adminApi.listUsers({ search, page_size: 20 })
        const users = res.data?.users || []
        setUserOptions(users.map((u: any) => ({
          label: `${u.email} (${u.username || 'ID:' + u.id})`,
          value: u.id,
        })))
      } catch { /* ignore */ }
      setUserSearchLoading(false)
    }, 300)
  }, [])

  const handleMinerSearch = useCallback((search: string) => {
    if (minerTimer.current) clearTimeout(minerTimer.current)
    minerTimer.current = setTimeout(async () => {
      setMinerOptionsLoading(true)
      try {
        const res = await adminApi.listMiners({ search, page_size: 50 })
        const miners = res.data?.miners || res.data?.data || []
        setMinerOptions(miners.map((m: any) => ({
          label: `${m.name} (${m.hashrate || '-'})`,
          value: m.id,
        })))
      } catch { /* ignore */ }
      setMinerOptionsLoading(false)
    }, 300)
  }, [])

  const issueMutation = useMutation({
    mutationFn: () => {
      if (!issuingCoupon) return Promise.reject()
      if (issueMode === 'all') {
        return adminApi.issueCoupon(issuingCoupon.id, { all_users: true })
      }
      return adminApi.issueCoupon(issuingCoupon.id, { user_ids: selectedUserIds })
    },
    onSuccess: (res) => {
      const { issued, total } = res.data
      message.success(t('issuedCount', { issued, total }))
      setIssueModalOpen(false)
      queryClient.invalidateQueries({ queryKey: ['coupons'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const handleEdit = (record: any) => {
    setEditing(record)
    // Parse miner_ids JSON for the multi-select
    let minerIds: number[] = []
    if (record.miner_ids) {
      try { minerIds = JSON.parse(record.miner_ids) } catch { /* ignore */ }
    }
    // Load miner options for pre-selected IDs
    if (minerIds.length > 0) {
      adminApi.listMiners({ page_size: 100 }).then(res => {
        const miners = res.data?.miners || res.data?.data || []
        setMinerOptions(miners.map((m: any) => ({
          label: `${m.name} (${m.hashrate || '-'})`,
          value: m.id,
        })))
      }).catch(() => {})
    }
    form.setFieldsValue({
      ...record,
      product_type: record.product_type ? record.product_type.split(',').filter(Boolean) : [],
      miner_ids: minerIds,
      auto_issue: record.auto_issue === true || record.auto_issue === 1,
      start_date: record.start_date ? dayjs(record.start_date) : undefined,
      end_date: record.end_date ? dayjs(record.end_date) : undefined,
    })
    setModalOpen(true)
  }

  const handleAdd = () => {
    setEditing(null)
    form.resetFields()
    setModalOpen(true)
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 70 },
    { title: t('name'), dataIndex: 'name', key: 'name' },
    { title: t('code'), dataIndex: 'code', key: 'code' },
    {
      title: t('type'),
      dataIndex: 'type',
      key: 'type',
      render: (v: string) => <Tag color={typeColors[v] || 'default'}>{typeText[v] || v}</Tag>,
    },
    {
      title: t('amount'),
      dataIndex: 'amount',
      key: 'amount',
      render: (v: number) => `$${(v || 0).toFixed(2)}`,
    },
    {
      title: t('minSpend'),
      dataIndex: 'min_spend',
      key: 'min_spend',
      render: (v: number) => v ? `$${v.toFixed(2)}` : '-',
    },
    {
      title: t('scope'),
      dataIndex: 'scope',
      key: 'scope',
      ellipsis: true,
      render: (v: string) => v || '-',
    },
    {
      title: t('productType'),
      dataIndex: 'product_type',
      key: 'product_type',
      render: (v: string) => {
        if (v === 'hosted') return <Tag color="cyan">{t('productTypeHosted')}</Tag>
        if (v === 'direct') return <Tag color="orange">{t('productTypeDirect')}</Tag>
        return <Tag>{t('productTypeAll')}</Tag>
      },
    },
    {
      title: t('usage'),
      key: 'usage',
      render: (_: any, r: any) => `${r.claimed_count || 0}/${r.total_count || '∞'}`,
    },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      render: (s: string) => <Tag color={statusColors[s] || 'default'}>{s === 'active' ? t('statusActive') : t('statusInactive')}</Tag>,
    },
    {
      title: t('endDate'),
      dataIndex: 'end_date',
      key: 'end_date',
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD') : '-',
    },
    {
      title: t('actions'),
      key: 'action',
      width: 240,
      render: (record: any) => (
        <Space>
          <Button type="link" size="small" icon={<SendOutlined />} onClick={() => handleIssue(record)}>{t('issueCoupon')}</Button>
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
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>{t('addCoupon')}</Button>
      </div>

      <Card>
        <Table
          columns={columns}
          dataSource={data?.data || []}
          rowKey="id"
          loading={isLoading}
          pagination={{
            current: page,
            pageSize: 10,
            total: data?.total || 0,
            onChange: setPage,
            showTotal: (total) => tc('total', { count: total }),
          }}
        />
      </Card>

      <Modal
        title={editing ? t('editCoupon') : t('addCoupon')}
        open={modalOpen}
        width={640}
        onCancel={() => { setModalOpen(false); form.resetFields(); setEditing(null) }}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
      >
        <Form form={form} layout="vertical" onFinish={(values) => saveMutation.mutate(values)}>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px' }}>
            <Form.Item name="name" label={t('name')} rules={[{ required: true }]}>
              <Input placeholder={t('namePlaceholder')} />
            </Form.Item>
            <Form.Item name="code" label={t('code')} rules={[{ required: true }]}>
              <Input placeholder={t('codePlaceholder')} />
            </Form.Item>
            <Form.Item name="type" label={t('type')} rules={[{ required: true }]}>
              <Select>
                <Select.Option value="computing">{t('typeComputing')}</Select.Option>
                <Select.Option value="service">{t('typeService')}</Select.Option>
                <Select.Option value="electricity">{t('typeElectricity')}</Select.Option>
                <Select.Option value="general">{t('typeGeneral')}</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item name="amount" label={t('amount')} rules={[{ required: true }]}>
              <InputNumber style={{ width: '100%' }} prefix="$" min={0} />
            </Form.Item>
            <Form.Item name="min_spend" label={t('minSpend')}>
              <InputNumber style={{ width: '100%' }} prefix="$" min={0} />
            </Form.Item>
            <Form.Item name="scope" label={t('scope')}>
              <Input placeholder={t('scopePlaceholder')} />
            </Form.Item>
            <Form.Item name="product_type" label={t('productType')}>
              <Select mode="multiple" allowClear placeholder={t('productTypeAll')}>
                <Select.Option value="hosted">{t('productTypeHosted')}</Select.Option>
                <Select.Option value="direct">{t('productTypeDirect')}</Select.Option>
                <Select.Option value="rental">{t('productTypeRental')}</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item name="miner_ids" label={t('minerIds')}>
              <Select mode="multiple" allowClear placeholder={t('minerIdsPlaceholder')}
                options={minerOptions}
                loading={minerOptionsLoading}
                onSearch={handleMinerSearch}
                filterOption={false}
                showSearch
              />
            </Form.Item>
            <Form.Item name="issue_rule" label={t('issueRule')}>
              <Select allowClear placeholder={t('issueRulePlaceholder')}>
                <Select.Option value="">{t('issueRuleNone')}</Select.Option>
                <Select.Option value="new_user">{t('issueRuleNewUser')}</Select.Option>
                <Select.Option value="first_order">{t('issueRuleFirstOrder')}</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item name="issue_value" label={t('issueValue')}>
              <InputNumber style={{ width: '100%' }} min={0} placeholder={t('issueValuePlaceholder')} />
            </Form.Item>
            <Form.Item name="auto_issue" label={t('autoIssue')} valuePropName="checked">
              <Switch />
            </Form.Item>
            <Form.Item name="total_count" label={t('totalCount')}>
              <InputNumber style={{ width: '100%' }} min={1} />
            </Form.Item>
            <Form.Item name="per_user_limit" label={t('perUserLimit')}>
              <InputNumber style={{ width: '100%' }} min={1} />
            </Form.Item>
            <Form.Item name="status" label={t('status')}>
              <Select>
                <Select.Option value="active">{t('statusActive')}</Select.Option>
                <Select.Option value="inactive">{t('statusInactive')}</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item name="start_date" label={t('startDate')}>
              <DatePicker style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="end_date" label={t('endDate')}>
              <DatePicker style={{ width: '100%' }} />
            </Form.Item>
          </div>
        </Form>
      </Modal>

      <Modal
        title={t('issueTitle')}
        open={issueModalOpen}
        width={520}
        onCancel={() => setIssueModalOpen(false)}
        onOk={() => issueMutation.mutate()}
        confirmLoading={issueMutation.isPending}
        okButtonProps={{ disabled: issueMode === 'users' && selectedUserIds.length === 0 }}
      >
        {issuingCoupon && (
          <div style={{ marginBottom: 16 }}>
            <Tag color={typeColors[issuingCoupon.type] || 'default'}>{typeText[issuingCoupon.type] || issuingCoupon.type}</Tag>
            <strong>{issuingCoupon.name}</strong>
            <span style={{ marginLeft: 8 }}>${issuingCoupon.amount}</span>
          </div>
        )}
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>{t('issueTarget')}</div>
          <Radio.Group value={issueMode} onChange={(e: RadioChangeEvent) => setIssueMode(e.target.value)}>
            <Radio.Button value="users">{t('issueToUsers')}</Radio.Button>
            <Radio.Button value="all">{t('issueToAll')}</Radio.Button>
          </Radio.Group>
        </div>
        {issueMode === 'users' && (
          <Select
            mode="multiple"
            style={{ width: '100%' }}
            placeholder={t('selectUsers')}
            value={selectedUserIds}
            onChange={setSelectedUserIds}
            onSearch={handleUserSearch}
            options={userOptions}
            loading={userSearchLoading}
            filterOption={false}
            showSearch
          />
        )}
      </Modal>
    </div>
  )
}
