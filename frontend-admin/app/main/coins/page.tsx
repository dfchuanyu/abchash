'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message,
  Modal, Form, Input, InputNumber, Select,
} from 'antd'
import { EditOutlined, PlusOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title } = Typography

const statusColors: Record<string, string> = {
  active: 'green',
  inactive: 'default',
}

export default function CoinsPage() {
  const t = useTranslations('coins')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()

  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({
    queryKey: ['admin-coins'],
    queryFn: async () => {
      const res = await adminApi.listCoins()
      return res.data
    },
  })

  const createMutation = useMutation({
    mutationFn: (values: any) => adminApi.createCoin(values),
    onSuccess: () => {
      message.success(t('createSuccess'))
      closeModal()
      queryClient.invalidateQueries({ queryKey: ['admin-coins'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('createFailed'))
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: any }) =>
      adminApi.updateCoin(id, data),
    onSuccess: () => {
      message.success(t('updateSuccess'))
      closeModal()
      queryClient.invalidateQueries({ queryKey: ['admin-coins'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('updateFailed'))
    },
  })

  const closeModal = () => {
    setModalOpen(false)
    setEditing(null)
    form.resetFields()
  }

  const handleEdit = (record: any) => {
    setEditing(record)
    form.setFieldsValue({
      name: record.name,
      code: record.code,
      algorithm: record.algorithm,
      frequency: record.frequency,
      icon: record.icon,
      status: record.status,
      sort_order: record.sort_order,
    })
    setModalOpen(true)
  }

  const handleSubmit = (values: any) => {
    if (editing) {
      updateMutation.mutate({ id: editing.id, data: values })
    } else {
      createMutation.mutate(values)
    }
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 60 },
    { title: t('code'), dataIndex: 'code', key: 'code', width: 100 },
    { title: t('name'), dataIndex: 'name', key: 'name', width: 140 },
    { title: t('algorithm'), dataIndex: 'algorithm', key: 'algorithm', width: 120 },
    { title: t('frequency'), dataIndex: 'frequency', key: 'frequency', width: 100 },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 80,
      render: (status: string) => (
        <Tag color={statusColors[status]}>
          {status === 'active' ? t('statusActive') : t('statusInactive')}
        </Tag>
      ),
    },
    { title: t('sortOrder'), dataIndex: 'sort_order', key: 'sort_order', width: 80 },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 160,
      render: (time: string) => dayjs(time).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: t('actions'),
      key: 'action',
      width: 80,
      render: (record: any) => (
        <Button
          type="link"
          size="small"
          icon={<EditOutlined />}
          onClick={() => handleEdit(record)}
        >
          {tc('edit')}
        </Button>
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
            form.resetFields()
            form.setFieldsValue({ status: 'active', sort_order: 0 })
            setEditing(null)
            setModalOpen(true)
          }}
        >
          {t('addCoin')}
        </Button>
      </div>

      <Card>
        <Table
          columns={columns}
          dataSource={data?.data || []}
          rowKey="id"
          loading={isLoading}
          pagination={false}
        />
      </Card>

      <Modal
        title={editing ? t('editCoin') : t('addCoin')}
        open={modalOpen}
        onCancel={closeModal}
        onOk={() => form.submit()}
        confirmLoading={createMutation.isPending || updateMutation.isPending}
        destroyOnClose
      >
        <Form form={form} layout="vertical" onFinish={handleSubmit}>
          <Form.Item
            name="name"
            label={t('name')}
            rules={[{ required: true, message: t('nameRequired') }]}
          >
            <Input placeholder={t('namePlaceholder')} />
          </Form.Item>
          <Form.Item
            name="code"
            label={t('code')}
            rules={[{ required: true, message: t('codeRequired') }]}
          >
            <Input
              placeholder={t('codePlaceholder')}
              disabled={!!editing}
              style={{ textTransform: 'uppercase' }}
            />
          </Form.Item>
          <Form.Item name="algorithm" label={t('algorithm')}>
            <Input placeholder={t('algorithmPlaceholder')} />
          </Form.Item>
          <Form.Item name="frequency" label={t('frequency')}>
            <Input placeholder={t('frequencyPlaceholder')} />
          </Form.Item>
          <Form.Item name="icon" label={t('icon')}>
            <Input placeholder={t('iconPlaceholder')} />
          </Form.Item>
          <Form.Item name="status" label={t('status')}>
            <Select>
              <Select.Option value="active">{t('statusActive')}</Select.Option>
              <Select.Option value="inactive">{t('statusInactive')}</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item name="sort_order" label={t('sortOrder')}>
            <InputNumber min={0} placeholder={t('sortOrderPlaceholder')} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
