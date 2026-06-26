'use client'

import { useState, useEffect } from 'react'
import { useTranslations } from 'next-intl'
import {
  Table,
  Button,
  Select,
  Modal,
  Form,
  Input,
  Drawer,
  Tag,
  Popconfirm,
  Space,
  message,
  Typography,
} from 'antd'
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  ApartmentOutlined,
  ScanOutlined,
} from '@ant-design/icons'
import { farmApi } from '@/lib/farm-api'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

type Farm = {
  id: number
  name: string
  code: string
  location: string
  agent_id: string
  username?: string
  default_pool_url?: string
  default_pool_user?: string
  default_pool_coin?: string
  status: string
  created_at: string
  updated_at: string
}

type IpRange = {
  id: number
  farm_id: number
  base_ip: string
  begin_ip: string
  end_ip: string
  brand_code: string
  remark: string
  created_at: string
}

type BrandOption = {
  id: number
  code: string
  name: string
}

export default function FarmsPage() {
  const t = useTranslations('farms')
  const tc = useTranslations('common')
  const [farms, setFarms] = useState<Farm[]>([])
  const [loading, setLoading] = useState(true)
  const [statusFilter, setStatusFilter] = useState<string>('')

  // Farm modal
  const [farmModalOpen, setFarmModalOpen] = useState(false)
  const [farmModalType, setFarmModalType] = useState<'add' | 'edit'>('add')
  const [editingFarm, setEditingFarm] = useState<Farm | null>(null)
  const [farmForm] = Form.useForm()
  const [farmSubmitLoading, setFarmSubmitLoading] = useState(false)

  // Brands
  const [brands, setBrands] = useState<BrandOption[]>([])
  const [pools, setPools] = useState<{id: number; name: string; url: string}[]>([])
  const [coins, setCoins] = useState<{code: string; name: string; status: string}[]>([])

  // IP Ranges drawer
  const [ipDrawerOpen, setIpDrawerOpen] = useState(false)
  const [ipDrawerFarm, setIpDrawerFarm] = useState<Farm | null>(null)
  const [ipRanges, setIpRanges] = useState<IpRange[]>([])
  const [ipRangesLoading, setIpRangesLoading] = useState(false)
  const [ipRangeForm] = Form.useForm()
  const [ipRangeSubmitLoading, setIpRangeSubmitLoading] = useState(false)

  const fetchFarms = async () => {
    setLoading(true)
    try {
      const res = await farmApi.listFarms({
        status: statusFilter || undefined,
      })
      setFarms((res.data as { data?: Farm[] })?.data ?? [])
    } catch (err: unknown) {
      const e = err as { response?: { data?: { error?: string; message?: string } } }
      message.error(e.response?.data?.error || e.response?.data?.message || t('loadFarmsFailed'))
      setFarms([])
    } finally {
      setLoading(false)
    }
  }

  const fetchBrands = async () => {
    try {
      const res = await farmApi.listBrands({ status: 'active' })
      setBrands((res.data as { data?: BrandOption[] })?.data ?? [])
    } catch { /* ignore */ }
  }

  const fetchPools = async () => {
    try {
      const res = await adminApi.listPools()
      setPools((res.data as { data?: {id: number; name: string; url: string}[] })?.data ?? [])
    } catch { /* ignore */ }
  }

  const fetchCoins = async () => {
    try {
      const res = await adminApi.listCoins()
      setCoins((res.data as { data?: {code: string; name: string; status: string}[] })?.data ?? [])
    } catch { /* ignore */ }
  }

  useEffect(() => {
    fetchFarms()
    fetchBrands()
    fetchPools()
    fetchCoins()
  }, [statusFilter])

  const handleAddFarm = () => {
    setFarmModalType('add')
    setEditingFarm(null)
    farmForm.resetFields()
    setFarmModalOpen(true)
  }

  const handleEditFarm = (record: Farm) => {
    setFarmModalType('edit')
    setEditingFarm(record)
    farmForm.setFieldsValue({
      name: record.name,
      code: record.code,
      location: record.location || '',
      username: record.username || '',
      password: '',
      default_pool_url: record.default_pool_url || '',
      default_pool_user: record.default_pool_user || '',
      default_pool_coin: record.default_pool_coin || '',
      default_pool_pass: '',
    })
    setFarmModalOpen(true)
  }

  const handleFarmModalOk = async () => {
    try {
      const values = await farmForm.validateFields()
      setFarmSubmitLoading(true)

      if (farmModalType === 'add') {
        await farmApi.createFarm({
          name: values.name,
          code: values.code,
          location: values.location || '',
          username: values.username || '',
          password: values.password || '',
        })
        message.success(t('farmCreated'))
      } else if (editingFarm) {
        const payload: Record<string, string> = {
          name: values.name,
          code: editingFarm.code,
          location: values.location || '',
          username: values.username || '',
          default_pool_url: values.default_pool_url || '',
          default_pool_user: values.default_pool_user || '',
          default_pool_coin: values.default_pool_coin || '',
        }
        if (values.password) payload.password = values.password
        if (values.default_pool_pass) payload.default_pool_pass = values.default_pool_pass
        await farmApi.updateFarm(editingFarm.id, payload)
        message.success(t('farmUpdated'))
      }

      setFarmModalOpen(false)
      farmForm.resetFields()
      setEditingFarm(null)
      fetchFarms()
    } catch (err: unknown) {
      if (err && typeof err === 'object' && 'errorFields' in err) return
      const e = err as { response?: { data?: { error?: string; message?: string } } }
      message.error(e.response?.data?.error || e.response?.data?.message || t('operationFailed'))
    } finally {
      setFarmSubmitLoading(false)
    }
  }

  const handleFarmModalCancel = () => {
    setFarmModalOpen(false)
    farmForm.resetFields()
    setEditingFarm(null)
  }

  const handleOpenIpRanges = async (farm: Farm) => {
    setIpDrawerFarm(farm)
    setIpDrawerOpen(true)
    setIpRanges([])
    ipRangeForm.resetFields()
    if (farm) {
      ipRangeForm.setFieldsValue({ farm_id: farm.id })
    }

    setIpRangesLoading(true)
    try {
      const res = await farmApi.listIpRanges(farm.id)
      setIpRanges((res.data as { data?: IpRange[] })?.data ?? [])
    } catch (err: unknown) {
      const e = err as { response?: { data?: { error?: string; message?: string } } }
      message.error(e.response?.data?.error || e.response?.data?.message || t('loadIpRangesFailed'))
    } finally {
      setIpRangesLoading(false)
    }
  }

  const handleAddIpRange = async () => {
    if (!ipDrawerFarm) return
    try {
      const values = await ipRangeForm.validateFields()
      setIpRangeSubmitLoading(true)
      await farmApi.createIpRange({
        farm_id: ipDrawerFarm.id,
        base_ip: values.base_ip,
        begin_ip: values.begin_ip,
        end_ip: values.end_ip,
        brand_code: values.brand_code || '',
        remark: values.remark || '',
      })
      message.success(t('ipRangeAdded'))
      ipRangeForm.resetFields()
      ipRangeForm.setFieldsValue({ farm_id: ipDrawerFarm.id })
      const res = await farmApi.listIpRanges(ipDrawerFarm.id)
      setIpRanges((res.data as { data?: IpRange[] })?.data ?? [])
    } catch (err: unknown) {
      if (err && typeof err === 'object' && 'errorFields' in err) return
      const e = err as { response?: { data?: { error?: string; message?: string } } }
      message.error(e.response?.data?.error || e.response?.data?.message || t('addFailed'))
    } finally {
      setIpRangeSubmitLoading(false)
    }
  }

  const handleDeleteIpRange = async (id: number) => {
    if (!ipDrawerFarm) return
    try {
      await farmApi.deleteIpRange(id)
      message.success(t('ipRangeDeleted'))
      const res = await farmApi.listIpRanges(ipDrawerFarm.id)
      setIpRanges((res.data as { data?: IpRange[] })?.data ?? [])
    } catch (err: unknown) {
      const e = err as { response?: { data?: { error?: string; message?: string } } }
      message.error(e.response?.data?.error || e.response?.data?.message || t('deleteFailed'))
    }
  }

  const handleDeleteFarm = async (id: number) => {
    try {
      await farmApi.deleteFarm(id)
      message.success(t('farmDeleted'))
      fetchFarms()
    } catch (err: unknown) {
      const e = err as { response?: { data?: { error?: string; message?: string } } }
      message.error(e.response?.data?.error || e.response?.data?.message || t('deleteFailed'))
    }
  }

  const handleScan = async (farmId: number) => {
    try {
      const res = await farmApi.scanFarm(farmId)
      const body = res.data as { message?: string; scan_task_id?: number }
      message.success(body?.message || `${t('scanStarted')}, ID: ${body?.scan_task_id ?? '-'}`)
      fetchFarms()
    } catch (err: unknown) {
      const e = err as { response?: { data?: { error?: string; message?: string } } }
      message.error(e.response?.data?.error || e.response?.data?.message || t('scanStartFailed'))
    }
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: t('farmName'),
      dataIndex: 'name',
      key: 'name',
      width: 140,
      ellipsis: true,
    },
    {
      title: t('farmCode'),
      dataIndex: 'code',
      key: 'code',
      width: 120,
      ellipsis: true,
    },
    {
      title: t('location'),
      dataIndex: 'location',
      key: 'location',
      width: 140,
      ellipsis: true,
      render: (v: string) => v || '-',
    },
    {
      title: 'Agent ID',
      dataIndex: 'agent_id',
      key: 'agent_id',
      width: 120,
      ellipsis: true,
      render: (v: string) => v || '-',
    },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => (
        <Tag color={status === 'running' ? 'green' : 'red'}>
          {status === 'running' ? t('running') : t('stopped')}
        </Tag>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
    {
      title: t('actions'),
      key: 'actions',
      width: 260,
      fixed: 'right' as const,
      render: (_: unknown, record: Farm) => (
        <Space size="small">
          <Button
            type="link"
            size="small"
            icon={<EditOutlined />}
            onClick={() => handleEditFarm(record)}
          >
            {tc('edit')}
          </Button>
          <Button
            type="link"
            size="small"
            icon={<ApartmentOutlined />}
            onClick={() => handleOpenIpRanges(record)}
          >
            {t('ipRanges')}
          </Button>
          <Popconfirm
            title={t("confirmScanTitle")}
            description={t("confirmScanDesc")}
            onConfirm={() => handleScan(record.id)}
            okText={t("confirm")}
            cancelText={t("cancel")}
          >
            <Button type="link" size="small" icon={<ScanOutlined />}>
              {t('scan')}
            </Button>
          </Popconfirm>
          <Popconfirm
            title={t("confirmDeleteTitle")}
            description={t("confirmDeleteDesc")}
            onConfirm={() => handleDeleteFarm(record.id)}
            okText={t("confirmDelete")}
            cancelText={t("cancel")}
            okButtonProps={{ danger: true }}
          >
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              {t('delete')}
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Typography.Title level={4} style={{ marginBottom: 16 }}>
        {t('farmManagement')}
      </Typography.Title>

      <div style={{ marginBottom: 16, display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' }}>
        <Space>
          <Select
            placeholder={t("statusPlaceholder")}
            allowClear
            style={{ width: 140 }}
            value={statusFilter || undefined}
            onChange={setStatusFilter}
            options={[
              { label: t('all'), value: '' },
              { label: t('running'), value: 'running' },
              { label: t('stopped'), value: 'stopped' },
            ]}
          />
        </Space>
        <div style={{ flex: 1 }} />
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAddFarm}>
          {t('addFarm')}
        </Button>
      </div>

      <Table
        columns={columns}
        dataSource={farms}
        rowKey="id"
        loading={loading}
        scroll={{ x: 1200 }}
        pagination={{ pageSize: 20, showSizeChanger: true, showTotal: (total) => t('totalRecords', { total }) }}
      />

      {/* Farm Add/Edit Modal */}
      <Modal
        title={farmModalType === 'add' ? t('addFarm') : t('editFarm')}
        open={farmModalOpen}
        onOk={handleFarmModalOk}
        onCancel={handleFarmModalCancel}
        confirmLoading={farmSubmitLoading}
        destroyOnClose
        okText={t("confirm")}
        cancelText={t("cancel")}
      >
        <Form form={farmForm} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item
            name="name"
            label={t("farmName")}
            rules={[{ required: true, message: t("farmNameRequired") }]}
          >
            <Input placeholder={t("farmNamePlaceholder")} />
          </Form.Item>
          <Form.Item
            name="code"
            label={t("farmCode")}
            rules={[{ required: true, message: t('farmCodeRequired') }]}
          >
            <Input placeholder={t("farmCodePlaceholder")} disabled={farmModalType === 'edit'} />
          </Form.Item>
          <Form.Item name="location" label={t("location")}>
            <Input placeholder={t("location")} />
          </Form.Item>
          <Form.Item name="username" label={t("username")}>
            <Input placeholder={t("username")} />
          </Form.Item>
          <Form.Item name="password" label={t("password")}>
            <Input.Password placeholder="密码 / Password (leave blank to keep unchanged)" />
          </Form.Item>
          <Form.Item
            name="default_pool_coin"
            label="Default Pool Coin"
            tooltip="租赁/合约到期后切回此币种的默认矿池；缺省将导致到期 cron 阻塞重试"
          >
            <Select
              showSearch
              allowClear
              placeholder="Select coin (e.g. btc)"
              optionFilterProp="label"
              options={coins
                .filter(c => c.status === 'active')
                .map(c => ({ value: c.code, label: `${c.code.toUpperCase()} - ${c.name}` }))}
            />
          </Form.Item>
          <Form.Item name="default_pool_url" label="Default Pool URL">
            <Select
              showSearch
              allowClear
              placeholder="Select pool"
              optionFilterProp="label"
              options={pools.map(p => ({ value: p.url, label: `${p.name} - ${p.url}` }))}
            />
          </Form.Item>
          <Form.Item name="default_pool_user" label="Default Pool User">
            <Input placeholder="username.worker" />
          </Form.Item>
          <Form.Item
            name="default_pool_pass"
            label="Default Pool Password"
            tooltip="出于安全编辑时不回显已保存的密码；留空 = 保持当前值不变"
          >
            <Input.Password placeholder="留空保持不变 / leave blank to keep unchanged" autoComplete="new-password" />
          </Form.Item>
        </Form>
      </Modal>

      {/* IP Ranges Drawer */}
      <Drawer
        title={`{t('ipRangeManagement')} - ${ipDrawerFarm?.name ?? ''} (${ipDrawerFarm?.code ?? ''})`}
        placement="right"
        width={560}
        open={ipDrawerOpen}
        onClose={() => setIpDrawerOpen(false)}
      >
        <div style={{ marginBottom: 16 }}>
          <Typography.Text strong>{t('addIpRange')}</Typography.Text>
          <Form
            form={ipRangeForm}
            layout="vertical"
            style={{ marginTop: 8 }}
            onFinish={handleAddIpRange}
          >
            <Form.Item name="farm_id" hidden>
              <Input />
            </Form.Item>
            <Form.Item
              name="base_ip"
              label="Base IP"
              rules={[{ required: true, message: t('baseIpRequired') }]}
            >
              <Input placeholder="Base IP" />
            </Form.Item>
            <Form.Item
              name="begin_ip"
              label="Begin IP"
              rules={[{ required: true, message: t('beginIpRequired') }]}
            >
              <Input placeholder="Begin IP" />
            </Form.Item>
            <Form.Item
              name="end_ip"
              label="End IP"
              rules={[{ required: true, message: t('endIpRequired') }]}
            >
              <Input placeholder="End IP" />
            </Form.Item>
            <Form.Item name="brand_code" label={t("brand")}>
              <Select
                placeholder="{t('selectBrand')}"
                allowClear
                options={brands.map((b) => ({ value: b.code, label: b.name }))}
              />
            </Form.Item>
            <Form.Item name="remark" label={t("remark")}>
              <Input placeholder={t("remark")} />
            </Form.Item>
            <Form.Item>
              <Button type="primary" htmlType="submit" loading={ipRangeSubmitLoading} icon={<PlusOutlined />}>
                {t('add')}
              </Button>
            </Form.Item>
          </Form>
        </div>

        <Typography.Text strong>{t('ipRangeList')}</Typography.Text>
        <Table
          size="small"
          dataSource={ipRanges}
          rowKey="id"
          loading={ipRangesLoading}
          style={{ marginTop: 8 }}
          pagination={false}
          columns={[
            { title: 'Base IP', dataIndex: 'base_ip', key: 'base_ip', width: 110 },
            { title: 'Begin IP', dataIndex: 'begin_ip', key: 'begin_ip', width: 110 },
            { title: 'End IP', dataIndex: 'end_ip', key: 'end_ip', width: 110 },
            {
              title: 'Brand',
              dataIndex: 'brand_code',
              key: 'brand_code',
              width: 100,
              render: (v: string) => v ? <Tag color="blue">{v}</Tag> : '-',
            },
            { title: 'Remark', dataIndex: 'remark', key: 'remark', ellipsis: true },
            {
              title: '',
              key: 'action',
              width: 60,
              render: (_: unknown, record: IpRange) => (
                <Popconfirm
                  title={t("confirmDeleteIp")}
                  onConfirm={() => handleDeleteIpRange(record.id)}
                  okText={t("confirm")}
                  cancelText={t("cancel")}
                  okButtonProps={{ danger: true }}
                >
                  <Button type="link" size="small" danger icon={<DeleteOutlined />}>
                    {tc('delete')}
                  </Button>
                </Popconfirm>
              ),
            },
          ]}
        />
      </Drawer>
    </div>
  )
}
