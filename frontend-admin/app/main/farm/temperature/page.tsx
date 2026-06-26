'use client'

import { useState, useMemo } from 'react'
import { useQuery } from '@tanstack/react-query'
import {
  Table, Select, Card, Row, Col, Statistic, Tag, Progress, Space, Input, Tooltip,
} from 'antd'
import {
  FireOutlined, CheckCircleOutlined, WarningOutlined,
  ExclamationCircleOutlined, QuestionCircleOutlined,
} from '@ant-design/icons'
import { farmApi } from '@/lib/farm-api'

const tempLevelConfig: Record<string, { color: string; text: string; bgColor: string }> = {
  normal: { color: '#52c41a', text: '正常 <65°C', bgColor: '#f6ffed' },
  warm: { color: '#faad14', text: '偏高 65-75°C', bgColor: '#fffbe6' },
  hot: { color: '#ff7a45', text: '过高 75-85°C', bgColor: '#fff2e8' },
  critical: { color: '#ff4d4f', text: '危险 >85°C', bgColor: '#fff1f0' },
  unknown: { color: '#d9d9d9', text: '未知', bgColor: '#fafafa' },
}

export default function TemperaturePage() {
  const [farmFilter, setFarmFilter] = useState<number | undefined>()
  const [search, setSearch] = useState('')
  const [levelFilter, setLevelFilter] = useState<string>('')

  const { data: farmsData } = useQuery({
    queryKey: ['farms'],
    queryFn: () => farmApi.listFarms(),
  })

  const { data: tempData, isLoading } = useQuery({
    queryKey: ['temperature', farmFilter],
    queryFn: () => farmApi.getTemperatureOverview({ farm_id: farmFilter }),
    refetchInterval: 60000,
  })

  const farms = farmsData?.data?.data || []
  const miners = tempData?.data?.data?.miners || []
  const dist = tempData?.data?.data?.distribution || {}

  const total = (dist.normal || 0) + (dist.warm || 0) + (dist.hot || 0) + (dist.critical || 0) + (dist.unknown || 0)

  const filteredMiners = useMemo(() => {
    let list = miners
    if (search) {
      const s = search.toLowerCase()
      list = list.filter((m: any) =>
        m.ip?.toLowerCase().includes(s) ||
        m.hostname?.toLowerCase().includes(s) ||
        m.miner_type?.toLowerCase().includes(s)
      )
    }
    if (levelFilter) {
      list = list.filter((m: any) => m.temp_level === levelFilter)
    }
    return list.sort((a: any, b: any) => (b.max_temp || 0) - (a.max_temp || 0))
  }, [miners, search, levelFilter])

  const columns = [
    {
      title: 'IP',
      dataIndex: 'ip',
      key: 'ip',
      width: 140,
    },
    {
      title: '主机名 / Hostname',
      dataIndex: 'hostname',
      key: 'hostname',
      width: 140,
      ellipsis: true,
    },
    {
      title: '型号 / Model',
      dataIndex: 'miner_type',
      key: 'miner_type',
      width: 140,
      ellipsis: true,
    },
    {
      title: '最高温度 / Max Temp',
      dataIndex: 'max_temp',
      key: 'max_temp',
      width: 160,
      sorter: (a: any, b: any) => (a.max_temp || 0) - (b.max_temp || 0),
      defaultSortOrder: 'descend' as const,
      render: (temp: number, record: any) => {
        if (!temp && record.temp_level === 'unknown') {
          return <Tag color="default">N/A</Tag>
        }
        const cfg = tempLevelConfig[record.temp_level] || tempLevelConfig.unknown
        return (
          <Space>
            <span style={{
              fontWeight: 'bold',
              fontSize: 16,
              color: cfg.color,
            }}>
              {temp.toFixed(1)}°C
            </span>
            <Progress
              percent={Math.min(temp / 100 * 100, 100)}
              showInfo={false}
              size="small"
              strokeColor={cfg.color}
              style={{ width: 60, margin: 0 }}
            />
          </Space>
        )
      },
    },
    {
      title: '温度等级 / Level',
      dataIndex: 'temp_level',
      key: 'temp_level',
      width: 120,
      render: (level: string) => {
        const cfg = tempLevelConfig[level] || tempLevelConfig.unknown
        return <Tag color={cfg.color}>{cfg.text.split(' ')[0]}</Tag>
      },
    },
    {
      title: '算力 / Hashrate',
      dataIndex: 'ghsav',
      key: 'ghsav',
      width: 130,
      render: (v: number) => v > 0 ? `${v.toFixed(2)} GH/s` : '-',
    },
    {
      title: '功率 / Power',
      dataIndex: 'power',
      key: 'power',
      width: 100,
      render: (v: string) => v || '-',
    },
  ]

  return (
    <div>
      <h2 style={{ marginBottom: 16 }}>温度监控 / Temperature Monitor</h2>

      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={5}>
          <Card
            style={{ borderLeft: `4px solid ${tempLevelConfig.normal.color}` }}
            hoverable
            onClick={() => setLevelFilter(levelFilter === 'normal' ? '' : 'normal')}
          >
            <Statistic
              title="正常 / Normal"
              value={dist.normal || 0}
              suffix={`/ ${total}`}
              prefix={<CheckCircleOutlined style={{ color: tempLevelConfig.normal.color }} />}
              valueStyle={levelFilter === 'normal' ? { color: tempLevelConfig.normal.color } : undefined}
            />
          </Card>
        </Col>
        <Col span={5}>
          <Card
            style={{ borderLeft: `4px solid ${tempLevelConfig.warm.color}` }}
            hoverable
            onClick={() => setLevelFilter(levelFilter === 'warm' ? '' : 'warm')}
          >
            <Statistic
              title="偏高 / Warm"
              value={dist.warm || 0}
              suffix={`/ ${total}`}
              prefix={<WarningOutlined style={{ color: tempLevelConfig.warm.color }} />}
              valueStyle={levelFilter === 'warm' ? { color: tempLevelConfig.warm.color } : undefined}
            />
          </Card>
        </Col>
        <Col span={5}>
          <Card
            style={{ borderLeft: `4px solid ${tempLevelConfig.hot.color}` }}
            hoverable
            onClick={() => setLevelFilter(levelFilter === 'hot' ? '' : 'hot')}
          >
            <Statistic
              title="过高 / Hot"
              value={dist.hot || 0}
              suffix={`/ ${total}`}
              prefix={<FireOutlined style={{ color: tempLevelConfig.hot.color }} />}
              valueStyle={levelFilter === 'hot' ? { color: tempLevelConfig.hot.color } : undefined}
            />
          </Card>
        </Col>
        <Col span={5}>
          <Card
            style={{ borderLeft: `4px solid ${tempLevelConfig.critical.color}` }}
            hoverable
            onClick={() => setLevelFilter(levelFilter === 'critical' ? '' : 'critical')}
          >
            <Statistic
              title="危险 / Critical"
              value={dist.critical || 0}
              suffix={`/ ${total}`}
              prefix={<ExclamationCircleOutlined style={{ color: tempLevelConfig.critical.color }} />}
              valueStyle={levelFilter === 'critical' ? { color: tempLevelConfig.critical.color } : undefined}
            />
          </Card>
        </Col>
        <Col span={4}>
          <Card
            style={{ borderLeft: `4px solid ${tempLevelConfig.unknown.color}` }}
            hoverable
            onClick={() => setLevelFilter(levelFilter === 'unknown' ? '' : 'unknown')}
          >
            <Statistic
              title="未知 / Unknown"
              value={dist.unknown || 0}
              suffix={`/ ${total}`}
              prefix={<QuestionCircleOutlined />}
              valueStyle={levelFilter === 'unknown' ? { color: '#999' } : undefined}
            />
          </Card>
        </Col>
      </Row>

      <Space style={{ marginBottom: 16 }}>
        <Select
          value={farmFilter}
          onChange={v => setFarmFilter(v)}
          style={{ width: 200 }}
          placeholder="全部矿场 / All Farms"
          allowClear
        >
          {farms.map((f: any) => (
            <Select.Option key={f.id} value={f.id}>{f.name}</Select.Option>
          ))}
        </Select>
        <Input.Search
          placeholder="搜索 IP/主机名/型号"
          style={{ width: 250 }}
          value={search}
          onChange={e => setSearch(e.target.value)}
          allowClear
        />
        {levelFilter && (
          <Tag closable onClose={() => setLevelFilter('')} color={tempLevelConfig[levelFilter]?.color}>
            筛选: {tempLevelConfig[levelFilter]?.text.split(' ')[0]}
          </Tag>
        )}
      </Space>

      <Table
        dataSource={filteredMiners}
        columns={columns}
        rowKey="miner_id"
        loading={isLoading}
        pagination={{ pageSize: 50, showSizeChanger: true, showTotal: (t) => `共 ${t} 台` }}
        rowClassName={(record: any) => {
          const cfg = tempLevelConfig[record.temp_level]
          return cfg ? '' : ''
        }}
        size="middle"
      />
    </div>
  )
}
