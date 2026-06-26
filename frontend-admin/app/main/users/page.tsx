'use client'

import { useState } from 'react'
import { Card, Table, Tag, Button, Space, Input, Typography, message, Modal, Form } from 'antd'
import { SearchOutlined, EditOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title } = Typography

const statusColors: Record<string, string> = {
  active: 'green',
  inactive: 'default',
  suspended: 'red',
}

export default function UsersPage() {
  const t = useTranslations('users')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [editModalOpen, setEditModalOpen] = useState(false)
  const [editingUser, setEditingUser] = useState<any>(null)
  const [form] = Form.useForm()

  // Must be inside component after useTranslations
  const statusText: Record<string, string> = {
    active: t('statusActive'),
    inactive: t('statusInactive'),
    suspended: t('statusSuspended'),
  }

  const { data, isLoading } = useQuery({
    queryKey: ['adminUsers', page],
    queryFn: async () => {
      const res = await adminApi.listUsers({ page, page_size: 10 })
      return res.data
    },
  })

  const updateStatusMutation = useMutation({
    mutationFn: ({ id, status }: { id: number; status: string }) =>
      adminApi.updateUserStatus(id, status),
    onSuccess: () => {
      message.success(t('statusUpdateSuccess'))
      queryClient.invalidateQueries({ queryKey: ['adminUsers'] })
    },
    onError: () => {
      message.error(t('updateFailed'))
    },
  })

  const updateUserMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: any }) =>
      adminApi.updateUser(id, data),
    onSuccess: () => {
      message.success(t('updateSuccess'))
      setEditModalOpen(false)
      queryClient.invalidateQueries({ queryKey: ['adminUsers'] })
    },
    onError: () => {
      message.error(t('updateFailed'))
    },
  })

  const handleEdit = (user: any) => {
    setEditingUser(user)
    form.setFieldsValue(user)
    setEditModalOpen(true)
  }

  const handleStatusChange = (id: number, status: string) => {
    Modal.confirm({
      title: t('confirmChangeStatus'),
      content: t('confirmChangeStatusContent', { status: statusText[status] }),
      onOk: () => updateStatusMutation.mutate({ id, status }),
    })
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: t('username'),
      dataIndex: 'username',
      key: 'username',
    },
    {
      title: t('email'),
      dataIndex: 'email',
      key: 'email',
    },
    {
      title: t('balance'),
      dataIndex: 'balance',
      key: 'balance',
      render: (balance: number) => `¥${balance?.toFixed(2) || '0.00'}`,
    },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={statusColors[status]}>{statusText[status] || status}</Tag>
      ),
    },
    {
      title: t('registrationTime'),
      dataIndex: 'created_at',
      key: 'created_at',
      render: (time: string) => dayjs(time).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: t('actions'),
      key: 'action',
      render: (record: any) => (
        <Space>
          <Button
            type="link"
            size="small"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            {tc('edit')}
          </Button>
          {record.status === 'active' ? (
            <Button
              type="link"
              size="small"
              danger
              onClick={() => handleStatusChange(record.id, 'suspended')}
            >
              {t('disable')}
            </Button>
          ) : (
            <Button
              type="link"
              size="small"
              onClick={() => handleStatusChange(record.id, 'active')}
            >
              {t('enable')}
            </Button>
          )}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Title level={4}>{t('title')}</Title>

      <Card>
        <Space style={{ marginBottom: 16 }}>
          <Input
            placeholder={t('searchPlaceholder')}
            prefix={<SearchOutlined />}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            style={{ width: 200 }}
          />
        </Space>

        <Table
          columns={columns}
          dataSource={data?.users || []}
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
        title={t('editUser')}
        open={editModalOpen}
        onCancel={() => {
          setEditModalOpen(false)
          form.resetFields()
        }}
        onOk={() => form.submit()}
        confirmLoading={updateUserMutation.isPending}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(values) =>
            updateUserMutation.mutate({ id: editingUser.id, data: values })
          }
        >
          <Form.Item name="username" label={t('username')}>
            <Input />
          </Form.Item>
          <Form.Item name="email" label={t('email')}>
            <Input />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
