'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Input, Typography, message,
  Modal, Form, Popconfirm, Tooltip,
} from 'antd'
import {
  SearchOutlined, EditOutlined, PlusOutlined,
  DeleteOutlined, LockOutlined, ExclamationCircleOutlined,
} from '@ant-design/icons'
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

export default function AdminsPage() {
  const t = useTranslations('admins')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')

  // Create modal
  const [createModalOpen, setCreateModalOpen] = useState(false)
  const [createForm] = Form.useForm()

  // Edit modal
  const [editModalOpen, setEditModalOpen] = useState(false)
  const [editingAdmin, setEditingAdmin] = useState<any>(null)
  const [editForm] = Form.useForm()

  // Reset password modal
  const [passwordModalOpen, setPasswordModalOpen] = useState(false)
  const [passwordAdmin, setPasswordAdmin] = useState<any>(null)
  const [passwordForm] = Form.useForm()

  const statusText: Record<string, string> = {
    active: t('statusActive'),
    inactive: t('statusInactive'),
    suspended: t('statusSuspended'),
  }

  const { data, isLoading } = useQuery({
    queryKey: ['admins', page],
    queryFn: async () => {
      const res = await adminApi.listAdmins({ page, page_size: 10 })
      return res.data
    },
  })

  const createMutation = useMutation({
    mutationFn: (data: { email: string; username: string; password: string }) =>
      adminApi.createAdmin(data),
    onSuccess: () => {
      message.success(t('createSuccess'))
      setCreateModalOpen(false)
      createForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['admins'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('createFailed'))
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: any }) =>
      adminApi.updateAdmin(id, data),
    onSuccess: () => {
      message.success(t('updateSuccess'))
      setEditModalOpen(false)
      editForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['admins'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('updateFailed'))
    },
  })

  const statusMutation = useMutation({
    mutationFn: ({ id, status }: { id: number; status: string }) =>
      adminApi.updateAdminStatus(id, status),
    onSuccess: () => {
      message.success(t('statusUpdateSuccess'))
      queryClient.invalidateQueries({ queryKey: ['admins'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('updateFailed'))
    },
  })

  const passwordMutation = useMutation({
    mutationFn: ({ id, password }: { id: number; password: string }) =>
      adminApi.resetAdminPassword(id, password),
    onSuccess: () => {
      message.success(t('passwordResetSuccess'))
      setPasswordModalOpen(false)
      passwordForm.resetFields()
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('passwordResetFailed'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deleteAdmin(id),
    onSuccess: () => {
      message.success(t('deleteSuccess'))
      queryClient.invalidateQueries({ queryKey: ['admins'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('deleteFailed'))
    },
  })

  const handleEdit = (admin: any) => {
    setEditingAdmin(admin)
    editForm.setFieldsValue({
      username: admin.username,
      email: admin.email,
    })
    setEditModalOpen(true)
  }

  const handleResetPassword = (admin: any) => {
    setPasswordAdmin(admin)
    passwordForm.resetFields()
    setPasswordModalOpen(true)
  }

  const handleStatusChange = (id: number, status: string) => {
    Modal.confirm({
      title: t('confirmChangeStatus'),
      icon: <ExclamationCircleOutlined />,
      content: t('confirmChangeStatusContent', { status: statusText[status] }),
      onOk: () => statusMutation.mutate({ id, status }),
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
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => (
        <Tag color={statusColors[status]}>{statusText[status] || status}</Tag>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 170,
      render: (time: string) => dayjs(time).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: t('actions'),
      key: 'action',
      width: 280,
      render: (record: any) => (
        <Space size={4}>
          <Tooltip title={tc('edit')}>
            <Button
              type="link"
              size="small"
              icon={<EditOutlined />}
              onClick={() => handleEdit(record)}
            >
              {tc('edit')}
            </Button>
          </Tooltip>
          <Tooltip title={t('resetPassword')}>
            <Button
              type="link"
              size="small"
              icon={<LockOutlined />}
              onClick={() => handleResetPassword(record)}
            >
              {t('resetPassword')}
            </Button>
          </Tooltip>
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
          <Popconfirm
            title={t('confirmDelete')}
            description={t('confirmDeleteContent')}
            onConfirm={() => deleteMutation.mutate(record.id)}
            okText={tc('confirm')}
            cancelText={tc('cancel')}
          >
            <Button
              type="link"
              size="small"
              danger
              icon={<DeleteOutlined />}
            >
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
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={() => {
            createForm.resetFields()
            setCreateModalOpen(true)
          }}
        >
          {t('addAdmin')}
        </Button>
      </div>

      <Card>
        <Space style={{ marginBottom: 16 }}>
          <Input
            placeholder={t('searchPlaceholder')}
            prefix={<SearchOutlined />}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            style={{ width: 240 }}
          />
        </Space>

        <Table
          columns={columns}
          dataSource={data?.admins || []}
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

      {/* Create Admin Modal */}
      <Modal
        title={t('addAdmin')}
        open={createModalOpen}
        onCancel={() => {
          setCreateModalOpen(false)
          createForm.resetFields()
        }}
        onOk={() => createForm.submit()}
        confirmLoading={createMutation.isPending}
      >
        <Form
          form={createForm}
          layout="vertical"
          onFinish={(values) => createMutation.mutate(values)}
        >
          <Form.Item
            name="username"
            label={t('username')}
            rules={[{ required: true, message: t('usernameRequired') }]}
          >
            <Input placeholder={t('usernamePlaceholder')} />
          </Form.Item>
          <Form.Item
            name="email"
            label={t('email')}
            rules={[
              { required: true, message: t('emailRequired') },
              { type: 'email', message: t('emailInvalid') },
            ]}
          >
            <Input placeholder={t('emailPlaceholder')} />
          </Form.Item>
          <Form.Item
            name="password"
            label={t('password')}
            rules={[
              { required: true, message: t('passwordRequired') },
              { min: 8, message: t('passwordMin') },
              { max: 20, message: t('passwordMax') },
            ]}
          >
            <Input.Password placeholder={t('passwordPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>

      {/* Edit Admin Modal */}
      <Modal
        title={t('editAdmin')}
        open={editModalOpen}
        onCancel={() => {
          setEditModalOpen(false)
          editForm.resetFields()
        }}
        onOk={() => editForm.submit()}
        confirmLoading={updateMutation.isPending}
      >
        <Form
          form={editForm}
          layout="vertical"
          onFinish={(values) =>
            updateMutation.mutate({ id: editingAdmin.id, data: values })
          }
        >
          <Form.Item
            name="username"
            label={t('username')}
            rules={[{ required: true, message: t('usernameRequired') }]}
          >
            <Input />
          </Form.Item>
          <Form.Item
            name="email"
            label={t('email')}
            rules={[
              { required: true, message: t('emailRequired') },
              { type: 'email', message: t('emailInvalid') },
            ]}
          >
            <Input />
          </Form.Item>
        </Form>
      </Modal>

      {/* Reset Password Modal */}
      <Modal
        title={`${t('resetPassword')} - ${passwordAdmin?.username || ''}`}
        open={passwordModalOpen}
        onCancel={() => {
          setPasswordModalOpen(false)
          passwordForm.resetFields()
        }}
        onOk={() => passwordForm.submit()}
        confirmLoading={passwordMutation.isPending}
      >
        <Form
          form={passwordForm}
          layout="vertical"
          onFinish={(values) =>
            passwordMutation.mutate({ id: passwordAdmin.id, password: values.newPassword })
          }
        >
          <Form.Item
            name="newPassword"
            label={t('newPassword')}
            rules={[
              { required: true, message: t('passwordRequired') },
              { min: 8, message: t('passwordMin') },
              { max: 20, message: t('passwordMax') },
            ]}
          >
            <Input.Password placeholder={t('newPasswordPlaceholder')} />
          </Form.Item>
          <Form.Item
            name="confirmPassword"
            label={t('confirmPassword')}
            dependencies={['newPassword']}
            rules={[
              { required: true, message: t('confirmPasswordRequired') },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('newPassword') === value) {
                    return Promise.resolve()
                  }
                  return Promise.reject(new Error(t('passwordMismatch')))
                },
              }),
            ]}
          >
            <Input.Password placeholder={t('confirmPasswordPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
