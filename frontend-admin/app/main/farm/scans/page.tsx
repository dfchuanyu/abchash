'use client'

import { useState, useEffect, useCallback } from 'react'
import {
  Table,
  Button,
  Select,
  Modal,
  Tag,
  Space,
  message,
  Typography,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { farmApi } from '@/lib/farm-api'
import dayjs from 'dayjs'

const { Title } = Typography

interface Farm {
  id: number
  name: string
  code: string
}

interface ScanTask {
  id: number
  farm_id: number
  status: string
  created_at: string
  updated_at: string
}

interface ScanResult {
  id: number
  scan_task_id: number
  ip: string
  mac: string
  brand: string
  miner_type: string
  hostname: string
  status: string
  error_msg: string
  created_at: string
}

const STATUS_COLORS: Record<string, string> = {
  running: 'processing',
  completed: 'success',
  pending: 'default',
  failed: 'error',
}

export default function ScanTasksPage() {
  const [loading, setLoading] = useState(true)
  const [farms, setFarms] = useState<Farm[]>([])
  const [tasks, setTasks] = useState<ScanTask[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [farmId, setFarmId] = useState<number | undefined>(undefined)

  const [detailOpen, setDetailOpen] = useState(false)
  const [detailTask, setDetailTask] = useState<ScanTask | null>(null)
  const [detailResults, setDetailResults] = useState<ScanResult[]>([])
  const [detailLoading, setDetailLoading] = useState(false)

  const fetchFarms = useCallback(async () => {
    try {
      const res = await farmApi.listFarms()
      setFarms((res.data as { data?: Farm[] })?.data ?? [])
    } catch {
      setFarms([])
    }
  }, [])

  const fetchTasks = useCallback(async () => {
    setLoading(true)
    try {
      const res = await farmApi.listScanTasks({
        farm_id: farmId,
        page,
        page_size: pageSize,
      })
      const payload = res.data as { data?: ScanTask[]; total?: number }
      setTasks(payload?.data ?? [])
      setTotal(payload?.total ?? 0)
    } catch {
      setTasks([])
      message.error('Failed to load scan tasks')
    } finally {
      setLoading(false)
    }
  }, [farmId, page, pageSize])

  useEffect(() => { fetchFarms() }, [fetchFarms])
  useEffect(() => { fetchTasks() }, [fetchTasks])

  const farmNameMap = new Map(farms.map(f => [f.id, `${f.name} (${f.code})`]))

  const handleViewDetail = async (task: ScanTask) => {
    setDetailTask(task)
    setDetailOpen(true)
    setDetailLoading(true)
    try {
      const res = await farmApi.getScanTask(task.id)
      const payload = res.data as { results?: ScanResult[] }
      setDetailResults(payload?.results ?? [])
    } catch {
      setDetailResults([])
      message.error('Failed to load scan results')
    } finally {
      setDetailLoading(false)
    }
  }

  const taskColumns: ColumnsType<ScanTask> = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 80 },
    {
      title: 'Farm',
      dataIndex: 'farm_id',
      key: 'farm_id',
      width: 180,
      render: (id: number) => farmNameMap.get(id) || `#${id}`,
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      width: 120,
      render: (s: string) => <Tag color={STATUS_COLORS[s] ?? 'default'}>{s}</Tag>,
    },
    {
      title: 'Created At',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-',
    },
    {
      title: 'Updated At',
      dataIndex: 'updated_at',
      key: 'updated_at',
      width: 180,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-',
    },
    {
      title: 'Actions',
      key: 'actions',
      width: 100,
      render: (_: unknown, record: ScanTask) => (
        <Button type="link" size="small" onClick={() => handleViewDetail(record)}>
          View Results
        </Button>
      ),
    },
  ]

  const resultColumns: ColumnsType<ScanResult> = [
    { title: 'IP', dataIndex: 'ip', key: 'ip', width: 130 },
    { title: 'MAC', dataIndex: 'mac', key: 'mac', width: 150, render: (v: string) => v || '-' },
    { title: 'Brand', dataIndex: 'brand', key: 'brand', width: 100, render: (v: string) => v || '-' },
    { title: 'Miner Type', dataIndex: 'miner_type', key: 'miner_type', width: 130, render: (v: string) => v || '-' },
    { title: 'Hostname', dataIndex: 'hostname', key: 'hostname', width: 130, render: (v: string) => v || '-' },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (s: string) => {
        const color = s === 'found' ? 'green' : s === 'error' ? 'red' : 'default'
        return <Tag color={color}>{s || 'unknown'}</Tag>
      },
    },
    {
      title: 'Error',
      dataIndex: 'error_msg',
      key: 'error_msg',
      ellipsis: true,
      render: (v: string) => v || '-',
    },
    {
      title: 'Time',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 170,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '-',
    },
  ]

  return (
    <div>
      <Title level={4}>Scan Tasks</Title>

      <Space style={{ marginBottom: 16 }}>
        <Select
          placeholder="Select Farm"
          allowClear
          style={{ width: 220 }}
          value={farmId}
          onChange={(v) => { setFarmId(v ?? undefined); setPage(1) }}
          options={farms.map(f => ({ value: f.id, label: `${f.name} (${f.code})` }))}
        />
        <Button onClick={fetchTasks} loading={loading}>Refresh</Button>
      </Space>

      <Table<ScanTask>
        columns={taskColumns}
        dataSource={tasks}
        rowKey="id"
        loading={loading}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          showTotal: (t) => `Total ${t} items`,
          onChange: (p, ps) => { setPage(p); setPageSize(ps ?? 20) },
        }}
      />

      <Modal
        title={`Scan Task #${detailTask?.id ?? ''} - Results`}
        open={detailOpen}
        onCancel={() => setDetailOpen(false)}
        footer={null}
        width={900}
      >
        <Table<ScanResult>
          columns={resultColumns}
          dataSource={detailResults}
          rowKey="id"
          loading={detailLoading}
          size="small"
          scroll={{ x: 800 }}
          pagination={{ pageSize: 50 }}
        />
      </Modal>
    </div>
  )
}
