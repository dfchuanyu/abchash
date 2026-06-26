'use client'

import { useState, useEffect, useCallback } from 'react'
import { useRouter } from '@/i18n/navigation'
import {
  Table,
  Button,
  Select,
  Modal,
  Form,
  Input,
  Tag,
  Popconfirm,
  Space,
  message,
  Row,
  Col,
  Typography,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { farmApi } from '@/lib/farm-api'
import type { AxiosResponse } from 'axios'
import dayjs from 'dayjs'

const { Title } = Typography

// Types
interface Farm {
  id: number
  name: string
  code: string
  location?: string
  status: string
}

interface MinerResource {
  id: number
  no: string
  ip: string
  mac: string
  farm_id: number
  status: string
  ghs5s: number
  ghsav: number
  elapsed: number
  brand: string
  miner_type: string
  firmware_version?: string
  current_version?: string
  heartbeat_time?: string | null
}

const STATUS_COLORS: Record<string, string> = {
  bound: 'green',
  unbound: 'blue',
  upgrade: 'orange',
  overdue: 'red',
  maintain: 'default',
  downline: 'default',
}

const STATUS_OPTIONS = [
  { value: '', label: 'All' },
  { value: 'unbound', label: 'Unbound' },
  { value: 'bound', label: 'Bound' },
  { value: 'overdue', label: 'Overdue' },
  { value: 'upgrade', label: 'Upgrade' },
  { value: 'maintain', label: 'Maintain' },
  { value: 'downline', label: 'Downline' },
]

function formatElapsed(seconds: number): string {
  if (!seconds || seconds <= 0) return '-'
  const d = Math.floor(seconds / 86400)
  const h = Math.floor((seconds % 86400) / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  const parts: string[] = []
  if (d > 0) parts.push(`${d}d`)
  if (h > 0) parts.push(`${h}h`)
  if (m > 0) parts.push(`${m}m`)
  if (s > 0 || parts.length === 0) parts.push(`${s}s`)
  return parts.join(' ')
}

export default function MinerResourcesPage() {
  const router = useRouter()
  const [loading, setLoading] = useState(true)
  const [farms, setFarms] = useState<Farm[]>([])
  const [miners, setMiners] = useState<MinerResource[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(50)
  const [farmId, setFarmId] = useState<number | ''>('')
  const [status, setStatus] = useState<string>('')
  const [selectedRowKeys, setSelectedRowKeys] = useState<React.Key[]>([])
  const [upgradeModalOpen, setUpgradeModalOpen] = useState(false)
  const [upgradeTargetId, setUpgradeTargetId] = useState<number | null>(null)
  const [batchUpgradeModalOpen, setBatchUpgradeModalOpen] = useState(false)
  const [batchConfigModalOpen, setBatchConfigModalOpen] = useState(false)
  const [upgradeForm] = Form.useForm()
  const [batchUpgradeForm] = Form.useForm()
  const [batchConfigForm] = Form.useForm()
  const [actionLoading, setActionLoading] = useState(false)

  const fetchFarms = useCallback(async () => {
    try {
      const res: AxiosResponse<{ data: Farm[] }> = await farmApi.listFarms()
      setFarms(res.data?.data ?? [])
    } catch {
      setFarms([])
    }
  }, [])

  const fetchMiners = useCallback(async () => {
    setLoading(true)
    try {
      const res: AxiosResponse<{
        data: MinerResource[]
        total: number
        page: number
        page_size: number
      }> = await farmApi.listMinerResources({
        farm_id: farmId === '' ? undefined : farmId,
        status: status || undefined,
        page,
        page_size: pageSize,
      })
      const payload = res.data
      setMiners(payload?.data ?? [])
      setTotal(payload?.total ?? 0)
      setPage(payload?.page ?? page)
      setPageSize(payload?.page_size ?? pageSize)
    } catch {
      setMiners([])
      setTotal(0)
      message.error('Failed to load miners')
    } finally {
      setLoading(false)
    }
  }, [farmId, status, page, pageSize])

  useEffect(() => {
    fetchFarms()
  }, [fetchFarms])

  useEffect(() => {
    fetchMiners()
  }, [fetchMiners])

  const handleReboot = async (id: number) => {
    try {
      setActionLoading(true)
      await farmApi.rebootMiner(id)
      message.success('Reboot triggered successfully')
      fetchMiners()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Reboot failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleUpgrade = async (id: number, category: string) => {
    try {
      setActionLoading(true)
      await farmApi.upgradeMiner(id, category)
      message.success('Upgrade triggered successfully')
      setUpgradeModalOpen(false)
      setUpgradeTargetId(null)
      upgradeForm.resetFields()
      fetchMiners()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Upgrade failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleDelete = async (id: number) => {
    try {
      setActionLoading(true)
      await farmApi.deleteMinerResource(id)
      message.success('Deleted successfully')
      fetchMiners()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Delete failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleBatchReboot = async () => {
    const ids = selectedRowKeys as number[]
    if (ids.length === 0) return
    try {
      setActionLoading(true)
      await farmApi.batchReboot(ids)
      message.success(`Reboot triggered for ${ids.length} miner(s)`)
      setSelectedRowKeys([])
      fetchMiners()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Batch reboot failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleBatchShutdown = async () => {
    const ids = selectedRowKeys as number[]
    if (ids.length === 0) return
    try {
      setActionLoading(true)
      await farmApi.batchShutdown(ids, 'batch shutdown from admin')
      message.success(`Shutdown triggered for ${ids.length} miner(s)`)
      setSelectedRowKeys([])
      fetchMiners()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Batch shutdown failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleBatchStart = async () => {
    const ids = selectedRowKeys as number[]
    if (ids.length === 0) return
    try {
      setActionLoading(true)
      await farmApi.batchStart(ids)
      message.success(`Start triggered for ${ids.length} miner(s)`)
      setSelectedRowKeys([])
      fetchMiners()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Batch start failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleBatchUpgrade = async () => {
    const ids = selectedRowKeys as number[]
    const values = await batchUpgradeForm.validateFields()
    const category = values.category
    if (ids.length === 0 || !category) return
    try {
      setActionLoading(true)
      await farmApi.batchUpgrade(ids, category)
      message.success(`Upgrade triggered for ${ids.length} miner(s)`)
      setBatchUpgradeModalOpen(false)
      setSelectedRowKeys([])
      batchUpgradeForm.resetFields()
      fetchMiners()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Batch upgrade failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleBatchConfig = async () => {
    const ids = selectedRowKeys as number[]
    const values = await batchConfigForm.validateFields()
    const strategyRaw = values.strategy
    let strategy: Record<string, string> = {}
    try {
      strategy = typeof strategyRaw === 'string' ? JSON.parse(strategyRaw || '{}') : strategyRaw
    } catch {
      message.error('Invalid strategy JSON')
      return
    }
    if (ids.length === 0 || Object.keys(strategy).length === 0) {
      message.error('Please provide valid strategy key-value pairs')
      return
    }
    try {
      setActionLoading(true)
      await farmApi.batchConfig(ids, strategy)
      message.success(`Config applied to ${ids.length} miner(s)`)
      setBatchConfigModalOpen(false)
      setSelectedRowKeys([])
      batchConfigForm.resetFields()
      fetchMiners()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Batch config failed')
    } finally {
      setActionLoading(false)
    }
  }

  const openUpgradeModal = (id: number) => {
    setUpgradeTargetId(id)
    setUpgradeModalOpen(true)
  }

  const columns: ColumnsType<MinerResource> = [
    {
      title: 'No',
      dataIndex: 'no',
      key: 'no',
      width: 120,
      render: (no: string) => no || '-',
    },
    {
      title: 'IP',
      dataIndex: 'ip',
      key: 'ip',
      width: 120,
    },
    {
      title: 'MAC',
      dataIndex: 'mac',
      key: 'mac',
      width: 140,
      render: (mac: string) => mac || '-',
    },
    {
      title: 'Farm ID',
      dataIndex: 'farm_id',
      key: 'farm_id',
      width: 100,
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (s: string) => (
        <Tag color={STATUS_COLORS[s] ?? 'default'}>{s || 'unknown'}</Tag>
      ),
    },
    {
      title: 'MHs_5s',
      dataIndex: 'ghs5s',
      key: 'ghs5s',
      width: 120,
      render: (v: number) => (v != null ? Number(v).toLocaleString() : '-'),
    },
    {
      title: 'MHs_Avg',
      dataIndex: 'ghsav',
      key: 'ghsav',
      width: 140,
      render: (v: number) => (v != null ? Number(v).toLocaleString() : '-'),
    },
    {
      title: 'Uptime',
      dataIndex: 'elapsed',
      key: 'elapsed',
      width: 100,
      render: (v: number) => formatElapsed(v ?? 0),
    },
    {
      title: 'Brand',
      dataIndex: 'brand',
      key: 'brand',
      width: 100,
      render: (v: string) => v ? <Tag color="blue">{v}</Tag> : '-',
    },
    {
      title: 'Miner Type',
      dataIndex: 'miner_type',
      key: 'miner_type',
      width: 120,
      render: (v: string) => v || '-',
    },
    {
      title: 'Firmware Version',
      dataIndex: 'firmware_version',
      key: 'firmware_version',
      width: 130,
      render: (v: string, r: MinerResource) =>
        v || r.current_version || '-',
    },
    {
      title: 'Last Heartbeat',
      dataIndex: 'heartbeat_time',
      key: 'heartbeat_time',
      width: 170,
      render: (v: string | null) =>
        v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-',
    },
    {
      title: 'Actions',
      key: 'actions',
      fixed: 'right',
      width: 240,
      render: (_: unknown, record: MinerResource) => (
        <Space size="small">
          <Button type="link" size="small" onClick={() => router.push(`/main/farm/miners/${record.id}`)}>
            View
          </Button>
          <Popconfirm
            title="Are you sure you want to reboot this miner?"
            onConfirm={() => handleReboot(record.id)}
            okText="Yes"
            cancelText="No"
          >
            <Button type="link" size="small" danger loading={actionLoading}>
              Reboot
            </Button>
          </Popconfirm>
          <Button type="link" size="small" onClick={() => openUpgradeModal(record.id)}>
            Upgrade
          </Button>
          <Popconfirm
            title="Are you sure you want to delete this miner resource?"
            description="This will permanently remove the miner and related records (statuses/events/tags)."
            onConfirm={() => handleDelete(record.id)}
            okText="Delete"
            cancelText="Cancel"
            disabled={record.status !== 'unbound'}
          >
            <Button type="link" size="small" danger loading={actionLoading} disabled={record.status !== 'unbound'}>
              Delete
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Title level={4}>Miner Resources</Title>

      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col>
          <Select
            placeholder="Select Farm"
            allowClear
            style={{ width: 200 }}
            value={farmId}
            onChange={(v) => {
              setFarmId(v ?? null)
              setPage(1)
            }}
            options={[
              { value: null, label: 'All Farms' },
              ...farms.map((f) => ({ value: f.id, label: `${f.name} (${f.code})` })),
            ]}
          />
        </Col>
        <Col>
          <Select
            placeholder="Status"
            style={{ width: 140 }}
            value={status}
            onChange={(v) => {
              setStatus(v)
              setPage(1)
            }}
            options={STATUS_OPTIONS}
          />
        </Col>
        <Col>
          <Button onClick={fetchMiners} loading={loading}>
            Refresh
          </Button>
        </Col>
      </Row>

      {selectedRowKeys.length > 0 && (
        <Space style={{ marginBottom: 16 }}>
          <span>{selectedRowKeys.length} selected</span>
          <Popconfirm
            title="Are you sure you want to reboot selected miners?"
            onConfirm={handleBatchReboot}
            okText="Yes"
            cancelText="No"
          >
            <Button loading={actionLoading}>Batch Reboot</Button>
          </Popconfirm>
          <Popconfirm
            title="Are you sure you want to shutdown selected miners?"
            onConfirm={handleBatchShutdown}
            okText="Yes"
            cancelText="No"
          >
            <Button danger loading={actionLoading}>Batch Shutdown</Button>
          </Popconfirm>
          <Popconfirm
            title="Are you sure you want to start selected miners?"
            onConfirm={handleBatchStart}
            okText="Yes"
            cancelText="No"
          >
            <Button loading={actionLoading}>Batch Start</Button>
          </Popconfirm>
          <Button onClick={() => setBatchUpgradeModalOpen(true)}>Batch Upgrade</Button>
          <Button onClick={() => setBatchConfigModalOpen(true)}>Batch Config</Button>
        </Space>
      )}

      <Table<MinerResource>
        rowSelection={{
          selectedRowKeys,
          onChange: setSelectedRowKeys,
        }}
        columns={columns}
        dataSource={miners}
        rowKey="id"
        loading={loading}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          showTotal: (t) => `Total ${t} items`,
          onChange: (p, ps) => {
            setPage(p)
            setPageSize(ps ?? 50)
          },
        }}
        scroll={{ x: 1600 }}
      />

      {/* Single Upgrade Modal */}
      <Modal
        title="Upgrade Miner"
        open={upgradeModalOpen}
        onOk={() => {
          upgradeForm.validateFields().then((vals) => {
            if (upgradeTargetId != null) handleUpgrade(upgradeTargetId, vals.category)
          })
        }}
        onCancel={() => {
          setUpgradeModalOpen(false)
          setUpgradeTargetId(null)
          upgradeForm.resetFields()
        }}
        confirmLoading={actionLoading}
      >
        <Form form={upgradeForm} layout="vertical">
          <Form.Item name="category" label="Category" rules={[{ required: true }]}>
            <Input placeholder="e.g. avalon" />
          </Form.Item>
        </Form>
      </Modal>

      {/* Batch Upgrade Modal */}
      <Modal
        title="Batch Upgrade"
        open={batchUpgradeModalOpen}
        onOk={handleBatchUpgrade}
        onCancel={() => {
          setBatchUpgradeModalOpen(false)
          batchUpgradeForm.resetFields()
        }}
        confirmLoading={actionLoading}
      >
        <Form form={batchUpgradeForm} layout="vertical">
          <Form.Item name="category" label="Category" rules={[{ required: true }]}>
            <Input placeholder="e.g. avalon" />
          </Form.Item>
        </Form>
      </Modal>

      {/* Batch Config Modal */}
      <Modal
        title="Batch Config"
        open={batchConfigModalOpen}
        onOk={handleBatchConfig}
        onCancel={() => {
          setBatchConfigModalOpen(false)
          batchConfigForm.resetFields()
        }}
        confirmLoading={actionLoading}
        width={500}
      >
        <Form form={batchConfigForm} layout="vertical">
          <Form.Item
            name="strategy"
            label="Strategy (JSON key-value object)"
            rules={[{ required: true }]}
          >
            <Input.TextArea
              rows={6}
              placeholder='{"pool_url": "stratum+tcp://...", "worker": "user.worker"}'
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
