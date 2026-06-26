'use client'

import { useState } from 'react'
import { Card, Table, Button, Modal, Form, Input, Space, message, Typography, Tabs } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { farmApi } from '@/lib/api'

const { Title } = Typography

export default function FirmwarePage() {
  const t = useTranslations('firmware')
  const queryClient = useQueryClient()
  const [bitModal, setBitModal] = useState(false)
  const [rootfsModal, setRootfsModal] = useState(false)
  const [bitForm] = Form.useForm()
  const [rootfsForm] = Form.useForm()

  const { data: bits, isLoading: bitsLoading } = useQuery({
    queryKey: ['firmware-bits'],
    queryFn: async () => {
      const res = await farmApi.listBits()
      return res.data.data || []
    },
  })

  const { data: rootfsList, isLoading: rootfsLoading } = useQuery({
    queryKey: ['firmware-rootfs'],
    queryFn: async () => {
      const res = await farmApi.listRootfs()
      return res.data.data || []
    },
  })

  const addBitMutation = useMutation({
    mutationFn: (values: any) => farmApi.createBit(values),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['firmware-bits'] })
      setBitModal(false)
      bitForm.resetFields()
      message.success('Added')
    },
    onError: (err: any) => message.error(err.response?.data?.error || 'Failed'),
  })

  const addRootfsMutation = useMutation({
    mutationFn: (values: any) => farmApi.createRootfs(values),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['firmware-rootfs'] })
      setRootfsModal(false)
      rootfsForm.resetFields()
      message.success('Added')
    },
    onError: (err: any) => message.error(err.response?.data?.error || 'Failed'),
  })

  const bitColumns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: t('algo'), dataIndex: 'algo', width: 100 },
    { title: t('code'), dataIndex: 'code', width: 120 },
    { title: t('version'), dataIndex: 'version', width: 100 },
    { title: t('checksum'), dataIndex: 'checksum', width: 200, ellipsis: true },
    { title: t('url'), dataIndex: 'url', width: 300, ellipsis: true },
    {
      title: t('createdAt'), dataIndex: 'created_at', width: 160,
      render: (v: string) => v ? new Date(v).toLocaleString() : '-',
    },
  ]

  const rootfsColumns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: t('code'), dataIndex: 'code', width: 120 },
    { title: t('version'), dataIndex: 'version', width: 100 },
    { title: t('checksum'), dataIndex: 'checksum', width: 200, ellipsis: true },
    { title: t('url'), dataIndex: 'url', width: 300, ellipsis: true },
    {
      title: t('createdAt'), dataIndex: 'created_at', width: 160,
      render: (v: string) => v ? new Date(v).toLocaleString() : '-',
    },
  ]

  const tabItems = [
    {
      key: 'bits',
      label: t('bits'),
      children: (
        <>
          <div style={{ marginBottom: 12, textAlign: 'right' }}>
            <Button icon={<PlusOutlined />} onClick={() => setBitModal(true)}>{t('addBit')}</Button>
          </div>
          <Table columns={bitColumns} dataSource={bits || []} rowKey="id" loading={bitsLoading} scroll={{ x: 1000 }} size="small" />
        </>
      ),
    },
    {
      key: 'rootfs',
      label: t('rootfs'),
      children: (
        <>
          <div style={{ marginBottom: 12, textAlign: 'right' }}>
            <Button icon={<PlusOutlined />} onClick={() => setRootfsModal(true)}>{t('addRootfs')}</Button>
          </div>
          <Table columns={rootfsColumns} dataSource={rootfsList || []} rowKey="id" loading={rootfsLoading} scroll={{ x: 900 }} size="small" />
        </>
      ),
    },
  ]

  return (
    <div>
      <Title level={3}>{t('title')}</Title>
      <Card>
        <Tabs items={tabItems} />
      </Card>

      <Modal open={bitModal} onCancel={() => setBitModal(false)} onOk={() => bitForm.submit()} confirmLoading={addBitMutation.isPending} title={t('addBit')}>
        <Form form={bitForm} layout="vertical" onFinish={addBitMutation.mutate}>
          <Form.Item name="algo" label={t('algo')} rules={[{ required: true }]}><Input placeholder="SHA256" /></Form.Item>
          <Form.Item name="code" label={t('code')}><Input /></Form.Item>
          <Form.Item name="version" label={t('version')} rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="url" label={t('url')} rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="checksum" label={t('checksum')}><Input /></Form.Item>
        </Form>
      </Modal>

      <Modal open={rootfsModal} onCancel={() => setRootfsModal(false)} onOk={() => rootfsForm.submit()} confirmLoading={addRootfsMutation.isPending} title={t('addRootfs')}>
        <Form form={rootfsForm} layout="vertical" onFinish={addRootfsMutation.mutate}>
          <Form.Item name="code" label={t('code')}><Input /></Form.Item>
          <Form.Item name="version" label={t('version')} rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="url" label={t('url')} rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="checksum" label={t('checksum')}><Input /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
