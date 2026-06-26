'use client'

import { useState, useEffect, useCallback } from 'react'
import {
  Card,
  Table,
  Tag,
  Button,
  Space,
  Statistic,
  Row,
  Col,
  Select,
  Input,
  message,
  Modal,
  Typography,
  Descriptions,
  Tooltip,
} from 'antd'
import {
  WalletOutlined,
  SwapOutlined,
  CheckCircleOutlined,
  ClockCircleOutlined,
  SearchOutlined,
  ReloadOutlined,
  CopyOutlined,
} from '@ant-design/icons'
import { adminApi } from '@/lib/api'

const { Text } = Typography

interface HDOverview {
  total_addresses: number
  swept_addresses: number
  unswept_addresses: number
  total_detected: number
  total_swept: number
  hot_wallets: Record<string, string>
}

interface DepositAddress {
  id: number
  source: string
  recharge_order_id: number
  order_payment_id: number
  currency: string
  network: string
  address: string
  derivation_path: string
  derivation_index: number
  detected_tx_hash: string
  detected_amount: number
  swept: boolean
  swept_tx_hash: string
  created_at: string
}

export default function HDWalletPage() {
  const [overview, setOverview] = useState<HDOverview | null>(null)
  const [addresses, setAddresses] = useState<DepositAddress[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [sweeping, setSweeping] = useState<number | null>(null)
  const [filters, setFilters] = useState({
    source: '',
    currency: '',
    network: '',
    swept: '',
    address: '',
    page: 1,
    page_size: 20,
  })

  const fetchOverview = useCallback(async () => {
    try {
      const res = await adminApi.getHDOverview()
      setOverview(res.data.data)
    } catch (err: any) {
      message.error('获取概览失败')
    }
  }, [])

  const fetchAddresses = useCallback(async () => {
    setLoading(true)
    try {
      const params: any = { ...filters }
      Object.keys(params).forEach((k) => {
        if (params[k] === '' || params[k] === undefined) delete params[k]
      })
      const res = await adminApi.listHDAddresses(params)
      setAddresses(res.data.data || [])
      setTotal(res.data.total || 0)
    } catch (err: any) {
      message.error('获取地址列表失败')
    } finally {
      setLoading(false)
    }
  }, [filters])

  useEffect(() => {
    fetchOverview()
  }, [fetchOverview])

  useEffect(() => {
    fetchAddresses()
  }, [fetchAddresses])

  const handleSweep = async (id: number) => {
    Modal.confirm({
      title: '确认归集',
      content: '将该地址的资金归集到热钱包，确认继续？',
      onOk: async () => {
        setSweeping(id)
        try {
          const res = await adminApi.sweepAddress(id)
          message.success(`归集成功，TxHash: ${res.data.tx_hash}`)
          fetchAddresses()
          fetchOverview()
        } catch (err: any) {
          message.error(err.response?.data?.error || '归集失败')
        } finally {
          setSweeping(null)
        }
      },
    })
  }

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text)
    message.success('已复制')
  }

  const sourceLabels: Record<string, { text: string; color: string }> = {
    recharge: { text: '余额充值', color: 'blue' },
    order: { text: '订单支付', color: 'green' },
    electricity: { text: '电费充值', color: 'orange' },
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 60,
    },
    {
      title: '来源',
      dataIndex: 'source',
      width: 100,
      render: (v: string) => {
        const s = sourceLabels[v] || { text: v, color: 'default' }
        return <Tag color={s.color}>{s.text}</Tag>
      },
    },
    {
      title: '币种/网络',
      width: 140,
      render: (_: any, r: DepositAddress) => (
        <Space direction="vertical" size={0}>
          <Text strong>{r.currency}</Text>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {r.network}
          </Text>
        </Space>
      ),
    },
    {
      title: '地址',
      dataIndex: 'address',
      ellipsis: true,
      render: (v: string) => (
        <Space>
          <Tooltip title={v}>
            <Text copyable={{ text: v }} style={{ maxWidth: 180 }} ellipsis>
              {v}
            </Text>
          </Tooltip>
        </Space>
      ),
    },
    {
      title: '派生路径',
      dataIndex: 'derivation_path',
      width: 160,
      render: (v: string) => <Text code>{v || '-'}</Text>,
    },
    {
      title: '检测金额',
      dataIndex: 'detected_amount',
      width: 120,
      render: (v: number) =>
        v > 0 ? <Text type="success">{v.toFixed(8)}</Text> : <Text type="secondary">-</Text>,
    },
    {
      title: '归集状态',
      dataIndex: 'swept',
      width: 100,
      render: (v: boolean, r: DepositAddress) =>
        v ? (
          <Tooltip title={r.swept_tx_hash}>
            <Tag icon={<CheckCircleOutlined />} color="success">
              已归集
            </Tag>
          </Tooltip>
        ) : r.detected_amount > 0 ? (
          <Tag icon={<ClockCircleOutlined />} color="warning">
            待归集
          </Tag>
        ) : (
          <Tag>等待入账</Tag>
        ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 160,
      render: (v: string) => v ? new Date(v).toLocaleString('zh-CN') : '-',
    },
    {
      title: '操作',
      width: 100,
      render: (_: any, r: DepositAddress) =>
        !r.swept && r.detected_amount > 0 ? (
          <Button
            type="primary"
            size="small"
            icon={<SwapOutlined />}
            loading={sweeping === r.id}
            onClick={() => handleSweep(r.id)}
          >
            归集
          </Button>
        ) : null,
    },
  ]

  return (
    <div style={{ padding: 24 }}>
      <h2 style={{ marginBottom: 24 }}>
        <WalletOutlined /> HD 钱包管理
      </h2>

      {overview && (
        <>
          <Row gutter={16} style={{ marginBottom: 24 }}>
            <Col span={6}>
              <Card>
                <Statistic title="总派生地址数" value={overview.total_addresses} />
              </Card>
            </Col>
            <Col span={6}>
              <Card>
                <Statistic
                  title="待归集"
                  value={overview.unswept_addresses}
                  valueStyle={{ color: overview.unswept_addresses > 0 ? '#faad14' : '#52c41a' }}
                />
              </Card>
            </Col>
            <Col span={6}>
              <Card>
                <Statistic title="已归集" value={overview.swept_addresses} valueStyle={{ color: '#52c41a' }} />
              </Card>
            </Col>
            <Col span={6}>
              <Card>
                <Statistic
                  title="已归集 / 已检测 (USD)"
                  value={`${overview.total_swept.toFixed(2)} / ${overview.total_detected.toFixed(2)}`}
                />
              </Card>
            </Col>
          </Row>

          <Card title="热钱包地址" size="small" style={{ marginBottom: 24 }}>
            <Descriptions column={1} size="small">
              {Object.entries(overview.hot_wallets).map(([chain, addr]) => (
                <Descriptions.Item key={chain} label={chain}>
                  {addr ? (
                    <Space>
                      <Text code>{addr}</Text>
                      <Button
                        type="text"
                        size="small"
                        icon={<CopyOutlined />}
                        onClick={() => copyToClipboard(addr)}
                      />
                    </Space>
                  ) : (
                    <Text type="danger">未配置（请设置环境变量 HOT_WALLET_{chain}）</Text>
                  )}
                </Descriptions.Item>
              ))}
            </Descriptions>
          </Card>
        </>
      )}

      <Card
        title="派生地址列表"
        extra={
          <Button icon={<ReloadOutlined />} onClick={() => { fetchAddresses(); fetchOverview() }}>
            刷新
          </Button>
        }
      >
        <Space style={{ marginBottom: 16 }} wrap>
          <Select
            placeholder="来源"
            allowClear
            style={{ width: 130 }}
            value={filters.source || undefined}
            onChange={(v) => setFilters((f) => ({ ...f, source: v || '', page: 1 }))}
            options={[
              { value: 'recharge', label: '余额充值' },
              { value: 'order', label: '订单支付' },
              { value: 'electricity', label: '电费充值' },
            ]}
          />
          <Select
            placeholder="币种"
            allowClear
            style={{ width: 100 }}
            value={filters.currency || undefined}
            onChange={(v) => setFilters((f) => ({ ...f, currency: v || '', page: 1 }))}
            options={[
              { value: 'USDT', label: 'USDT' },
              { value: 'USDC', label: 'USDC' },
              { value: 'BTC', label: 'BTC' },
              { value: 'ETH', label: 'ETH' },
            ]}
          />
          <Select
            placeholder="归集状态"
            allowClear
            style={{ width: 120 }}
            value={filters.swept || undefined}
            onChange={(v) => setFilters((f) => ({ ...f, swept: v || '', page: 1 }))}
            options={[
              { value: 'true', label: '已归集' },
              { value: 'false', label: '未归集' },
            ]}
          />
          <Input
            placeholder="搜索地址"
            prefix={<SearchOutlined />}
            style={{ width: 240 }}
            value={filters.address}
            onChange={(e) => setFilters((f) => ({ ...f, address: e.target.value, page: 1 }))}
            allowClear
          />
        </Space>

        <Table
          columns={columns}
          dataSource={addresses}
          rowKey="id"
          loading={loading}
          pagination={{
            current: filters.page,
            pageSize: filters.page_size,
            total,
            showSizeChanger: true,
            showTotal: (t) => `共 ${t} 条`,
            onChange: (page, pageSize) =>
              setFilters((f) => ({ ...f, page, page_size: pageSize })),
          }}
          scroll={{ x: 1200 }}
          size="middle"
        />
      </Card>
    </div>
  )
}
