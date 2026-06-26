'use client'

import { useState, useEffect, useCallback } from 'react'
import {
  Card,
  Form,
  Input,
  Select,
  Button,
  Row,
  Col,
  Descriptions,
  Tag,
  Space,
  Spin,
  Typography,
  message,
  Divider,
} from 'antd'
import {
  SendOutlined,
  ClearOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons'
import { farmApi } from '@/lib/farm-api'

const { Title, Text } = Typography

interface Farm {
  id: number
  name: string
  code: string
  location: string
}

interface Brand {
  id: number
  code: string
  name: string
  auth_type: string
  api_protocol: string
  default_user: string
  default_pass: string
  default_port: number
  status: string
}

interface DebugResult {
  debug_id: string
  request_url: string
  request_method: string
  request_body: string
  status_code: number
  response_headers: Record<string, string>
  response_body: string
  elapsed_ms: number
  error?: string
}

const CGI_PRESETS: Record<string, { value: string; label: string }[]> = {
  _default: [
    { value: 'get_miner_statusV1.cgi', label: '获取矿机状态' },
    { value: 'get_miner_confV1.cgi', label: '获取矿机配置' },
    { value: 'get_system_infoV1.cgi', label: '获取系统信息' },
    { value: 'get_network_infoV1.cgi', label: '获取网络信息' },
    { value: 'monitor.cgi', label: '系统监控' },
    { value: 'get_kernel_log.cgi', label: '内核日志' },
    { value: 'get_kernel_log_file_list.cgi', label: '日志文件列表' },
  ],
}

export default function FarmDebugPage() {
  const [farms, setFarms] = useState<Farm[]>([])
  const [brands, setBrands] = useState<Brand[]>([])
  const [selectedBrand, setSelectedBrand] = useState<Brand | null>(null)
  const [farmsLoading, setFarmsLoading] = useState(true)
  const [debugLoading, setDebugLoading] = useState(false)
  const [result, setResult] = useState<DebugResult | null>(null)
  const [history, setHistory] = useState<DebugResult[]>([])
  const [form] = Form.useForm()

  const fetchData = useCallback(async () => {
    try {
      const [farmsRes, brandsRes] = await Promise.all([
        farmApi.listFarms(),
        farmApi.listBrands({ status: 'active' }),
      ])
      setFarms(farmsRes.data?.data ?? [])
      setBrands(brandsRes.data?.data ?? [])
    } catch {
      message.error('加载数据失败')
    } finally {
      setFarmsLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchData()
  }, [fetchData])

  const handleBrandChange = (brandCode: string) => {
    const brand = brands.find((b) => b.code === brandCode) ?? null
    setSelectedBrand(brand)
    if (brand) {
      form.setFieldsValue({
        username: brand.default_user || '',
        password: brand.default_pass || '',
        auth_type: brand.auth_type || 'digest',
        port: brand.default_port || undefined,
      })
    }
  }

  const getCgiOptions = () => {
    if (selectedBrand?.code && CGI_PRESETS[selectedBrand.code]) {
      return CGI_PRESETS[selectedBrand.code]
    }
    return CGI_PRESETS._default
  }

  const handleSubmit = async () => {
    const vals = await form.validateFields()
    try {
      setDebugLoading(true)
      setResult(null)

      const payload: Record<string, unknown> = {
        ip: vals.ip,
        farm_code: vals.farm_code,
        cgi_path: vals.cgi_path,
        method: vals.method || 'POST',
      }

      if (vals.body?.trim()) {
        payload.body = vals.body.trim()
      }
      if (vals.timeout) {
        payload.timeout = Number(vals.timeout)
      }
      if (vals.username) payload.username = vals.username
      if (vals.password) payload.password = vals.password
      if (vals.auth_type) payload.auth_type = vals.auth_type
      if (vals.port) payload.port = Number(vals.port)

      const res = await farmApi.debugMinerDirect(payload)
      const data = res.data?.data as DebugResult
      setResult(data)
      if (data) {
        setHistory((prev) => [data, ...prev].slice(0, 20))
      }
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      message.error(msg || '调试请求失败，请检查矿场 Agent 是否在线')
    } finally {
      setDebugLoading(false)
    }
  }

  const handleClear = () => {
    setResult(null)
    form.resetFields(['cgi_path', 'method', 'timeout', 'body', 'username', 'password', 'auth_type', 'port'])
  }

  const formatBody = (body: string) => {
    try {
      return JSON.stringify(JSON.parse(body), null, 2)
    } catch {
      return body
    }
  }

  return (
    <div>
      <Title level={4} style={{ marginBottom: 24 }}>
        <ThunderboltOutlined style={{ marginRight: 8 }} />
        矿机调试
      </Title>

      <Row gutter={16}>
        {/* Left: Request */}
        <Col xs={24} lg={10}>
          <Card title="请求配置" size="small">
            <Form form={form} layout="vertical" initialValues={{ method: 'POST' }}>
              <Form.Item
                name="farm_code"
                label="矿场"
                rules={[{ required: true, message: '请选择矿场' }]}
              >
                <Select
                  showSearch
                  placeholder="选择矿场"
                  loading={farmsLoading}
                  optionFilterProp="label"
                  options={farms.map((f) => ({
                    value: f.code,
                    label: `${f.name} (${f.code})${f.location ? ' - ' + f.location : ''}`,
                  }))}
                />
              </Form.Item>

              <Form.Item
                name="ip"
                label="矿机 IP"
                rules={[{ required: true, message: '请输入矿机 IP' }]}
              >
                <Input placeholder="192.168.1.100" />
              </Form.Item>

              <Form.Item name="brand" label="矿机品牌">
                <Select
                  allowClear
                  placeholder="选择品牌（自动填充认证信息）"
                  loading={farmsLoading}
                  onChange={handleBrandChange}
                  options={brands.map((b) => ({
                    value: b.code,
                    label: (
                      <Space>
                        <span>{b.name}</span>
                        <Tag style={{ fontSize: 11 }}>{b.api_protocol}</Tag>
                        <Tag style={{ fontSize: 11 }}>{b.auth_type}</Tag>
                      </Space>
                    ),
                  }))}
                />
              </Form.Item>

              <Row gutter={12}>
                <Col span={12}>
                  <Form.Item name="username" label="用户名">
                    <Input placeholder="如 root" />
                  </Form.Item>
                </Col>
                <Col span={12}>
                  <Form.Item name="password" label="密码">
                    <Input.Password placeholder="如 root" />
                  </Form.Item>
                </Col>
              </Row>

              <Row gutter={12}>
                <Col span={12}>
                  <Form.Item name="auth_type" label="认证方式">
                    <Select
                      allowClear
                      placeholder="digest"
                      options={[
                        { value: 'digest', label: 'Digest' },
                        { value: 'basic', label: 'Basic' },
                        { value: 'none', label: '无认证' },
                      ]}
                    />
                  </Form.Item>
                </Col>
                <Col span={12}>
                  <Form.Item name="port" label="端口">
                    <Input type="number" placeholder="默认 80" />
                  </Form.Item>
                </Col>
              </Row>

              <Form.Item
                name="cgi_path"
                label="CGI 接口"
                rules={[{ required: true, message: '请选择或输入 CGI 路径' }]}
              >
                <Select
                  showSearch
                  allowClear
                  placeholder="选择常用接口或手动输入"
                  options={getCgiOptions()}
                />
              </Form.Item>

              <Row gutter={12}>
                <Col span={12}>
                  <Form.Item name="method" label="请求方法">
                    <Select
                      options={[
                        { value: 'POST', label: 'POST' },
                        { value: 'GET', label: 'GET' },
                      ]}
                    />
                  </Form.Item>
                </Col>
                <Col span={12}>
                  <Form.Item name="timeout" label="超时 (秒)">
                    <Input type="number" placeholder="默认 30" />
                  </Form.Item>
                </Col>
              </Row>

              <Form.Item name="body" label="Payload">
                <Input.TextArea
                  rows={5}
                  placeholder={'JSON 或 Form 格式的请求体，例如:\n{"pool1": "stratum+tcp://...", "worker1": "user.001"}\n或\npool1=stratum%2Btcp%3A%2F%2F...&worker1=user.001'}
                  style={{ fontFamily: 'monospace', fontSize: 12 }}
                />
              </Form.Item>

              <Divider style={{ margin: '12px 0' }} />

              <Space style={{ width: '100%', justifyContent: 'space-between' }}>
                <Button onClick={handleClear} icon={<ClearOutlined />}>
                  清空
                </Button>
                <Button
                  type="primary"
                  onClick={handleSubmit}
                  loading={debugLoading}
                  icon={<SendOutlined />}
                >
                  发送请求
                </Button>
              </Space>
            </Form>
          </Card>

          {history.length > 0 && (
            <Card
              title="历史记录"
              size="small"
              style={{ marginTop: 16 }}
              extra={
                <Button type="link" size="small" onClick={() => setHistory([])}>
                  清空
                </Button>
              }
            >
              {history.map((h, i) => (
                <div
                  key={h.debug_id || i}
                  style={{
                    padding: '6px 0',
                    borderBottom: i < history.length - 1 ? '1px solid #f0f0f0' : 'none',
                    cursor: 'pointer',
                  }}
                  onClick={() => setResult(h)}
                >
                  <Space>
                    <Tag color={h.status_code === 200 ? 'green' : h.error ? 'red' : 'orange'}>
                      {h.status_code || 'ERR'}
                    </Tag>
                    <Text style={{ fontSize: 12 }} ellipsis>
                      {h.request_url}
                    </Text>
                    <Text type="secondary" style={{ fontSize: 11 }}>
                      {h.elapsed_ms}ms
                    </Text>
                  </Space>
                </div>
              ))}
            </Card>
          )}
        </Col>

        {/* Right: Response */}
        <Col xs={24} lg={14}>
          {debugLoading && (
            <Card>
              <div style={{ textAlign: 'center', padding: 48 }}>
                <Spin size="large" />
                <div style={{ marginTop: 16 }}>
                  <Text type="secondary">正在通过 Agent 代理请求矿机，请耐心等待...</Text>
                </div>
              </div>
            </Card>
          )}

          {!debugLoading && !result && (
            <Card>
              <div style={{ textAlign: 'center', padding: 48, color: '#999' }}>
                <ThunderboltOutlined style={{ fontSize: 48, marginBottom: 16 }} />
                <div>选择矿场、输入 IP、选择品牌和接口，发送请求后在此查看结果</div>
              </div>
            </Card>
          )}

          {!debugLoading && result && (
            <Card
              title={
                <Space>
                  <span>响应结果</span>
                  <Tag color={result.status_code === 200 ? 'green' : result.status_code ? 'orange' : 'red'}>
                    HTTP {result.status_code || 'N/A'}
                  </Tag>
                  <Tag>{result.elapsed_ms}ms</Tag>
                  {result.error && <Tag color="red">Error</Tag>}
                </Space>
              }
              size="small"
            >
              <Descriptions size="small" column={1} bordered style={{ marginBottom: 16 }}>
                <Descriptions.Item label="请求 URL">
                  <Text copyable style={{ fontFamily: 'monospace', fontSize: 12 }}>
                    {result.request_url}
                  </Text>
                </Descriptions.Item>
                <Descriptions.Item label="请求方法">
                  <Tag>{result.request_method}</Tag>
                </Descriptions.Item>
                {result.request_body && (
                  <Descriptions.Item label="请求体">
                    <Text code style={{ fontSize: 12, wordBreak: 'break-all' }}>{result.request_body}</Text>
                  </Descriptions.Item>
                )}
                {result.error && (
                  <Descriptions.Item label="错误">
                    <Text type="danger">{result.error}</Text>
                  </Descriptions.Item>
                )}
              </Descriptions>

              <div style={{ marginBottom: 12 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
                  <Text strong>响应体</Text>
                  <Button
                    type="link"
                    size="small"
                    onClick={() => {
                      navigator.clipboard.writeText(result.response_body || '')
                      message.success('已复制')
                    }}
                  >
                    复制
                  </Button>
                </div>
                <Input.TextArea
                  value={formatBody(result.response_body || '')}
                  readOnly
                  autoSize={{ minRows: 10, maxRows: 30 }}
                  style={{ fontFamily: 'monospace', fontSize: 12, backgroundColor: '#fafafa' }}
                />
              </div>

              {result.response_headers && Object.keys(result.response_headers).length > 0 && (
                <div>
                  <Text strong style={{ display: 'block', marginBottom: 4 }}>响应头</Text>
                  <Input.TextArea
                    value={JSON.stringify(result.response_headers, null, 2)}
                    readOnly
                    autoSize={{ minRows: 2, maxRows: 8 }}
                    style={{ fontFamily: 'monospace', fontSize: 12, backgroundColor: '#fafafa' }}
                  />
                </div>
              )}
            </Card>
          )}
        </Col>
      </Row>
    </div>
  )
}
