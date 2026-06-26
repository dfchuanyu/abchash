'use client'

import { useState } from 'react'
import { Card, Table, Button, Modal, Form, Input, Select, Tag, Space, message } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useRouter } from '@/i18n/navigation'
import { farmApi } from '@/lib/api'

export default function FarmsPage() {
  const t = useTranslations('farms')
  const router = useRouter()
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({
    queryKey: ['farms'],
    queryFn: async () => {
      const res = await farmApi.listFarms()
      return res.data.data || []
    },
  })

  const saveMutation = useMutation({
    mutationFn: (values: any) => {
      if (editing) return farmApi.updateFarm(editing.id, values)
      return farmApi.createFarm(values)
    },
    onSuccess: () => {
      message.success(t('createFarm') + ' ✓')
      queryClient.invalidateQueries({ queryKey: ['farms'] })
      setModalOpen(false)
      form.resetFields()
      setEditing(null)
    },
    onError: (err: any) => message.error(err.response?.data?.error || 'Failed'),
  })

  const scanMutation = useMutation({
    mutationFn: (farmId: number) => farmApi.scanFarm(farmId),
    onSuccess: () => message.success(t('scanSent')),
    onError: (err: any) => message.error(err.response?.data?.error || 'Failed'),
  })

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: t('name'), dataIndex: 'name', width: 160 },
    { title: t('code'), dataIndex: 'code', width: 120 },
    { title: t('location'), dataIndex: 'location', width: 160 },
    {
      title: t('status'), dataIndex: 'status', width: 100,
      render: (s: string) => (
        <Tag color={s === 'running' ? 'green' : 'default'}>{s === 'running' ? t('running') : t('stopped')}</Tag>
      ),
    },
    {
      title: t('actions'), width: 200,
      render: (_: any, record: any) => (
        <Space>
          <Button size="small" onClick={() => router.push(`/main/farms/${record.id}`)}>{t('viewDetail')}</Button>
          <Button size="small" onClick={() => { setEditing(record); form.setFieldsValue(record); setModalOpen(true) }}>
            {t('editFarm') ? '编辑' : 'Edit'}
          </Button>
          <Button size="small" type="primary" onClick={() => scanMutation.mutate(record.id)}>{t('scan')}</Button>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>{t('title')}</h2>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => { setEditing(null); form.resetFields(); setModalOpen(true) }}>
          {t('createFarm')}
        </Button>
      </div>
      <Card>
        <Table columns={columns} dataSource={data || []} rowKey="id" loading={isLoading} />
      </Card>

      <Modal
        open={modalOpen}
        onCancel={() => { setModalOpen(false); setEditing(null) }}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
        title={editing ? t('editFarm') : t('createFarm')}
      >
        <Form form={form} layout="vertical" onFinish={saveMutation.mutate}>
          <Form.Item name="name" label={t('name')} rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="code" label={t('code')} rules={[{ required: true }]}>
            <Input disabled={!!editing} />
          </Form.Item>
          <Form.Item name="location" label={t('location')}>
            <Input />
          </Form.Item>
          <Form.Item name="status" label={t('status')} initialValue="running">
            <Select options={[
              { label: t('running'), value: 'running' },
              { label: t('stopped'), value: 'stopped' },
            ]} />
          </Form.Item>
          <Form.Item name="username" label={t('username')}>
            <Input />
          </Form.Item>
          <Form.Item name="password" label={t('password')}>
            <Input.Password />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
