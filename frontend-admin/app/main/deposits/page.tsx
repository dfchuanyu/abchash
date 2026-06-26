'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Modal, Input,
} from 'antd'
import { CheckOutlined, CloseOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title } = Typography
const { TextArea } = Input

const statusColors: Record<string, string> = {
  pending: 'processing',
  approved: 'success',
  rejected: 'error',
  completed: 'success',
}

export default function DepositsPage() {
  const t = useTranslations('depositsPage')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [statusFilter, setStatusFilter] = useState('')
  const [reviewModal, setReviewModal] = useState<{ id: number; action: 'approved' | 'rejected' } | null>(null)
  const [remark, setRemark] = useState('')

  const statusTextMap: Record<string, string> = {
    pending: t('statusPending'),
    approved: t('statusApproved'),
    rejected: t('statusRejected'),
    completed: t('statusCompleted'),
  }

  const { data, isLoading } = useQuery({
    queryKey: ['deposit-refunds', page, statusFilter],
    queryFn: async () => {
      const res = await adminApi.listDepositRefunds({
        page,
        page_size: 10,
        status: statusFilter || undefined,
      })
      return res.data
    },
  })

  const reviewMutation = useMutation({
    mutationFn: ({ id, status, remark }: { id: number; status: string; remark: string }) =>
      adminApi.reviewDepositRefund(id, { status, remark }),
    onSuccess: () => {
      message.success(t('reviewSuccess'))
      queryClient.invalidateQueries({ queryKey: ['deposit-refunds'] })
      setReviewModal(null)
      setRemark('')
    },
    onError: (err: any) => {
      message.error(err?.response?.data?.error || 'Error')
    },
  })

  const handleReview = () => {
    if (!reviewModal) return
    reviewMutation.mutate({
      id: reviewModal.id,
      status: reviewModal.action,
      remark,
    })
  }

  const columns = [
    {
      title: t('requestNo'),
      dataIndex: 'request_no',
      key: 'request_no',
      width: 180,
    },
    {
      title: t('userId'),
      dataIndex: 'user_id',
      key: 'user_id',
      width: 80,
    },
    {
      title: t('amount'),
      dataIndex: 'amount',
      key: 'amount',
      width: 120,
      render: (v: number) => `$${v.toLocaleString()}`,
    },
    {
      title: t('chain'),
      dataIndex: 'chain',
      key: 'chain',
      width: 100,
    },
    {
      title: t('address'),
      dataIndex: 'wallet_address',
      key: 'wallet_address',
      width: 200,
      ellipsis: true,
    },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => (
        <Tag color={statusColors[status] || 'default'}>
          {statusTextMap[status] || status}
        </Tag>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: t('actions'),
      key: 'actions',
      width: 160,
      render: (_: unknown, record: any) => {
        if (record.status !== 'pending') return '-'
        return (
          <Space>
            <Button
              type="primary"
              size="small"
              icon={<CheckOutlined />}
              onClick={() => setReviewModal({ id: record.id, action: 'approved' })}
            >
              {t('approve')}
            </Button>
            <Button
              danger
              size="small"
              icon={<CloseOutlined />}
              onClick={() => setReviewModal({ id: record.id, action: 'rejected' })}
            >
              {t('reject')}
            </Button>
          </Space>
        )
      },
    },
  ]

  return (
    <>
      <Card>
        <Space style={{ marginBottom: 16, justifyContent: 'space-between', width: '100%' }}>
          <Title level={4} style={{ margin: 0 }}>{t('title')}</Title>
        </Space>

        <Table
          columns={columns}
          dataSource={data?.data || []}
          loading={isLoading}
          rowKey="id"
          pagination={{
            current: page,
            pageSize: 10,
            total: data?.total || 0,
            onChange: (p) => setPage(p),
            showSizeChanger: false,
          }}
          scroll={{ x: 1100 }}
        />
      </Card>

      <Modal
        title={reviewModal?.action === 'approved' ? t('confirmApprove') : t('confirmReject')}
        open={!!reviewModal}
        onOk={handleReview}
        onCancel={() => { setReviewModal(null); setRemark('') }}
        confirmLoading={reviewMutation.isPending}
      >
        <div style={{ marginTop: 16 }}>
          <div style={{ marginBottom: 8 }}>{t('remark')}</div>
          <TextArea
            rows={3}
            value={remark}
            onChange={(e) => setRemark(e.target.value)}
          />
        </div>
      </Modal>
    </>
  )
}
