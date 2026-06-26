'use client'

import { useState } from 'react'
import { Card, Descriptions, Tag, Table, Button, Modal, Form, Input, Space, message, Row, Col, Statistic } from 'antd'
import { DeleteOutlined, PlusOutlined, EditOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { farmApi } from '@/lib/api'

export default function FarmDetailPage({ params }: { params: { id: string } }) {
  const t = useTranslations('farms')
  const tm = useTranslations('miners')
  const queryClient = useQueryClient()
  const farmId = parseInt(params.id)
  const [ipRangeModal, setIpRangeModal] = useState(false)
  const [editModal, setEditModal] = useState(false)
  const [ipForm] = Form.useForm()
  const [editForm] = Form.useForm()

  const { data: farm } = useQuery({
    queryKey: ['farm', farmId],
    queryFn: async () => {
      const res = await farmApi.getFarm(farmId)
      return res.data.data
    },
  })

  const { data: ipRanges } = useQuery({
    queryKey: ['ipRanges', farmId],
    queryFn: async () => {
      const res = await farmApi.listIpRanges(farmId)
      return res.data.data || []
    },
  })

  const { data: minersData } = useQuery({
    queryKey: ['farm-miners', farmId],
    queryFn: async () => {
      const res = await farmApi.listMiners({ farm_id: farmId, page: 1, page_size: 50 })
      return res.data
    },
  })

  const addIpMutation = useMutation({
    mutationFn: (values: any) => farmApi.createIpRange({ ...values, farm_id: farmId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ipRanges', farmId] })
      setIpRangeModal(false)
      ipForm.resetFields()
    },
    onError: (err: any) => message.error(err.response?.data?.error || 'Failed'),
  })

  const deleteIpMutation = useMutation({
    mutationFn: (id: number) => farmApi.deleteIpRange(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['ipRanges', farmId] }),
  })

  const editFarmMutation = useMutation({
    mutationFn: (values: any) => farmApi.updateFarm(farmId, values),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['farm', farmId] })
      setEditModal(false)
      message.success('Updated')
    },
    onError: (err: any) => message.error(err.response?.data?.error || 'Failed'),
  })

  const handleEdit = () => {
    editForm.setFieldsValue({
      name: farm.name,
      location: farm.location || '',
      default_pool_url: farm.default_pool_url || '',
      default_pool_user: farm.default_pool_user || '',
      default_pool_pass: '',
    })
    setEditModal(true)
  }

  const ipColumns = [
    { title: t('baseIp'), dataIndex: 'base_ip' },
    { title: t('beginIp'), dataIndex: 'begin_ip' },
    { title: t('endIp'), dataIndex: 'end_ip' },
    { title: t('remark'), dataIndex: 'remark' },
    {
      title: t('actions'), width: 80,
      render: (_: any, r: any) => (
        <Button size="small" danger icon={<DeleteOutlined />} onClick={() => deleteIpMutation.mutate(r.id)} />
      ),
    },
  ]

  const minerColumns = [
    { title: tm('no'), dataIndex: 'no', width: 140 },
    { title: tm('ip'), dataIndex: 'ip', width: 130 },
    { title: tm('mac'), dataIndex: 'mac', width: 140 },
    { title: tm('code'), dataIndex: 'code', width: 100 },
    {
      title: tm('status'), dataIndex: 'status', width: 100,
      render: (s: string) => <Tag color={s === 'bound' ? 'green' : s === 'unbound' ? 'blue' : 'default'}>{s}</Tag>,
    },
    { title: tm('ghs5s'), dataIndex: 'ghs5s', width: 120, render: (v: number) => v?.toFixed(2) || '0' },
    { title: tm('ghsav'), dataIndex: 'ghsav', width: 120, render: (v: number) => v?.toFixed(2) || '0' },
  ]

  if (!farm) return null

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h2>{farm.name} ({farm.code})</h2>
        <Button icon={<EditOutlined />} onClick={handleEdit}>{t('editFarm') || 'Edit Farm'}</Button>
      </div>

      <Card style={{ marginBottom: 16 }}>
        <Descriptions bordered size="small" column={3}>
          <Descriptions.Item label={t('name')}>{farm.name}</Descriptions.Item>
          <Descriptions.Item label={t('code')}>{farm.code}</Descriptions.Item>
          <Descriptions.Item label={t('location')}>{farm.location || '-'}</Descriptions.Item>
          <Descriptions.Item label={t('status')}>
            <Tag color={farm.status === 'running' ? 'green' : 'default'}>{farm.status}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="Default Pool URL">{farm.default_pool_url || '-'}</Descriptions.Item>
          <Descriptions.Item label="Default Pool User">{farm.default_pool_user || '-'}</Descriptions.Item>
        </Descriptions>
      </Card>

      <Card title={t('ipRanges')} style={{ marginBottom: 16 }} extra={
        <Button size="small" icon={<PlusOutlined />} onClick={() => setIpRangeModal(true)}>{t('addIpRange')}</Button>
      }>
        <Table columns={ipColumns} dataSource={ipRanges || []} rowKey="id" size="small" pagination={false} />
      </Card>

      <Card title={t('farmMiners')}>
        <Table
          columns={minerColumns}
          dataSource={minersData?.data || []}
          rowKey="id"
          size="small"
          scroll={{ x: 900 }}
          pagination={{ total: minersData?.total, pageSize: 50 }}
        />
      </Card>

      {/* IP Range Modal */}
      <Modal
        open={ipRangeModal}
        onCancel={() => setIpRangeModal(false)}
        onOk={() => ipForm.submit()}
        confirmLoading={addIpMutation.isPending}
        title={t('addIpRange')}
      >
        <Form form={ipForm} layout="vertical" onFinish={addIpMutation.mutate}>
          <Form.Item name="base_ip" label={t('baseIp')} rules={[{ required: true }]}>
            <Input placeholder="192.168.1.0" />
          </Form.Item>
          <Form.Item name="begin_ip" label={t('beginIp')} rules={[{ required: true }]}>
            <Input placeholder="192.168.1.1" />
          </Form.Item>
          <Form.Item name="end_ip" label={t('endIp')} rules={[{ required: true }]}>
            <Input placeholder="192.168.1.254" />
          </Form.Item>
          <Form.Item name="remark" label={t('remark')}>
            <Input />
          </Form.Item>
        </Form>
      </Modal>

      {/* Edit Farm Modal */}
      <Modal
        open={editModal}
        onCancel={() => setEditModal(false)}
        onOk={() => editForm.submit()}
        confirmLoading={editFarmMutation.isPending}
        title="Edit Farm"
      >
        <Form form={editForm} layout="vertical" onFinish={editFarmMutation.mutate}>
          <Form.Item name="name" label={t('name')} rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="location" label={t('location')}>
            <Input />
          </Form.Item>
          <Form.Item name="default_pool_url" label="Default Pool URL">
            <Input placeholder="stratum+tcp://pool.example.com:3333" />
          </Form.Item>
          <Form.Item name="default_pool_user" label="Default Pool User">
            <Input placeholder="username.worker" />
          </Form.Item>
          <Form.Item name="default_pool_pass" label="Default Pool Password">
            <Input placeholder="x" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
