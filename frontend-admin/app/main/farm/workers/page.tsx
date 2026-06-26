'use client'

import { useEffect, useState } from 'react'
import {
  Card,
  Table,
  Tag,
  Spin,
  Typography,
  Progress,
  Row,
  Col,
  Statistic,
  Input,
} from 'antd'
import { SearchOutlined, ThunderboltOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { farmApi } from '@/lib/farm-api'

const { Title, Text } = Typography

interface WorkerStat {
  worker: string
  total: number
  online: number
  offline: number
}

interface FarmWorkerSummary {
  farm_id: number
  farm_name: string
  farm_code: string
  total: number
  online: number
  workers: WorkerStat[]
}

export default function WorkerDashboardPage() {
  const [loading, setLoading] = useState(true)
  const [data, setData] = useState<FarmWorkerSummary[]>([])
  const [search, setSearch] = useState('')

  useEffect(() => {
    let mounted = true
    const load = async () => {
      try {
        const res = await farmApi.getDashboardWorkers()
        if (mounted) setData(res.data?.data ?? [])
      } catch {
        if (mounted) setData([])
      } finally {
        if (mounted) setLoading(false)
      }
    }
    load()
    return () => { mounted = false }
  }, [])

  const workerColumns: ColumnsType<WorkerStat> = [
    {
      title: '矿工名',
      dataIndex: 'worker',
      key: 'worker',
      render: (v: string) => (
        <Text code style={{ fontSize: 13 }}>{v}</Text>
      ),
    },
    {
      title: '矿机数',
      dataIndex: 'total',
      key: 'total',
      width: 90,
      sorter: (a, b) => a.total - b.total,
      defaultSortOrder: 'descend',
    },
    {
      title: '在线',
      dataIndex: 'online',
      key: 'online',
      width: 80,
      render: (v: number) => <Tag color="success">{v}</Tag>,
    },
    {
      title: '离线',
      dataIndex: 'offline',
      key: 'offline',
      width: 80,
      render: (v: number) => v > 0 ? <Tag color="error">{v}</Tag> : <Tag color="default">{v}</Tag>,
    },
    {
      title: '在线率',
      key: 'rate',
      width: 160,
      render: (_: unknown, row: WorkerStat) => {
        const rate = row.total > 0 ? Math.round((row.online / row.total) * 100) : 0
        return (
          <Progress
            percent={rate}
            size="small"
            strokeColor={rate >= 80 ? '#52c41a' : rate >= 50 ? '#faad14' : '#ff4d4f'}
            format={(p) => `${p}%`}
          />
        )
      },
    },
  ]

  const filtered = data.filter((farm) => {
    if (!search) return true
    const q = search.toLowerCase()
    return (
      farm.farm_name.toLowerCase().includes(q) ||
      farm.farm_code.toLowerCase().includes(q) ||
      farm.workers.some((w) => w.worker.toLowerCase().includes(q))
    )
  })

  // global stats
  const totalFarms = data.length
  const totalMiners = data.reduce((s, f) => s + f.total, 0)
  const totalOnline = data.reduce((s, f) => s + f.online, 0)
  const totalWorkers = new Set(
    data.flatMap((f) => f.workers.map((w) => w.worker)).filter((w) => w !== '(未配置)')
  ).size

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: 300 }}>
        <Spin size="large" />
      </div>
    )
  }

  return (
    <div>
      <Title level={4}>矿工分布总览</Title>

      {/* 全局概览 */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={12} sm={6}>
          <Card size="small">
            <Statistic title="矿场数" value={totalFarms} prefix={<ThunderboltOutlined />} />
          </Card>
        </Col>
        <Col xs={12} sm={6}>
          <Card size="small">
            <Statistic title="矿工名（去重）" value={totalWorkers} />
          </Card>
        </Col>
        <Col xs={12} sm={6}>
          <Card size="small">
            <Statistic title="矿机总数" value={totalMiners} />
          </Card>
        </Col>
        <Col xs={12} sm={6}>
          <Card size="small">
            <Statistic
              title="在线矿机"
              value={totalOnline}
              suffix={<Text type="secondary" style={{ fontSize: 14 }}>/ {totalMiners}</Text>}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
      </Row>

      {/* 搜索 */}
      <Input
        placeholder="搜索矿场名 / 矿工名"
        prefix={<SearchOutlined />}
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        allowClear
        style={{ marginBottom: 16, maxWidth: 360 }}
      />

      {/* 每个矿场一张卡片 */}
      <Row gutter={[16, 16]}>
        {filtered.map((farm) => {
          const onlineRate = farm.total > 0 ? Math.round((farm.online / farm.total) * 100) : 0
          const workerRows = farm.workers.filter((w) => {
            if (!search) return true
            return w.worker.toLowerCase().includes(search.toLowerCase())
          })
          return (
            <Col key={farm.farm_id} xs={24} xl={12}>
              <Card
                size="small"
                title={
                  <Row justify="space-between" align="middle">
                    <Col>
                      <Text strong>{farm.farm_name}</Text>
                      <Text type="secondary" style={{ marginLeft: 8, fontSize: 12 }}>
                        {farm.farm_code}
                      </Text>
                    </Col>
                    <Col>
                      <Tag color={onlineRate >= 80 ? 'success' : onlineRate >= 50 ? 'warning' : 'error'}>
                        {farm.online} / {farm.total} 在线
                      </Tag>
                    </Col>
                  </Row>
                }
              >
                <Table<WorkerStat>
                  size="small"
                  pagination={workerRows.length > 10 ? { pageSize: 10, size: 'small', showSizeChanger: false } : false}
                  rowKey="worker"
                  dataSource={workerRows}
                  columns={workerColumns}
                  locale={{ emptyText: '该矿场暂无已配置矿工' }}
                />
              </Card>
            </Col>
          )
        })}
        {filtered.length === 0 && (
          <Col span={24}>
            <Card>
              <Text type="secondary">暂无数据</Text>
            </Card>
          </Col>
        )}
      </Row>
    </div>
  )
}
