'use client'

import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Table, Card, Tag, Space, Input, Button, Modal, Form, InputNumber, message, Typography, Tabs,
} from 'antd'
import { SearchOutlined, PlusOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { adminApi } from '@/lib/api'

const { Text } = Typography

type TypeFilter = 'all' | 'deposit' | 'payment' | 'electricity' | 'refund'

const TYPE_TABS: TypeFilter[] = ['all', 'deposit', 'payment', 'electricity', 'refund']

const typeColorMap: Record<string, string> = {
  deposit: 'green',
  withdraw: 'orange',
  payment: 'red',
  electricity: 'gold',
  refund: 'blue',
}

const statusColorMap: Record<string, string> = {
  completed: 'green',
  pending: 'orange',
  failed: 'red',
}

export default function WalletTransactionsPage() {
  const t = useTranslations('transactionsPage')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [userIdFilter, setUserIdFilter] = useState('')
  const [typeFilter, setTypeFilter] = useState<TypeFilter>('all')
  const [adjustModalOpen, setAdjustModalOpen] = useState(false)
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({
    queryKey: ['admin-wallet-transactions', page, pageSize, userIdFilter, typeFilter],
    queryFn: () => adminApi.listWalletTransactions({
      page, page_size: pageSize,
      ...(userIdFilter ? { user_id: userIdFilter } : {}),
      ...(typeFilter !== 'all' ? { type: typeFilter } : {}),
    }),
  })

  const adjustMutation = useMutation({
    mutationFn: (values: { user_id: number; amount: number; reason: string }) =>
      adminApi.adjustBalance(values),
    onSuccess: () => {
      message.success(t('adjustSuccess'))
      setAdjustModalOpen(false)
      form.resetFields()
      queryClient.invalidateQueries({ queryKey: ['admin-wallet-transactions'] })
    },
    onError: (err: any) => {
      message.error(err?.response?.data?.error || t('adjustFailed'))
    },
  })

  const transactions = data?.data?.data || []
  const total = data?.data?.total || 0

  const tType = (ty: string) => {
    try { return t(`type_${ty}` as any) } catch { return ty }
  }
  const tStatus = (s: string) => {
    try { return t(`status_${s}` as any) } catch { return s }
  }

  const columns = [
    {
      title: t('time'), dataIndex: 'created_at', key: 'created_at', width: 170,
      render: (v: string) => v ? new Date(v).toLocaleString('zh-CN', { hour12: false }) : '-',
    },
    { title: t('userId'), dataIndex: 'user_id', key: 'user_id', width: 80 },
    {
      title: t('type'), dataIndex: 'type', key: 'type', width: 90,
      render: (ty: string) => (
        <Tag color={typeColorMap[ty] || 'default'}>{tType(ty)}</Tag>
      ),
    },
    {
      title: t('amount'), dataIndex: 'amount', key: 'amount', width: 140,
      render: (v: number) => (
        <Text strong style={{ color: v >= 0 ? '#52c41a' : '#ff4d4f' }}>
          {v >= 0 ? '+' : ''}{Number(v).toFixed(2)} USD
        </Text>
      ),
    },
    {
      title: t('balanceBefore'), dataIndex: 'balance_before', key: 'balance_before', width: 120,
      render: (v: number) => `$${Number(v).toFixed(2)}`,
    },
    {
      title: t('balanceAfter'), dataIndex: 'balance_after', key: 'balance_after', width: 120,
      render: (v: number) => `$${Number(v).toFixed(2)}`,
    },
    { title: t('description'), dataIndex: 'description', key: 'description', ellipsis: true },
    { title: t('referenceId'), dataIndex: 'reference_id', key: 'reference_id', width: 120, ellipsis: true },
    {
      title: t('status'), dataIndex: 'status', key: 'status', width: 90,
      render: (s: string) => (
        <Tag color={statusColorMap[s] || 'default'}>{tStatus(s)}</Tag>
      ),
    },
  ]

  return (
    <Card
      title={t('title')}
      extra={
        <Space>
          <Input
            placeholder={t('filterUserId')}
            prefix={<SearchOutlined />}
            value={userIdFilter}
            onChange={(e) => { setUserIdFilter(e.target.value); setPage(1) }}
            style={{ width: 160 }}
            allowClear
          />
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => setAdjustModalOpen(true)}
          >
            {t('adjustBalance')}
          </Button>
        </Space>
      }
    >
      <Tabs
        activeKey={typeFilter}
        onChange={(k) => { setTypeFilter(k as TypeFilter); setPage(1) }}
        items={TYPE_TABS.map((ty) => ({ key: ty, label: t(`tab_${ty}`) }))}
      />

      <Table
        columns={columns}
        dataSource={transactions}
        rowKey="id"
        loading={isLoading}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          showTotal: (n) => t('totalCount', { count: n }),
          onChange: (p, ps) => { setPage(p); setPageSize(ps) },
        }}
        scroll={{ x: 1300 }}
        size="small"
      />

      <Modal
        title={t('adjustModalTitle')}
        open={adjustModalOpen}
        onCancel={() => { setAdjustModalOpen(false); form.resetFields() }}
        onOk={() => form.submit()}
        confirmLoading={adjustMutation.isPending}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(values) => adjustMutation.mutate(values)}
        >
          <Form.Item
            name="user_id"
            label={t('userId')}
            rules={[{ required: true, message: t('userIdRequired') }]}
          >
            <InputNumber style={{ width: '100%' }} min={1} placeholder={t('userIdRequired')} />
          </Form.Item>
          <Form.Item
            name="amount"
            label={t('adjustAmount')}
            rules={[{ required: true, message: t('adjustAmountRequired') }]}
            extra={t('adjustAmountHint')}
          >
            <InputNumber
              style={{ width: '100%' }}
              step={10}
              placeholder={t('adjustAmountHint')}
              addonAfter="USD"
            />
          </Form.Item>
          <Form.Item
            name="reason"
            label={t('adjustReason')}
            rules={[{ required: true, message: t('adjustReasonRequired') }]}
          >
            <Input.TextArea rows={2} placeholder={t('adjustReasonPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  )
}
