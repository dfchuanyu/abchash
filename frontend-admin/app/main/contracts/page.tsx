'use client'

import { useState } from 'react'
import { Card, Table, Tag, Select, Input, Button, Modal, message, Space, Descriptions } from 'antd'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'

const statusColors: Record<string, string> = {
  active: 'green',
  pending: 'orange',
  suspended: 'red',
  expired: 'default',
  terminated: 'default',
}

export default function ContractsPage() {
  const t = useTranslations('contracts')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [statusFilter, setStatusFilter] = useState<string>('')
  const [userIdFilter, setUserIdFilter] = useState<string>('')
  const [detailModal, setDetailModal] = useState<any>(null)
  const [statusModal, setStatusModal] = useState<any>(null)
  const [newStatus, setNewStatus] = useState('')

  const { data, isLoading } = useQuery({
    queryKey: ['admin-contracts', page, pageSize, statusFilter, userIdFilter],
    queryFn: async () => {
      const params: any = { page, page_size: pageSize }
      if (statusFilter) params.status = statusFilter
      if (userIdFilter) params.user_id = userIdFilter
      const res = await adminApi.listContracts(params)
      return res.data
    },
  })

  const updateStatusMutation = useMutation({
    mutationFn: ({ id, status }: { id: number; status: string }) =>
      adminApi.updateContractStatus(id, status),
    onSuccess: () => {
      message.success(t('statusUpdated'))
      queryClient.invalidateQueries({ queryKey: ['admin-contracts'] })
      setStatusModal(null)
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || 'Failed')
    },
  })

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 60,
    },
    {
      title: t('contractNo'),
      dataIndex: 'contract_no',
      width: 180,
    },
    {
      title: t('userId'),
      dataIndex: 'user_id',
      width: 80,
    },
    {
      title: t('minerName'),
      dataIndex: 'miner_name',
      width: 160,
    },
    {
      title: t('hashrate'),
      dataIndex: 'hashrate',
      width: 100,
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 100,
      render: (status: string) => (
        <Tag color={statusColors[status] || 'default'}>{status}</Tag>
      ),
    },
    {
      title: t('resourceNo'),
      dataIndex: 'resource_no',
      width: 140,
      render: (v: string) => v || '-',
    },
    {
      title: t('dailyFee'),
      dataIndex: 'daily_hosting_fee',
      width: 100,
      render: (v: number) => `$${v || 0}`,
    },
    {
      title: t('location'),
      dataIndex: 'location',
      width: 100,
      render: (v: string) => v || '-',
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      width: 160,
      render: (v: string) => v ? new Date(v).toLocaleString() : '-',
    },
    {
      title: t('actions'),
      width: 160,
      render: (_: any, record: any) => (
        <Space>
          <Button size="small" onClick={() => setDetailModal(record)}>{t('detail')}</Button>
          <Button size="small" type="primary" onClick={() => {
            setStatusModal(record)
            setNewStatus(record.status)
          }}>{t('changeStatus')}</Button>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>{t('title')}</h2>
        <Space>
          <Select
            allowClear
            placeholder={t('statusFilter')}
            style={{ width: 140 }}
            value={statusFilter || undefined}
            onChange={(v) => { setStatusFilter(v || ''); setPage(1) }}
            options={[
              { label: 'Active', value: 'active' },
              { label: 'Pending', value: 'pending' },
              { label: 'Suspended', value: 'suspended' },
              { label: 'Expired', value: 'expired' },
              { label: 'Terminated', value: 'terminated' },
            ]}
          />
          <Input
            placeholder={t('userIdFilter')}
            style={{ width: 120 }}
            value={userIdFilter}
            onChange={e => { setUserIdFilter(e.target.value); setPage(1) }}
          />
        </Space>
      </div>

      <Card>
        <Table
          columns={columns}
          dataSource={data?.data || []}
          rowKey="id"
          loading={isLoading}
          scroll={{ x: 1400 }}
          pagination={{
            current: page,
            pageSize,
            total: data?.total || 0,
            onChange: (p, ps) => { setPage(p); setPageSize(ps || 20) },
            showSizeChanger: true,
            showTotal: (total) => `${t('total')} ${total}`,
          }}
        />
      </Card>

      {/* Detail Modal */}
      <Modal
        open={!!detailModal}
        onCancel={() => setDetailModal(null)}
        footer={null}
        title={t('contractDetail')}
        width={600}
      >
        {detailModal && (
          <Descriptions column={2} bordered size="small">
            <Descriptions.Item label={t('contractNo')}>{detailModal.contract_no}</Descriptions.Item>
            <Descriptions.Item label={t('status')}>
              <Tag color={statusColors[detailModal.status]}>{detailModal.status}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label={t('userId')}>{detailModal.user_id}</Descriptions.Item>
            <Descriptions.Item label={t('minerName')}>{detailModal.miner_name}</Descriptions.Item>
            <Descriptions.Item label={t('hashrate')}>{detailModal.hashrate || '-'}</Descriptions.Item>
            <Descriptions.Item label={t('dailyFee')}>${detailModal.daily_hosting_fee}</Descriptions.Item>
            <Descriptions.Item label={t('resourceNo')}>{detailModal.resource_no || '-'}</Descriptions.Item>
            <Descriptions.Item label={t('location')}>{detailModal.location || '-'}</Descriptions.Item>
            <Descriptions.Item label={t('strategyId')}>{detailModal.strategy_id || '-'}</Descriptions.Item>
            <Descriptions.Item label={t('startDate')}>
              {detailModal.start_date ? new Date(detailModal.start_date).toLocaleString() : '-'}
            </Descriptions.Item>
          </Descriptions>
        )}
      </Modal>

      {/* Status Change Modal */}
      <Modal
        open={!!statusModal}
        onCancel={() => setStatusModal(null)}
        onOk={() => statusModal && updateStatusMutation.mutate({ id: statusModal.id, status: newStatus })}
        confirmLoading={updateStatusMutation.isPending}
        title={t('changeStatus')}
      >
        <p>{t('changeStatusHint')} <strong>{statusModal?.contract_no}</strong></p>
        <Select
          style={{ width: '100%' }}
          value={newStatus}
          onChange={setNewStatus}
          options={[
            { label: 'Active', value: 'active' },
            { label: 'Suspended', value: 'suspended' },
            { label: 'Terminated', value: 'terminated' },
            { label: 'Expired', value: 'expired' },
          ]}
        />
      </Modal>
    </div>
  )
}
