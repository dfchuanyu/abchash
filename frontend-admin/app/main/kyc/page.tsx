'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Modal, Input, Select, Image,
} from 'antd'
import { CheckOutlined, CloseOutlined, EyeOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title } = Typography
const { TextArea, Search } = Input

const statusColors: Record<string, string> = {
  pending: 'processing',
  approved: 'success',
  rejected: 'error',
}

export default function KYCPage() {
  const t = useTranslations('kycPage')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [statusFilter, setStatusFilter] = useState('')
  const [search, setSearch] = useState('')
  const [keyword, setKeyword] = useState('')
  const [reviewModal, setReviewModal] = useState<{ id: number; action: 'approved' | 'rejected' } | null>(null)
  const [detailModal, setDetailModal] = useState<any | null>(null)
  const [remark, setRemark] = useState('')

  const statusTextMap: Record<string, string> = {
    pending: t('statusPending'),
    approved: t('statusApproved'),
    rejected: t('statusRejected'),
  }

  const { data, isLoading } = useQuery({
    queryKey: ['kyc', page, statusFilter, search],
    queryFn: async () => {
      const res = await adminApi.listKYC({
        page,
        page_size: 10,
        status: statusFilter || undefined,
        search: search || undefined,
      })
      return res.data
    },
  })

  const reviewMutation = useMutation({
    mutationFn: ({ id, status, remark }: { id: number; status: string; remark: string }) =>
      adminApi.reviewKYC(id, { status, remark }),
    onSuccess: () => {
      message.success(t('reviewSuccess'))
      queryClient.invalidateQueries({ queryKey: ['kyc'] })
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
      title: t('id'),
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: t('userId'),
      dataIndex: 'user_id',
      key: 'user_id',
      width: 90,
    },
    {
      title: t('username'),
      dataIndex: 'username',
      key: 'username',
      width: 140,
    },
    {
      title: t('email'),
      dataIndex: 'user_email',
      key: 'user_email',
      width: 200,
      ellipsis: true,
    },
    {
      title: t('fullName'),
      dataIndex: 'full_name',
      key: 'full_name',
      width: 160,
      ellipsis: true,
    },
    {
      title: t('country'),
      dataIndex: 'country',
      key: 'country',
      width: 120,
    },
    {
      title: t('idType'),
      dataIndex: 'id_type',
      key: 'id_type',
      width: 120,
    },
    {
      title: t('idNumber'),
      dataIndex: 'id_number',
      key: 'id_number',
      width: 180,
      ellipsis: true,
    },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 120,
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
      width: 220,
      render: (_: unknown, record: any) => {
        return (
          <Space>
            <Button
              size="small"
              icon={<EyeOutlined />}
              onClick={() => setDetailModal(record)}
            >
              {t('view')}
            </Button>
            {record.status === 'pending' && (
              <>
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
              </>
            )}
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

        <Space style={{ marginBottom: 16 }} wrap>
          <Select
            value={statusFilter || 'all'}
            style={{ width: 180 }}
            onChange={(value) => { setStatusFilter(value === 'all' ? '' : value); setPage(1) }}
            options={[
              { value: 'all', label: t('allStatus') },
              { value: 'pending', label: t('statusPending') },
              { value: 'approved', label: t('statusApproved') },
              { value: 'rejected', label: t('statusRejected') },
            ]}
          />
          <Search
            placeholder={t('searchPlaceholder')}
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onSearch={() => { setSearch(keyword.trim()); setPage(1) }}
            style={{ width: 240 }}
            allowClear
          />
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
          scroll={{ x: 1400 }}
        />
      </Card>

      <Modal
        title={detailModal ? t('detailTitle') : ''}
        open={!!detailModal}
        onCancel={() => setDetailModal(null)}
        footer={null}
        width={900}
      >
        {detailModal && (
          <div>
            <div style={{ marginBottom: 12 }}>
              <strong>{t('fullName')}:</strong> {detailModal.full_name || '-'}
            </div>
            <div style={{ marginBottom: 12 }}>
              <strong>{t('idType')}:</strong> {detailModal.id_type || '-'}
            </div>
            <div style={{ marginBottom: 12 }}>
              <strong>{t('idNumber')}:</strong> {detailModal.id_number || '-'}
            </div>
            <div style={{ marginBottom: 12 }}>
              <strong>{t('country')}:</strong> {detailModal.country || '-'}
            </div>
            {detailModal.address && (
              <div style={{ marginBottom: 12 }}>
                <strong>{t('address')}:</strong> {detailModal.address}
              </div>
            )}

            <Space size={16} wrap>
              <div>
                <div style={{ marginBottom: 6 }}>{t('idFront')}</div>
                <Image width={260} src={detailModal.id_front_url} />
              </div>
              {detailModal.id_back_url && (
                <div>
                  <div style={{ marginBottom: 6 }}>{t('idBack')}</div>
                  <Image width={260} src={detailModal.id_back_url} />
                </div>
              )}
              <div>
                <div style={{ marginBottom: 6 }}>{t('selfie')}</div>
                <Image width={260} src={detailModal.selfie_url} />
              </div>
            </Space>
          </div>
        )}
      </Modal>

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
