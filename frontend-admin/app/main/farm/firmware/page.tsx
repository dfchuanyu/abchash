'use client'

import { useState } from 'react'
import {
  Table,
  Button,
  Modal,
  Form,
  Input,
  Tabs,
  Space,
  message,
  Typography,
} from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { farmApi } from '@/lib/farm-api'
import type { ColumnsType } from 'antd/es/table'

const { Title } = Typography

type BitRecord = {
  id: number
  algo: string
  code?: string
  version: string
  checksum?: string
  url: string
  created_at: string
}

type RootfsRecord = {
  id: number
  code?: string
  version: string
  checksum?: string
  url: string
  created_at: string
}

export default function FirmwarePage() {
  const queryClient = useQueryClient()
  const [bitModal, setBitModal] = useState(false)
  const [rootfsModal, setRootfsModal] = useState(false)
  const [bitForm] = Form.useForm()
  const [rootfsForm] = Form.useForm()

  const { data: bits = [], isLoading: bitsLoading } = useQuery({
    queryKey: ['firmware-bits'],
    queryFn: async () => {
      const res = await farmApi.listBits()
      return (res.data as { data?: BitRecord[] })?.data ?? []
    },
  })

  const { data: rootfsList = [], isLoading: rootfsLoading } = useQuery({
    queryKey: ['firmware-rootfs'],
    queryFn: async () => {
      const res = await farmApi.listRootfs()
      return (res.data as { data?: RootfsRecord[] })?.data ?? []
    },
  })

  const addBitMutation = useMutation({
    mutationFn: (values: { algo: string; code?: string; version: string; checksum?: string; url: string }) =>
      farmApi.createBit(values),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['firmware-bits'] })
      setBitModal(false)
      bitForm.resetFields()
      message.success('Miner Bit added successfully')
    },
    onError: (err: { response?: { data?: { error?: string } } }) =>
      message.error(err.response?.data?.error || 'Failed to add Miner Bit'),
  })

  const addRootfsMutation = useMutation({
    mutationFn: (values: { code?: string; version: string; checksum?: string; url: string }) =>
      farmApi.createRootfs(values),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['firmware-rootfs'] })
      setRootfsModal(false)
      rootfsForm.resetFields()
      message.success('Rootfs added successfully')
    },
    onError: (err: { response?: { data?: { error?: string } } }) =>
      message.error(err.response?.data?.error || 'Failed to add Rootfs'),
  })

  const bitColumns: ColumnsType<BitRecord> = [
    { title: 'Algo', dataIndex: 'algo', key: 'algo', width: 100 },
    { title: 'Code', dataIndex: 'code', key: 'code', width: 120 },
    { title: 'Version', dataIndex: 'version', key: 'version', width: 100 },
    { title: 'Checksum', dataIndex: 'checksum', key: 'checksum', width: 200, ellipsis: true },
    {
      title: 'Download URL',
      dataIndex: 'url',
      key: 'url',
      width: 220,
      ellipsis: true,
      render: (url: string) =>
        url ? (
          <a href={url} target="_blank" rel="noopener noreferrer">
            {url}
          </a>
        ) : (
          '-'
        ),
    },
    {
      title: 'Created At',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
  ]

  const rootfsColumns: ColumnsType<RootfsRecord> = [
    { title: 'Code', dataIndex: 'code', key: 'code', width: 120 },
    { title: 'Version', dataIndex: 'version', key: 'version', width: 100 },
    { title: 'Checksum', dataIndex: 'checksum', key: 'checksum', width: 200, ellipsis: true },
    {
      title: 'Download URL',
      dataIndex: 'url',
      key: 'url',
      width: 220,
      ellipsis: true,
      render: (url: string) =>
        url ? (
          <a href={url} target="_blank" rel="noopener noreferrer">
            {url}
          </a>
        ) : (
          '-'
        ),
    },
    {
      title: 'Created At',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
  ]

  const tabItems = [
    {
      key: 'bits',
      label: 'Miner Bit',
      children: (
        <>
          <div style={{ marginBottom: 12, textAlign: 'right' }}>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => setBitModal(true)}>
              Add
            </Button>
          </div>
          <Table
            columns={bitColumns}
            dataSource={bits}
            rowKey="id"
            loading={bitsLoading}
            scroll={{ x: 900 }}
            size="small"
          />
        </>
      ),
    },
    {
      key: 'rootfs',
      label: 'Rootfs',
      children: (
        <>
          <div style={{ marginBottom: 12, textAlign: 'right' }}>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => setRootfsModal(true)}>
              Add
            </Button>
          </div>
          <Table
            columns={rootfsColumns}
            dataSource={rootfsList}
            rowKey="id"
            loading={rootfsLoading}
            scroll={{ x: 800 }}
            size="small"
          />
        </>
      ),
    },
  ]

  return (
    <div>
      <Title level={4} style={{ marginBottom: 16 }}>
        Firmware Management
      </Title>
      <Tabs items={tabItems} />

      <Modal
        title="Add Miner Bit"
        open={bitModal}
        onCancel={() => setBitModal(false)}
        onOk={() => bitForm.submit()}
        confirmLoading={addBitMutation.isPending}
        destroyOnClose
      >
        <Form
          form={bitForm}
          layout="vertical"
          onFinish={(values) => addBitMutation.mutate(values)}
          style={{ marginTop: 16 }}
        >
          <Form.Item name="algo" label="Algo" rules={[{ required: true, message: 'Algo is required' }]}>
            <Input placeholder="e.g. SHA256" />
          </Form.Item>
          <Form.Item name="code" label="Code">
            <Input placeholder="Code" />
          </Form.Item>
          <Form.Item name="version" label="Version" rules={[{ required: true, message: 'Version is required' }]}>
            <Input placeholder="Version" />
          </Form.Item>
          <Form.Item name="checksum" label="Checksum">
            <Input placeholder="Checksum" />
          </Form.Item>
          <Form.Item name="url" label="Download URL" rules={[{ required: true, message: 'URL is required' }]}>
            <Input placeholder="https://..." />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="Add Rootfs"
        open={rootfsModal}
        onCancel={() => setRootfsModal(false)}
        onOk={() => rootfsForm.submit()}
        confirmLoading={addRootfsMutation.isPending}
        destroyOnClose
      >
        <Form
          form={rootfsForm}
          layout="vertical"
          onFinish={(values) => addRootfsMutation.mutate(values)}
          style={{ marginTop: 16 }}
        >
          <Form.Item name="code" label="Code">
            <Input placeholder="Code" />
          </Form.Item>
          <Form.Item name="version" label="Version" rules={[{ required: true, message: 'Version is required' }]}>
            <Input placeholder="Version" />
          </Form.Item>
          <Form.Item name="checksum" label="Checksum">
            <Input placeholder="Checksum" />
          </Form.Item>
          <Form.Item name="url" label="Download URL" rules={[{ required: true, message: 'URL is required' }]}>
            <Input placeholder="https://..." />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
