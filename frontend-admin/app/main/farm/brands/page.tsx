'use client'

import { useState } from 'react'
import {
  Table,
  Button,
  Modal,
  Form,
  Input,
  Select,
  Tag,
  Space,
  Popconfirm,
  InputNumber,
  message,
  Typography,
} from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { farmApi } from '@/lib/farm-api'
import { useTranslations } from 'next-intl'
import type { ColumnsType } from 'antd/es/table'

const { Title } = Typography
const { TextArea } = Input

type BrandRecord = {
  id: number
  code: string
  name: string
  icon: string
  auth_type: string
  default_user: string
  default_pass: string
  api_protocol: string
  default_port: number
  features: string
  description: string
  status: string
  created_at: string
  updated_at: string
}

const AUTH_TYPES = [
  { value: 'digest', label: 'Digest' },
  { value: 'basic', label: 'Basic' },
  { value: 'token', label: 'Token' },
  { value: 'none', label: 'None' },
]

const API_PROTOCOLS = [
  { value: 'cgi', label: 'CGI (HTTP POST)' },
  { value: 'json-rpc', label: 'JSON-RPC' },
  { value: 'http-json', label: 'HTTP JSON' },
]

const FEATURE_OPTIONS = [
  'reboot', 'reset', 'kill_cgminer', 'clear_refine', 'led',
  'change_password', 'upgrade', 'backup', 'monitor',
  'network_diag', 'sync_time', 'set_silent_reboot', 'set_no_network',
  'kernel_log', 'log_file_list', 'upload_conf',
]

export default function BrandsPage() {
  const t = useTranslations('farmBrands')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [modalType, setModalType] = useState<'add' | 'edit'>('add')
  const [editingBrand, setEditingBrand] = useState<BrandRecord | null>(null)
  const [form] = Form.useForm()

  const { data: brands = [], isLoading } = useQuery({
    queryKey: ['miner-brands'],
    queryFn: async () => {
      const res = await farmApi.listBrands()
      return (res.data as { data?: BrandRecord[] })?.data ?? []
    },
  })

  const saveMutation = useMutation({
    mutationFn: async (values: any) => {
      if (values.features && Array.isArray(values.features)) {
        values.features = JSON.stringify(values.features)
      }
      if (modalType === 'edit' && editingBrand) {
        return farmApi.updateBrand(editingBrand.id, values)
      }
      return farmApi.createBrand(values)
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['miner-brands'] })
      setModalOpen(false)
      form.resetFields()
      message.success(modalType === 'add' ? t('createSuccess') : t('updateSuccess'))
    },
    onError: (err: { response?: { data?: { error?: string } } }) =>
      message.error(err.response?.data?.error || tc('operationFailed')),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => farmApi.deleteBrand(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['miner-brands'] })
      message.success(t('deleteSuccess'))
    },
    onError: (err: { response?: { data?: { error?: string } } }) =>
      message.error(err.response?.data?.error || tc('operationFailed')),
  })

  const openAddModal = () => {
    setModalType('add')
    setEditingBrand(null)
    form.resetFields()
    form.setFieldsValue({ auth_type: 'digest', api_protocol: 'cgi', default_port: 80, status: 'active' })
    setModalOpen(true)
  }

  const openEditModal = (record: BrandRecord) => {
    setModalType('edit')
    setEditingBrand(record)
    let features: string[] = []
    try {
      features = record.features ? JSON.parse(record.features) : []
    } catch { /* ignore */ }
    form.setFieldsValue({ ...record, features })
    setModalOpen(true)
  }

  const protocolColor: Record<string, string> = {
    cgi: 'blue',
    'json-rpc': 'green',
    'http-json': 'orange',
  }

  const columns: ColumnsType<BrandRecord> = [
    { title: t('code'), dataIndex: 'code', key: 'code', width: 120 },
    { title: t('name'), dataIndex: 'name', key: 'name', width: 140 },
    {
      title: t('apiProtocol'),
      dataIndex: 'api_protocol',
      key: 'api_protocol',
      width: 120,
      render: (v: string) => <Tag color={protocolColor[v] || 'default'}>{v?.toUpperCase()}</Tag>,
    },
    {
      title: t('authType'),
      dataIndex: 'auth_type',
      key: 'auth_type',
      width: 100,
      render: (v: string) => v?.toUpperCase(),
    },
    { title: t('defaultPort'), dataIndex: 'default_port', key: 'default_port', width: 80 },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 90,
      render: (v: string) => (
        <Tag color={v === 'active' ? 'green' : 'default'}>
          {v === 'active' ? tc('active') : tc('inactive')}
        </Tag>
      ),
    },
    {
      title: t('features'),
      dataIndex: 'features',
      key: 'features',
      width: 300,
      ellipsis: true,
      render: (v: string) => {
        try {
          const arr = JSON.parse(v || '[]')
          return arr.slice(0, 4).map((f: string) => (
            <Tag key={f} style={{ marginBottom: 2 }}>{f}</Tag>
          )).concat(arr.length > 4 ? [<Tag key="more">+{arr.length - 4}</Tag>] : [])
        } catch {
          return '-'
        }
      },
    },
    {
      title: tc('actions'),
      key: 'actions',
      width: 120,
      fixed: 'right',
      render: (_: unknown, record: BrandRecord) => (
        <Space size="small">
          <Button
            type="link"
            size="small"
            icon={<EditOutlined />}
            onClick={() => openEditModal(record)}
          />
          <Popconfirm
            title={t('confirmDelete')}
            onConfirm={() => deleteMutation.mutate(record.id)}
          >
            <Button type="link" size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>{t('title')}</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={openAddModal}>
          {t('addBrand')}
        </Button>
      </div>

      <Table
        columns={columns}
        dataSource={brands}
        rowKey="id"
        loading={isLoading}
        scroll={{ x: 1100 }}
        size="small"
        pagination={false}
      />

      <Modal
        title={modalType === 'add' ? t('addBrand') : t('editBrand')}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
        destroyOnClose
        width={640}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(values) => saveMutation.mutate(values)}
          style={{ marginTop: 16 }}
        >
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px' }}>
            <Form.Item
              name="code"
              label={t('code')}
              rules={[{ required: true, message: t('codeRequired') }]}
            >
              <Input placeholder="volcminer" disabled={modalType === 'edit'} />
            </Form.Item>
            <Form.Item
              name="name"
              label={t('name')}
              rules={[{ required: true, message: t('nameRequired') }]}
            >
              <Input placeholder="VolcMiner" />
            </Form.Item>
            <Form.Item name="api_protocol" label={t('apiProtocol')}>
              <Select options={API_PROTOCOLS} />
            </Form.Item>
            <Form.Item name="auth_type" label={t('authType')}>
              <Select options={AUTH_TYPES} />
            </Form.Item>
            <Form.Item name="default_user" label={t('defaultUser')}>
              <Input placeholder="root" />
            </Form.Item>
            <Form.Item name="default_pass" label={t('defaultPass')}>
              <Input.Password placeholder="root" />
            </Form.Item>
            <Form.Item name="default_port" label={t('defaultPort')}>
              <InputNumber min={1} max={65535} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="status" label={t('status')}>
              <Select options={[
                { value: 'active', label: tc('active') },
                { value: 'inactive', label: tc('inactive') },
              ]} />
            </Form.Item>
          </div>
          <Form.Item name="icon" label={t('icon')}>
            <Input placeholder="https://..." />
          </Form.Item>
          <Form.Item name="features" label={t('features')}>
            <Select
              mode="multiple"
              options={FEATURE_OPTIONS.map((f) => ({ value: f, label: f }))}
              placeholder={t('selectFeatures')}
            />
          </Form.Item>
          <Form.Item name="description" label={t('description')}>
            <TextArea rows={2} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
