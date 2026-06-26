'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message,
  Modal, Form, Input, InputNumber, Select, Popconfirm,
} from 'antd'
import { EditOutlined, PlusOutlined, DeleteOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title } = Typography

const statusColors: Record<string, string> = {
  active: 'green',
  inactive: 'default',
}

export default function PoolsPage() {
  const t = useTranslations('pools')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()

  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()
  const [filterCoin, setFilterCoin] = useState<string>('')

  const { data: coinsData } = useQuery({
    queryKey: ['admin-coins'],
    queryFn: async () => {
      const res = await adminApi.listCoins()
      return res.data
    },
  })

  const coins: any[] = coinsData?.data || []

  const { data, isLoading } = useQuery({
    queryKey: ['admin-pools', filterCoin],
    queryFn: async () => {
      const params: any = {}
      if (filterCoin) params.coin_code = filterCoin
      const res = await adminApi.listPools(params)
      return res.data
    },
  })

  const createMutation = useMutation({
    mutationFn: (values: any) => adminApi.createPool(values),
    onSuccess: () => {
      message.success(t('createSuccess'))
      closeModal()
      queryClient.invalidateQueries({ queryKey: ['admin-pools'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('createFailed'))
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: any }) =>
      adminApi.updatePool(id, data),
    onSuccess: () => {
      message.success(t('updateSuccess'))
      closeModal()
      queryClient.invalidateQueries({ queryKey: ['admin-pools'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('updateFailed'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deletePool(id),
    onSuccess: () => {
      message.success(t('deleteSuccess'))
      queryClient.invalidateQueries({ queryKey: ['admin-pools'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || t('deleteFailed'))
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
      url: record.url,
      coin_code: record.coin_code,
      region: record.region,
      website: record.website,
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
    { title: t('name'), dataIndex: 'name', key: 'name', width: 130 },
    {
      title: t('coinCode'),
      dataIndex: 'coin_code',
      key: 'coin_code',
      width: 90,
      render: (code: string) => <Tag color="blue">{code}</Tag>,
    },
    {
      title: t('url'),
      dataIndex: 'url',
      key: 'url',
      ellipsis: true,
    },
    { title: t('region'), dataIndex: 'region', key: 'region', width: 90 },
    {
      title: t('website'),
      dataIndex: 'website',
      key: 'website',
      width: 160,
      ellipsis: true,
      render: (url: string) =>
        url ? (
          <a href={url} target="_blank" rel="noopener noreferrer">{url}</a>
        ) : '-',
    },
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
    { title: t('sortOrder'), dataIndex: 'sort_order', key: 'sort_order', width: 70 },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 150,
      render: (time: string) => dayjs(time).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: t('actions'),
      key: 'action',
      width: 140,
      render: (record: any) => (
        <Space size={4}>
          <Button
            type="link"
            size="small"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            {tc('edit')}
          </Button>
          <Popconfirm
            title={t('confirmDelete')}
            description={t('confirmDeleteContent')}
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
          {t('addPool')}
        </Button>
      </div>

      <Card>
        <Space style={{ marginBottom: 16 }}>
          <Select
            value={filterCoin || undefined}
            onChange={(val) => setFilterCoin(val || '')}
            placeholder={t('coinCodePlaceholder')}
            allowClear
            style={{ width: 180 }}
          >
            {coins
              .filter((c: any) => c.status === 'active')
              .map((c: any) => (
                <Select.Option key={c.code} value={c.code}>
                  {c.code} - {c.name}
                </Select.Option>
              ))}
          </Select>
        </Space>

        <Table
          columns={columns}
          dataSource={data?.data || []}
          rowKey="id"
          loading={isLoading}
          pagination={false}
          scroll={{ x: 1100 }}
        />
      </Card>

      <Modal
        title={editing ? t('editPool') : t('addPool')}
        open={modalOpen}
        onCancel={closeModal}
        onOk={() => form.submit()}
        confirmLoading={createMutation.isPending || updateMutation.isPending}
        destroyOnClose
        width={600}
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
            name="url"
            label={t('url')}
            rules={[{ required: true, message: t('urlRequired') }]}
          >
            <Input placeholder={t('urlPlaceholder')} />
          </Form.Item>
          <Form.Item
            name="coin_code"
            label={t('coinCode')}
            rules={[{ required: true, message: t('coinCodeRequired') }]}
          >
            <Select placeholder={t('coinCodePlaceholder')}>
              {coins
                .filter((c: any) => c.status === 'active')
                .map((c: any) => (
                  <Select.Option key={c.code} value={c.code}>
                    {c.code} - {c.name}
                  </Select.Option>
                ))}
            </Select>
          </Form.Item>
          <Form.Item name="region" label={t('region')}>
            <Input placeholder={t('regionPlaceholder')} />
          </Form.Item>
          <Form.Item name="website" label={t('website')}>
            <Input placeholder={t('websitePlaceholder')} />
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
