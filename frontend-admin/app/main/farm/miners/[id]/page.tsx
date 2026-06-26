'use client'

import { useState, useEffect, useCallback } from 'react'
import { useParams } from 'next/navigation'
import { useRouter } from '@/i18n/navigation'
import {
  Card,
  Descriptions,
  Table,
  Button,
  Space,
  Tag,
  Radio,
  Modal,
  Form,
  Input,
  Select,
  Popconfirm,
  message,
  Spin,
  Typography,
  Row,
  Col,
  Switch,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ArrowLeftOutlined, BugOutlined, ReloadOutlined } from '@ant-design/icons'
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Legend,
} from 'recharts'
import { farmApi } from '@/lib/farm-api'
import type { AxiosResponse } from 'axios'
import dayjs from 'dayjs'

const { Title } = Typography

// Types
interface MinerResource {
  id: number
  no: string
  ip: string
  mac: string
  farm_id: number
  brand: string
  status: string
  miner_type: string
  hostname: string
  running_mode: string
  coin_type: string
  freq: string
  power: string
  voltage: string
  current: string
  firmware_version: string
  ghs5s: number
  ghsav: number
  elapsed: number
  error_code: number
  chain_info: string
  fan_info: string
  pool_info: string
  network_conf: string
  miner_conf: string
  current_conf: string
  miner_algo: string
  heartbeat_time: string
  created_at: string
  updated_at: string
}

interface HashratePoint {
  time: number
  ghs5s: number
  ghsav: number
  created_at?: string
}

interface MinerStatus {
  id: number
  ghs5s: number
  ghsav: number
  accepted: number
  rejected: number
  hw: number
  power: string
  voltage: string
  created_at: string
}

interface MinerEvent {
  id: number
  no: string
  ip: string
  mac: string
  source: string
  before_conf: string
  after_conf: string
  strategy: string
  created_at: string
}

const STATUS_COLORS: Record<string, string> = {
  bound: 'green',
  unbound: 'blue',
  upgrade: 'orange',
  overdue: 'red',
  maintain: 'default',
  downline: 'default',
}

function truncateStr(s: string, len = 60): string {
  if (!s) return '-'
  return s.length <= len ? s : s.slice(0, len) + '...'
}

export default function MinerDetailPage() {
  const params = useParams()
  const router = useRouter()
  const id = Number(params?.id)
  const [miner, setMiner] = useState<MinerResource | null>(null)
  const [loading, setLoading] = useState(true)
  const [hashrateData, setHashrateData] = useState<HashratePoint[]>([])
  const [hashrateHours, setHashrateHours] = useState(24)
  const [hashrateLoading, setHashrateLoading] = useState(false)
  const [statuses, setStatuses] = useState<MinerStatus[]>([])
  const [statusTotal, setStatusTotal] = useState(0)
  const [statusPage, setStatusPage] = useState(1)
  const [statusPageSize, setStatusPageSize] = useState(20)
  const [statusLoading, setStatusLoading] = useState(false)
  const [events, setEvents] = useState<MinerEvent[]>([])
  const [eventsTotal, setEventsTotal] = useState(0)
  const [eventsPage, setEventsPage] = useState(1)
  const [eventsPageSize, setEventsPageSize] = useState(20)
  const [eventsLoading, setEventsLoading] = useState(false)
  const [actionLoading, setActionLoading] = useState(false)
  const [pollLoading, setPollLoading] = useState(false)
  // Modals
  const [ledModalOpen, setLedModalOpen] = useState(false)
  const [passwordModalOpen, setPasswordModalOpen] = useState(false)
  const [diagModalOpen, setDiagModalOpen] = useState(false)
  const [networkModalOpen, setNetworkModalOpen] = useState(false)
  const [debugModalOpen, setDebugModalOpen] = useState(false)
  const [debugLoading, setDebugLoading] = useState(false)
  const [debugResult, setDebugResult] = useState<Record<string, string | number | boolean | object | null> | null>(null)
  const [ledForm] = Form.useForm()
  const [passwordForm] = Form.useForm()
  const [diagForm] = Form.useForm()
  const [networkForm] = Form.useForm()
  const [debugForm] = Form.useForm()

  const fetchMiner = useCallback(async () => {
    if (!id || isNaN(id)) return
    setLoading(true)
    try {
      const res: AxiosResponse<{ data: MinerResource }> = await farmApi.getMinerResource(id)
      setMiner(res.data?.data ?? null)
    } catch {
      setMiner(null)
      message.error('Failed to load miner')
    } finally {
      setLoading(false)
    }
  }, [id])

  const fetchHashrateCurve = useCallback(async () => {
    if (!id || isNaN(id)) return
    setHashrateLoading(true)
    try {
      const res: AxiosResponse<{ data: HashratePoint[] }> = await farmApi.getMinerHashrateCurve(id, hashrateHours)
      let data = res.data?.data ?? []
      data = data.map((p) => ({
        ...p,
        timeLabel: p.created_at
          ? dayjs(p.created_at).format('MM-DD HH:mm')
          : dayjs.unix(p.time).format('MM-DD HH:mm'),
      }))
      setHashrateData(data)
    } catch {
      setHashrateData([])
      message.error('Failed to load hashrate curve')
    } finally {
      setHashrateLoading(false)
    }
  }, [id, hashrateHours])

  const fetchStatuses = useCallback(async () => {
    if (!id || isNaN(id)) return
    setStatusLoading(true)
    try {
      const res: AxiosResponse<{ data: MinerStatus[]; total: number }> = await farmApi.getMinerStatuses(id, {
        page: statusPage,
        page_size: statusPageSize,
      })
      setStatuses(res.data?.data ?? [])
      setStatusTotal(res.data?.total ?? 0)
    } catch {
      setStatuses([])
      setStatusTotal(0)
      message.error('Failed to load status history')
    } finally {
      setStatusLoading(false)
    }
  }, [id, statusPage, statusPageSize])

  const fetchEvents = useCallback(async () => {
    if (!id || isNaN(id)) return
    setEventsLoading(true)
    try {
      const res: AxiosResponse<{ data: MinerEvent[]; total: number }> = await farmApi.getMinerEvents(id, {
        page: eventsPage,
        page_size: eventsPageSize,
      })
      setEvents(res.data?.data ?? [])
      setEventsTotal(res.data?.total ?? 0)
    } catch {
      setEvents([])
      setEventsTotal(0)
      message.error('Failed to load events')
    } finally {
      setEventsLoading(false)
    }
  }, [id, eventsPage, eventsPageSize])

  useEffect(() => {
    fetchMiner()
  }, [fetchMiner])

  useEffect(() => {
    fetchHashrateCurve()
  }, [fetchHashrateCurve])

  useEffect(() => {
    fetchStatuses()
  }, [fetchStatuses])

  useEffect(() => {
    fetchEvents()
  }, [fetchEvents])

  const handlePollStatus = async () => {
    setPollLoading(true)
    try {
      await farmApi.pollMinerStatus(id)
      message.success('Poll job sent — data will refresh in ~5s')
      setTimeout(() => {
        fetchMiner()
        fetchHashrateCurve()
        fetchStatuses()
      }, 5000)
    } catch {
      message.error('Failed to send poll job')
    } finally {
      setPollLoading(false)
    }
  }

  const runOp = async (
    op: () => Promise<unknown>,
    successMsg: string,
    errMsg: string
  ) => {
    try {
      setActionLoading(true)
      await op()
      message.success(successMsg)
      fetchMiner()
      fetchStatuses()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || errMsg)
    } finally {
      setActionLoading(false)
    }
  }

  const handleReboot = () =>
    runOp(
      () => farmApi.rebootMiner(id),
      'Reboot triggered successfully',
      'Reboot failed'
    )
  const handleReset = () =>
    runOp(
      () => farmApi.resetMiner(id),
      'Reset triggered successfully',
      'Reset failed'
    )
  const handleKillCgminer = () =>
    runOp(
      () => farmApi.killCgminer(id),
      'Kill CGMiner command sent',
      'Kill CGMiner failed'
    )
  const handleClearRefine = () =>
    runOp(
      () => farmApi.clearRefine(id),
      'Clear refine command sent',
      'Clear refine failed'
    )
  const handleSyncTime = () =>
    runOp(
      () => farmApi.syncTime(id),
      'Sync time command sent',
      'Sync time failed'
    )
  const handleBackup = () =>
    runOp(
      () => farmApi.backupMiner(id),
      'Backup command sent',
      'Backup failed'
    )

  const handleLedOk = async () => {
    const vals = await ledForm.validateFields()
    try {
      setActionLoading(true)
      await farmApi.setLed(id, vals.type)
      message.success('LED control command sent')
      setLedModalOpen(false)
      ledForm.resetFields()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'LED control failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handlePasswordOk = async () => {
    const vals = await passwordForm.validateFields()
    try {
      setActionLoading(true)
      await farmApi.changePassword(id, vals.cur_password, vals.new_password)
      message.success('Password changed successfully')
      setPasswordModalOpen(false)
      passwordForm.resetFields()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Change password failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleDiagOk = async () => {
    const vals = await diagForm.validateFields()
    try {
      setActionLoading(true)
      await farmApi.networkDiag(id, vals.diag_type, vals.diag_address)
      message.success('Network diagnostics command sent')
      setDiagModalOpen(false)
      diagForm.resetFields()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Network diagnostics failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleNetworkOk = async () => {
    const vals = await networkForm.validateFields()
    try {
      setActionLoading(true)
      await farmApi.setNetwork(id, vals)
      message.success('Network config command sent')
      setNetworkModalOpen(false)
      networkForm.resetFields()
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || 'Set network failed')
    } finally {
      setActionLoading(false)
    }
  }

  const handleSilentRebootChange = (checked: boolean) => {
    const mode = checked ? 'on' : 'off'
    runOp(
      () => farmApi.setSilentReboot(id, mode),
      `Silent reboot mode set to ${mode}`,
      'Set silent reboot failed'
    )
  }

  const handleNoNetworkChange = (checked: boolean) => {
    const mode = checked ? 'on' : 'off'
    runOp(
      () => farmApi.setNoNetwork(id, mode),
      `No-network mode set to ${mode}`,
      'Set no-network mode failed'
    )
  }

  const handleDebugOk = async () => {
    const vals = await debugForm.validateFields()
    try {
      setDebugLoading(true)
      setDebugResult(null)
      const payload: Record<string, unknown> = {
        cgi_path: vals.cgi_path,
        method: vals.method || 'POST',
      }
      if (vals.body?.trim()) payload.body = vals.body.trim()
      if (vals.timeout) payload.timeout = Number(vals.timeout)

      const res = await farmApi.debugMiner(id, payload)
      setDebugResult(res.data?.data ?? null)
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || '调试请求失败')
    } finally {
      setDebugLoading(false)
    }
  }

  const goBack = () => router.push('/main/farm/miners')

  const statusColumns: ColumnsType<MinerStatus> = [
    {
      title: 'Time',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
    {
      title: 'GHs5s',
      dataIndex: 'ghs5s',
      key: 'ghs5s',
      width: 120,
      render: (v: number) => (v != null ? Number(v).toLocaleString() : '-'),
    },
    {
      title: 'GHsAv',
      dataIndex: 'ghsav',
      key: 'ghsav',
      width: 120,
      render: (v: number) => (v != null ? Number(v).toLocaleString() : '-'),
    },
    {
      title: 'Accepted',
      dataIndex: 'accepted',
      key: 'accepted',
      width: 100,
    },
    {
      title: 'Rejected',
      dataIndex: 'rejected',
      key: 'rejected',
      width: 100,
    },
    {
      title: 'HW',
      dataIndex: 'hw',
      key: 'hw',
      width: 80,
    },
    {
      title: 'Power',
      dataIndex: 'power',
      key: 'power',
      width: 100,
      render: (v: string) => v || '-',
    },
    {
      title: 'Voltage',
      dataIndex: 'voltage',
      key: 'voltage',
      width: 100,
      render: (v: string) => v || '-',
    },
  ]

  function formatConf(raw: string): { label: string; value: string }[] {
    if (!raw || raw === 'null') return []
    try {
      const obj = JSON.parse(raw) as Record<string, unknown>
      return Object.entries(obj)
        .filter(([, v]) => v !== null && v !== undefined && v !== '')
        .map(([k, v]) => ({ label: k, value: typeof v === 'object' ? JSON.stringify(v) : String(v) }))
    } catch {
      return [{ label: '原始内容', value: raw }]
    }
  }

  function diffConf(before: string, after: string): { key: string; before: string; after: string; changed: boolean }[] {
    const bMap = Object.fromEntries(formatConf(before).map(({ label, value }) => [label, value]))
    const aMap = Object.fromEntries(formatConf(after).map(({ label, value }) => [label, value]))
    const keys = Array.from(new Set([...Object.keys(bMap), ...Object.keys(aMap)]))
    return keys.map((k) => ({
      key: k,
      before: bMap[k] ?? '',
      after: aMap[k] ?? '',
      changed: bMap[k] !== aMap[k],
    }))
  }

  const eventColumns: ColumnsType<MinerEvent> = [
    {
      title: '变更时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-'),
    },
    {
      title: '来源',
      dataIndex: 'source',
      key: 'source',
      width: 100,
    },
    {
      title: '变更项数',
      key: 'diff_count',
      width: 100,
      render: (_: unknown, record: MinerEvent) => {
        const diffs = diffConf(record.before_conf, record.after_conf)
        const changed = diffs.filter((d) => d.changed).length
        return changed > 0 ? <Tag color="orange">{changed} 项变更</Tag> : <Tag color="default">无变化</Tag>
      },
    },
    {
      title: '新配置摘要',
      key: 'after_summary',
      ellipsis: true,
      render: (_: unknown, record: MinerEvent) => {
        const items = formatConf(record.after_conf)
        if (!items.length) return '-'
        return (
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {items.slice(0, 3).map(({ label, value }) => `${label}: ${value}`).join(' | ')}
            {items.length > 3 ? ` ...+${items.length - 3}项` : ''}
          </Typography.Text>
        )
      },
    },
  ]

  const eventExpandedRowRender = (record: MinerEvent) => {
    const diffs = diffConf(record.before_conf, record.after_conf)
    if (!diffs.length) return <Typography.Text type="secondary">无配置数据</Typography.Text>
    return (
      <Table
        size="small"
        pagination={false}
        rowKey="key"
        dataSource={diffs}
        rowClassName={(row) => (row.changed ? 'conf-diff-changed' : '')}
        columns={[
          {
            title: '配置项',
            dataIndex: 'key',
            width: 160,
            render: (v: string, row) => (
              <Typography.Text strong={row.changed}>{v}</Typography.Text>
            ),
          },
          {
            title: '变更前',
            dataIndex: 'before',
            render: (v: string, row) =>
              row.changed && v ? (
                <Typography.Text delete type="danger" style={{ fontSize: 12 }}>{v}</Typography.Text>
              ) : (
                <Typography.Text style={{ fontSize: 12 }}>{v || '-'}</Typography.Text>
              ),
          },
          {
            title: '变更后',
            dataIndex: 'after',
            render: (v: string, row) =>
              row.changed ? (
                <Typography.Text type="success" strong style={{ fontSize: 12 }}>{v || '（已删除）'}</Typography.Text>
              ) : (
                <Typography.Text style={{ fontSize: 12 }}>{v || '-'}</Typography.Text>
              ),
          },
        ]}
      />
    )
  }

  const chartData = hashrateData.map((p) => ({
    ...p,
    name: (p as HashratePoint & { timeLabel?: string }).timeLabel ?? dayjs.unix(p.time).format('MM-DD HH:mm'),
    ghs5s: p.ghs5s ?? 0,
    ghsav: p.ghsav ?? 0,
  }))

  if (loading && !miner) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', padding: 48 }}>
        <Spin size="large" />
      </div>
    )
  }

  if (!miner) {
    return (
      <div>
        <Button icon={<ArrowLeftOutlined />} onClick={goBack} style={{ marginBottom: 16 }}>
          Back
        </Button>
        <Card>
          <Typography.Text type="danger">Miner not found</Typography.Text>
        </Card>
      </div>
    )
  }

  return (
    <div>
      {/* Header */}
      <Space style={{ marginBottom: 24 }} align="center">
        <Button icon={<ArrowLeftOutlined />} onClick={goBack}>
          Back
        </Button>
        <Title level={4} style={{ margin: 0 }}>
          Miner: {miner.ip || miner.no || `#${miner.id}`}
        </Title>
        <Button
          icon={<ReloadOutlined />}
          loading={pollLoading}
          onClick={handlePollStatus}
        >
          Refresh Status
        </Button>
      </Space>

      <Row gutter={[16, 16]}>
        {/* Basic Info */}
        <Col span={24}>
          <Card title="Basic Info">
            <Descriptions bordered column={{ xs: 1, sm: 2, md: 3 }}>
              <Descriptions.Item label="No">{miner.no || '-'}</Descriptions.Item>
              <Descriptions.Item label="IP">{miner.ip || '-'}</Descriptions.Item>
              <Descriptions.Item label="MAC">{miner.mac || '-'}</Descriptions.Item>
              <Descriptions.Item label="Farm ID">{miner.farm_id ?? '-'}</Descriptions.Item>
              <Descriptions.Item label="Status">
                <Tag color={STATUS_COLORS[miner.status] ?? 'default'}>
                  {miner.status || 'unknown'}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label="Miner Type">{miner.miner_type || '-'}</Descriptions.Item>
              <Descriptions.Item label="Hostname">{miner.hostname || '-'}</Descriptions.Item>
              <Descriptions.Item label="Running Mode">{miner.running_mode || '-'}</Descriptions.Item>
              <Descriptions.Item label="Coin Type">{miner.coin_type || '-'}</Descriptions.Item>
              <Descriptions.Item label="Freq">{miner.freq || '-'}</Descriptions.Item>
              <Descriptions.Item label="Power">{miner.power || '-'}</Descriptions.Item>
              <Descriptions.Item label="Voltage">{miner.voltage || '-'}</Descriptions.Item>
              <Descriptions.Item label="Current">{miner.current || '-'}</Descriptions.Item>
              <Descriptions.Item label="Firmware Version">{miner.firmware_version || '-'}</Descriptions.Item>
              <Descriptions.Item label="Brand">{miner.brand || '-'}</Descriptions.Item>
              <Descriptions.Item label="GHs5s">{miner.ghs5s != null ? Number(miner.ghs5s).toLocaleString() : '-'}</Descriptions.Item>
              <Descriptions.Item label="GHsAv">{miner.ghsav != null ? Number(miner.ghsav).toLocaleString() : '-'}</Descriptions.Item>
              <Descriptions.Item label="Elapsed">{miner.elapsed ? `${miner.elapsed}s` : '-'}</Descriptions.Item>
              <Descriptions.Item label="Error Code">{miner.error_code ?? '-'}</Descriptions.Item>
              <Descriptions.Item label="Last Heartbeat">
                {miner.heartbeat_time ? dayjs(miner.heartbeat_time).format('YYYY-MM-DD HH:mm:ss') : '-'}
              </Descriptions.Item>
              <Descriptions.Item label="Created At">
                {miner.created_at ? dayjs(miner.created_at).format('YYYY-MM-DD HH:mm:ss') : '-'}
              </Descriptions.Item>
              <Descriptions.Item label="Updated At">
                {miner.updated_at ? dayjs(miner.updated_at).format('YYYY-MM-DD HH:mm:ss') : '-'}
              </Descriptions.Item>
            </Descriptions>
          </Card>
        </Col>

        {/* Chain Info */}
        {miner.chain_info && miner.chain_info !== '[]' && miner.chain_info !== 'null' && (() => {
          try {
            const chains: Array<{ index?: string; chain_acn?: string; temp?: string; chain_rate?: string; freq?: string; hw?: string }> = JSON.parse(miner.chain_info)
            if (!chains?.length) return null
            return (
              <Col span={24}>
                <Card title="Chain Info" size="small">
                  <Table
                    size="small"
                    pagination={false}
                    rowKey={(_, i) => String(i)}
                    dataSource={chains}
                    columns={[
                      { title: 'Board', dataIndex: 'index', width: 70 },
                      { title: 'Chips', dataIndex: 'chain_acn', width: 80 },
                      { title: 'Temp', dataIndex: 'temp', width: 80 },
                      { title: 'Rate (GH/s)', dataIndex: 'chain_rate', width: 120 },
                      { title: 'Freq', dataIndex: 'freq', width: 80 },
                      { title: 'HW Err', dataIndex: 'hw', width: 80 },
                    ]}
                  />
                </Card>
              </Col>
            )
          } catch { return null }
        })()}

        {/* Fan Info */}
        {miner.fan_info && miner.fan_info !== 'null' && (() => {
          try {
            const fans: { fan1?: string; fan2?: string; fan3?: string; fan4?: string } = JSON.parse(miner.fan_info)
            const entries = Object.entries(fans).filter(([, v]) => v)
            if (!entries.length) return null
            return (
              <Col span={24}>
                <Card title="Fan Info" size="small">
                  <Descriptions bordered size="small" column={4}>
                    {entries.map(([k, v]) => (
                      <Descriptions.Item key={k} label={k.toUpperCase()}>{String(v)}</Descriptions.Item>
                    ))}
                  </Descriptions>
                </Card>
              </Col>
            )
          } catch { return null }
        })()}

        {/* Pool Info */}
        {miner.pool_info && miner.pool_info !== 'null' && (() => {
          try {
            const pool: { total_accepted?: string; total_rejected?: string; total_hw?: string; pool_details?: Array<{ index?: string; url?: string; user?: string; status?: string; accepted?: string; rejected?: string }> } = JSON.parse(miner.pool_info)
            return (
              <Col span={24}>
                <Card title="Pool Info" size="small">
                  <Descriptions bordered size="small" column={3} style={{ marginBottom: pool.pool_details?.length ? 12 : 0 }}>
                    <Descriptions.Item label="Accepted">{pool.total_accepted ?? '-'}</Descriptions.Item>
                    <Descriptions.Item label="Rejected">{pool.total_rejected ?? '-'}</Descriptions.Item>
                    <Descriptions.Item label="HW Err">{pool.total_hw ?? '-'}</Descriptions.Item>
                  </Descriptions>
                  {!!pool.pool_details?.length && (
                    <Table
                      size="small"
                      pagination={false}
                      rowKey={(_, i) => String(i)}
                      dataSource={pool.pool_details}
                      columns={[
                        { title: '#', dataIndex: 'index', width: 50 },
                        { title: 'URL', dataIndex: 'url', ellipsis: true },
                        { title: 'User', dataIndex: 'user', ellipsis: true },
                        { title: 'Status', dataIndex: 'status', width: 80 },
                        { title: 'Accepted', dataIndex: 'accepted', width: 90 },
                        { title: 'Rejected', dataIndex: 'rejected', width: 90 },
                      ]}
                    />
                  )}
                </Card>
              </Col>
            )
          } catch { return null }
        })()}

        {/* Device Current Config (assembled from live data) */}
        <Col span={24}>
          <Card title="设备当前配置（实时采集）" size="small">
            <Descriptions bordered size="small" column={{ xs: 1, sm: 2, md: 3 }}>
              <Descriptions.Item label="运行模式">{miner.running_mode || '-'}</Descriptions.Item>
              <Descriptions.Item label="币种">{miner.coin_type || '-'}</Descriptions.Item>
              <Descriptions.Item label="频率">{miner.freq || '-'}</Descriptions.Item>
              <Descriptions.Item label="功率">{miner.power || '-'}</Descriptions.Item>
              <Descriptions.Item label="电压">{miner.voltage || '-'}</Descriptions.Item>
              <Descriptions.Item label="电流">{miner.current || '-'}</Descriptions.Item>
              <Descriptions.Item label="固件版本">{miner.firmware_version || '-'}</Descriptions.Item>
              <Descriptions.Item label="实时算力 (GHs5s)">{miner.ghs5s != null ? Number(miner.ghs5s).toLocaleString() : '-'}</Descriptions.Item>
              <Descriptions.Item label="平均算力 (GHsAv)">{miner.ghsav != null ? Number(miner.ghsav).toLocaleString() : '-'}</Descriptions.Item>
              <Descriptions.Item label="运行时间">{miner.elapsed ? `${Math.floor(miner.elapsed / 3600)}h ${Math.floor((miner.elapsed % 3600) / 60)}m` : '-'}</Descriptions.Item>
              <Descriptions.Item label="错误码">{miner.error_code ?? '-'}</Descriptions.Item>
              <Descriptions.Item label="最后心跳">{miner.heartbeat_time ? dayjs(miner.heartbeat_time).format('YYYY-MM-DD HH:mm:ss') : '-'}</Descriptions.Item>
            </Descriptions>

            {/* Device detailed config from CGI (when available) */}
            {miner.current_conf && miner.current_conf !== 'null' && miner.current_conf !== '' && (() => {
              try {
                const conf = JSON.parse(miner.current_conf) as {
                  CoinType?: string
                  Freq?: string
                  Pools?: Array<{ URL?: string; User?: string; Pass?: string }>
                }
                return (
                  <div style={{ marginTop: 16 }}>
                    <Typography.Text strong style={{ display: 'block', marginBottom: 8 }}>设备详细配置（CGI 采集）</Typography.Text>
                    <Descriptions bordered size="small" column={{ xs: 1, sm: 2, md: 4 }}>
                      <Descriptions.Item label="币种">{conf.CoinType?.toUpperCase() || '-'}</Descriptions.Item>
                      <Descriptions.Item label="频率">{conf.Freq || '-'}</Descriptions.Item>
                      <Descriptions.Item label="矿池数量">{conf.Pools?.length ?? 0}</Descriptions.Item>
                    </Descriptions>
                    {!!conf.Pools?.length && (
                      <Table
                        size="small"
                        pagination={false}
                        rowKey={(_, i) => String(i)}
                        dataSource={conf.Pools}
                        style={{ marginTop: 8 }}
                        columns={[
                          {
                            title: '#',
                            width: 50,
                            render: (_, __, i) => i + 1,
                          },
                          {
                            title: '矿池地址',
                            dataIndex: 'URL',
                            ellipsis: true,
                            render: (v: string) => (
                              <Typography.Text copyable={{ text: v }} style={{ fontSize: 13 }}>
                                {v || '-'}
                              </Typography.Text>
                            ),
                          },
                          {
                            title: '矿工名',
                            dataIndex: 'User',
                            width: 200,
                            render: (v: string) => (
                              <Typography.Text copyable={{ text: v }} style={{ fontSize: 13 }}>
                                {v || '-'}
                              </Typography.Text>
                            ),
                          },
                          {
                            title: '密码',
                            dataIndex: 'Pass',
                            width: 100,
                            render: (v: string) => v || '-',
                          },
                        ]}
                      />
                    )}
                  </div>
                )
              } catch {
                return (
                  <div style={{ marginTop: 16 }}>
                    <Typography.Text strong style={{ display: 'block', marginBottom: 8 }}>设备详细配置</Typography.Text>
                    <Typography.Text code style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
                      {miner.current_conf}
                    </Typography.Text>
                  </div>
                )
              }
            })()}

            {/* Network config */}
            {miner.network_conf && miner.network_conf !== 'null' && (() => {
              try {
                const net = JSON.parse(miner.network_conf)
                const entries = Object.entries(net as Record<string, unknown>).filter(([, v]) => v !== null && v !== undefined && v !== '')
                if (!entries.length) return null
                return (
                  <div style={{ marginTop: 16 }}>
                    <Typography.Text strong style={{ display: 'block', marginBottom: 8 }}>网络配置</Typography.Text>
                    <Descriptions bordered size="small" column={{ xs: 1, sm: 2, md: 3 }}>
                      {entries.map(([k, v]) => (
                        <Descriptions.Item key={k} label={k}>
                          {typeof v === 'object' ? JSON.stringify(v) : String(v)}
                        </Descriptions.Item>
                      ))}
                    </Descriptions>
                  </div>
                )
              } catch { return null }
            })()}
          </Card>
        </Col>

        {/* Strategy Config (pushed config) */}
        {miner.miner_conf && miner.miner_conf !== 'null' && miner.miner_conf !== '' && (() => {
          try {
            const conf = JSON.parse(miner.miner_conf)
            const entries = Object.entries(conf as Record<string, unknown>).filter(([, v]) => v !== null && v !== undefined && v !== '')
            if (!entries.length) return null
            return (
              <Col span={24}>
                <Card title="策略配置（已推送）" size="small">
                  <Descriptions bordered size="small" column={{ xs: 1, sm: 2, md: 3 }}>
                    {entries.map(([k, v]) => (
                      <Descriptions.Item key={k} label={k}>
                        {typeof v === 'object' ? JSON.stringify(v) : String(v)}
                      </Descriptions.Item>
                    ))}
                  </Descriptions>
                </Card>
              </Col>
            )
          } catch {
            return (
              <Col span={24}>
                <Card title="策略配置（已推送）" size="small">
                  <Descriptions bordered size="small" column={1}>
                    <Descriptions.Item label="配置">
                      <Typography.Text code style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
                        {miner.miner_conf}
                      </Typography.Text>
                    </Descriptions.Item>
                  </Descriptions>
                </Card>
              </Col>
            )
          }
        })()}

        {/* Hashrate Curve */}
        <Col span={24}>
          <Card
            title="算力曲线 (Hashrate Curve)"
            extra={
              <Radio.Group
                value={hashrateHours}
                onChange={(e) => setHashrateHours(e.target.value)}
                options={[
                  { label: '24h', value: 24 },
                  { label: '72h', value: 72 },
                  { label: '7d', value: 168 },
                ]}
              />
            }
          >
            <Spin spinning={hashrateLoading}>
              {!hashrateLoading && chartData.length === 0 ? (
                <div style={{ height: 320, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#999' }}>
                  暂无算力数据（矿机尚未上报或数据已过期）
                </div>
              ) : (
              <div style={{ height: 320 }}>
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={chartData}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="name" tick={{ fontSize: 11 }} />
                    <YAxis tick={{ fontSize: 11 }} label={{ value: 'Hashrate', angle: -90, position: 'insideLeft' }} />
                    <Tooltip
                      formatter={(val: number) => [Number(val).toLocaleString(), '']}
                      labelFormatter={(label) => label}
                    />
                    <Legend />
                    <Area
                      type="monotone"
                      dataKey="ghs5s"
                      name="GHs5s"
                      stroke="#1890ff"
                      fill="#1890ff"
                      fillOpacity={0.3}
                    />
                    <Area
                      type="monotone"
                      dataKey="ghsav"
                      name="GHsAv"
                      stroke="#52c41a"
                      fill="#52c41a"
                      fillOpacity={0.3}
                    />
                  </AreaChart>
                </ResponsiveContainer>
              </div>
              )}
            </Spin>
          </Card>
        </Col>

        {/* Status History */}
        <Col span={24}>
          <Card title="Status History">
            <Table<MinerStatus>
              columns={statusColumns}
              dataSource={statuses}
              rowKey="id"
              loading={statusLoading}
              pagination={{
                current: statusPage,
                pageSize: statusPageSize,
                total: statusTotal,
                showSizeChanger: true,
                showTotal: (t) => `共 ${t} 条记录`,
                onChange: (p, ps) => {
                  setStatusPage(p)
                  setStatusPageSize(ps ?? 20)
                },
              }}
              size="small"
            />
          </Card>
        </Col>

        {/* Events */}
        <Col span={24}>
          <Card title="配置变更记录">
            <Table<MinerEvent>
              columns={eventColumns}
              dataSource={events}
              rowKey="id"
              loading={eventsLoading}
              expandable={{
                expandedRowRender: eventExpandedRowRender,
                rowExpandable: (record) => !!(record.before_conf || record.after_conf),
              }}
              pagination={{
                current: eventsPage,
                pageSize: eventsPageSize,
                total: eventsTotal,
                showSizeChanger: true,
                showTotal: (t) => `共 ${t} 条记录`,
                onChange: (p, ps) => {
                  setEventsPage(p)
                  setEventsPageSize(ps ?? 20)
                },
              }}
              size="small"
            />
          </Card>
        </Col>

        {/* Operations Panel */}
        <Col span={24}>
          <Card title="Operations">
            <Row gutter={[12, 12]}>
              <Col>
                <Popconfirm
                  title="Are you sure you want to reboot this miner?"
                  onConfirm={handleReboot}
                  okText="Yes"
                  cancelText="No"
                >
                  <Button loading={actionLoading}>Reboot</Button>
                </Popconfirm>
              </Col>
              <Col>
                <Popconfirm
                  title="Are you sure you want to reset this miner?"
                  onConfirm={handleReset}
                  okText="Yes"
                  cancelText="No"
                >
                  <Button loading={actionLoading}>Reset</Button>
                </Popconfirm>
              </Col>
              <Col>
                <Popconfirm
                  title="Are you sure you want to kill CGMiner?"
                  onConfirm={handleKillCgminer}
                  okText="Yes"
                  cancelText="No"
                >
                  <Button loading={actionLoading}>Kill CGMiner</Button>
                </Popconfirm>
              </Col>
              <Col>
                <Popconfirm
                  title="Are you sure you want to clear refine?"
                  onConfirm={handleClearRefine}
                  okText="Yes"
                  cancelText="No"
                >
                  <Button loading={actionLoading}>Clear Refine</Button>
                </Popconfirm>
              </Col>
              <Col>
                <Popconfirm
                  title="Are you sure you want to sync time?"
                  onConfirm={handleSyncTime}
                  okText="Yes"
                  cancelText="No"
                >
                  <Button loading={actionLoading}>Sync Time</Button>
                </Popconfirm>
              </Col>
              <Col>
                <Popconfirm
                  title="Are you sure you want to backup this miner?"
                  onConfirm={handleBackup}
                  okText="Yes"
                  cancelText="No"
                >
                  <Button loading={actionLoading}>Backup</Button>
                </Popconfirm>
              </Col>
              <Col>
                <Button onClick={() => setLedModalOpen(true)} loading={actionLoading}>
                  LED Control
                </Button>
              </Col>
              <Col>
                <Button onClick={() => setPasswordModalOpen(true)} loading={actionLoading}>
                  Change Password
                </Button>
              </Col>
              <Col>
                <Button onClick={() => setDiagModalOpen(true)} loading={actionLoading}>
                  Network Diagnostics
                </Button>
              </Col>
              <Col>
                <Button onClick={() => setNetworkModalOpen(true)} loading={actionLoading}>
                  Set Network
                </Button>
              </Col>
              <Col>
                <Button
                  type="dashed"
                  icon={<BugOutlined />}
                  onClick={() => {
                    setDebugResult(null)
                    setDebugModalOpen(true)
                  }}
                >
                  调试
                </Button>
              </Col>
              <Col>
                <Space>
                  <span>Silent Reboot Mode</span>
                  <Switch
                    checked={false}
                    onChange={handleSilentRebootChange}
                    checkedChildren="On"
                    unCheckedChildren="Off"
                  />
                </Space>
              </Col>
              <Col>
                <Space>
                  <span>No-Network Mode</span>
                  <Switch
                    checked={false}
                    onChange={handleNoNetworkChange}
                    checkedChildren="On"
                    unCheckedChildren="Off"
                  />
                </Space>
              </Col>
            </Row>
          </Card>
        </Col>
      </Row>

      {/* LED Control Modal */}
      <Modal
        title="LED Control"
        open={ledModalOpen}
        onOk={handleLedOk}
        onCancel={() => {
          setLedModalOpen(false)
          ledForm.resetFields()
        }}
        confirmLoading={actionLoading}
      >
        <Form form={ledForm} layout="vertical">
          <Form.Item name="type" label="Type" rules={[{ required: true }]}>
            <Select
              placeholder="Select LED mode"
              options={[
                { value: 'on', label: 'On' },
                { value: 'off', label: 'Off' },
                { value: 'auto', label: 'Auto' },
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>

      {/* Change Password Modal */}
      <Modal
        title="Change Password"
        open={passwordModalOpen}
        onOk={handlePasswordOk}
        onCancel={() => {
          setPasswordModalOpen(false)
          passwordForm.resetFields()
        }}
        confirmLoading={actionLoading}
      >
        <Form form={passwordForm} layout="vertical">
          <Form.Item name="cur_password" label="Current Password" rules={[{ required: true }]}>
            <Input.Password placeholder="Current password" />
          </Form.Item>
          <Form.Item name="new_password" label="New Password" rules={[{ required: true }]}>
            <Input.Password placeholder="New password" />
          </Form.Item>
        </Form>
      </Modal>

      {/* Network Diagnostics Modal */}
      <Modal
        title="Network Diagnostics"
        open={diagModalOpen}
        onOk={handleDiagOk}
        onCancel={() => {
          setDiagModalOpen(false)
          diagForm.resetFields()
        }}
        confirmLoading={actionLoading}
      >
        <Form form={diagForm} layout="vertical">
          <Form.Item name="diag_type" label="Diagnostic Type" rules={[{ required: true }]}>
            <Select
              placeholder="Select type"
              options={[
                { value: 'ping', label: 'Ping' },
                { value: 'traceroute', label: 'Traceroute' },
              ]}
            />
          </Form.Item>
          <Form.Item name="diag_address" label="Address" rules={[{ required: true }]}>
            <Input placeholder="e.g. 8.8.8.8 or pool.example.com" />
          </Form.Item>
        </Form>
      </Modal>

      {/* Set Network Modal */}
      <Modal
        title="Set Network"
        open={networkModalOpen}
        onOk={handleNetworkOk}
        onCancel={() => {
          setNetworkModalOpen(false)
          networkForm.resetFields()
        }}
        confirmLoading={actionLoading}
        width={480}
      >
        <Form form={networkForm} layout="vertical">
          <Form.Item name="conf_nettype" label="Network Type">
            <Select
              placeholder="Select network type"
              options={[
                { value: 'dhcp', label: 'DHCP' },
                { value: 'static', label: 'Static' },
              ]}
            />
          </Form.Item>
          <Form.Item name="conf_hostname" label="Hostname">
            <Input placeholder="Hostname" />
          </Form.Item>
          <Form.Item name="conf_ipaddress" label="IP Address">
            <Input placeholder="e.g. 192.168.1.100" />
          </Form.Item>
          <Form.Item name="conf_netmask" label="Netmask">
            <Input placeholder="e.g. 255.255.255.0" />
          </Form.Item>
          <Form.Item name="conf_gateway" label="Gateway">
            <Input placeholder="e.g. 192.168.1.1" />
          </Form.Item>
          <Form.Item name="conf_dns1" label="DNS 1">
            <Input placeholder="e.g. 8.8.8.8" />
          </Form.Item>
          <Form.Item name="conf_dns2" label="DNS 2">
            <Input placeholder="e.g. 8.8.4.4" />
          </Form.Item>
        </Form>
      </Modal>

      {/* Debug Proxy Modal */}
      <Modal
        title={`调试 - ${miner.ip}`}
        open={debugModalOpen}
        onOk={handleDebugOk}
        okText="发送请求"
        cancelText="关闭"
        onCancel={() => {
          setDebugModalOpen(false)
          debugForm.resetFields()
          setDebugResult(null)
        }}
        confirmLoading={debugLoading}
        width={720}
      >
        <Form form={debugForm} layout="vertical" initialValues={{ method: 'POST' }}>
          <Row gutter={12}>
            <Col span={16}>
              <Form.Item name="cgi_path" label="CGI 接口" rules={[{ required: true, message: '请选择或输入 CGI 路径' }]}>
                <Select
                  showSearch
                  allowClear
                  placeholder="选择常用接口或手动输入"
                  options={[
                    { value: 'get_miner_statusV1.cgi', label: '获取矿机状态' },
                    { value: 'get_miner_confV1.cgi', label: '获取矿机配置' },
                    { value: 'get_system_infoV1.cgi', label: '获取系统信息' },
                    { value: 'get_network_infoV1.cgi', label: '获取网络信息' },
                    { value: 'monitor.cgi', label: '系统监控' },
                    { value: 'get_kernel_log.cgi', label: '内核日志' },
                    { value: 'get_kernel_log_file_list.cgi', label: '日志文件列表' },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item name="method" label="Method">
                <Select
                  options={[
                    { value: 'POST', label: 'POST' },
                    { value: 'GET', label: 'GET' },
                  ]}
                />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item name="timeout" label="超时 (秒)">
            <Input type="number" placeholder="默认 30 秒" />
          </Form.Item>
          <Form.Item name="body" label="Payload">
            <Input.TextArea
              rows={4}
              placeholder={'JSON 或 Form 格式，例如:\n{"pool1": "stratum+tcp://..."}\n或\npool1=stratum%2Btcp%3A%2F%2F...'}
              style={{ fontFamily: 'monospace', fontSize: 12 }}
            />
          </Form.Item>
        </Form>

        {debugLoading && (
          <div style={{ textAlign: 'center', padding: 24 }}>
            <Spin tip="正在请求矿机..." />
          </div>
        )}

        {debugResult && (
          <div style={{ marginTop: 16 }}>
            <Card
              size="small"
              title={
                <Space>
                  <span>响应结果</span>
                  <Tag color={debugResult.status_code === 200 ? 'green' : 'red'}>
                    {String(debugResult.status_code || 'N/A')}
                  </Tag>
                  <Tag>{String(debugResult.elapsed_ms ?? '-')}ms</Tag>
                </Space>
              }
            >
              <Descriptions size="small" column={1} bordered>
                <Descriptions.Item label="请求 URL">{String(debugResult.request_url ?? '-')}</Descriptions.Item>
                <Descriptions.Item label="请求方法">{String(debugResult.request_method ?? '-')}</Descriptions.Item>
                {debugResult.request_body && (
                  <Descriptions.Item label="请求体">
                    <Typography.Text code style={{ fontSize: 12, wordBreak: 'break-all' }}>{String(debugResult.request_body)}</Typography.Text>
                  </Descriptions.Item>
                )}
                {debugResult.error && (
                  <Descriptions.Item label="错误">
                    <Typography.Text type="danger">{String(debugResult.error)}</Typography.Text>
                  </Descriptions.Item>
                )}
              </Descriptions>
              <div style={{ marginTop: 12 }}>
                <div style={{ fontWeight: 500, marginBottom: 4 }}>响应体</div>
                <Input.TextArea
                  value={(() => {
                    const body = String(debugResult.response_body ?? '')
                    try {
                      return JSON.stringify(JSON.parse(body), null, 2)
                    } catch {
                      return body
                    }
                  })()}
                  readOnly
                  autoSize={{ minRows: 6, maxRows: 20 }}
                  style={{ fontFamily: 'monospace', fontSize: 12, backgroundColor: '#fafafa' }}
                />
              </div>
              {debugResult.response_headers && typeof debugResult.response_headers === 'object' && (
                <div style={{ marginTop: 12 }}>
                  <div style={{ fontWeight: 500, marginBottom: 4 }}>响应头</div>
                  <Input.TextArea
                    value={JSON.stringify(debugResult.response_headers, null, 2)}
                    readOnly
                    autoSize={{ minRows: 2, maxRows: 8 }}
                    style={{ fontFamily: 'monospace', fontSize: 12, backgroundColor: '#fafafa' }}
                  />
                </div>
              )}
            </Card>
          </div>
        )}
      </Modal>
    </div>
  )
}
