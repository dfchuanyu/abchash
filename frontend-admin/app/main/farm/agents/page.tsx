'use client'

import { useState, useEffect } from 'react'
import {
  Table,
  Button,
  Select,
  Input,
  Modal,
  Form,
  Drawer,
  List,
  Tag,
  Popconfirm,
  Space,
  Descriptions,
  message,
  Typography,
  Alert,
} from 'antd'
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  EyeOutlined,
  CopyOutlined,
  ReloadOutlined,
  KeyOutlined,
  CloudUploadOutlined,
} from '@ant-design/icons'
import { farmApi } from '@/lib/farm-api'
import dayjs from 'dayjs'
import relativeTime from 'dayjs/plugin/relativeTime'

dayjs.extend(relativeTime)

type Agent = {
  id: number
  agent_id: string
  name: string
  region: string
  token?: string
  status: string
  version: string
  hostname: string
  ip: string
  os: string
  farm_codes: string
  max_concurrency: number
  last_heartbeat: string | null
  created_at: string
  updated_at: string
}

type Farm = {
  id: number
  name: string
  code: string
  location: string
  agent_id: string
  status: string
}

type AgentLog = {
  id: number
  agent_id: string
  level: string
  message: string
  created_at: string
}

export default function AgentsPage() {
  const [agents, setAgents] = useState<Agent[]>([])
  const [allFarms, setAllFarms] = useState<Farm[]>([])
  const [loading, setLoading] = useState(true)
  const [statusFilter, setStatusFilter] = useState<string>('')
  const [regionFilter, setRegionFilter] = useState('')

  const [modalOpen, setModalOpen] = useState(false)
  const [modalType, setModalType] = useState<'add' | 'edit'>('add')
  const [editingAgent, setEditingAgent] = useState<Agent | null>(null)
  const [editingFarmIDs, setEditingFarmIDs] = useState<number[]>([])
  const [form] = Form.useForm()
  const [submitLoading, setSubmitLoading] = useState(false)

  // Token display after creation
  const [newTokenModal, setNewTokenModal] = useState(false)
  const [newToken, setNewToken] = useState('')
  const [newAgentID, setNewAgentID] = useState('')

  const [drawerOpen, setDrawerOpen] = useState(false)
  const [drawerAgent, setDrawerAgent] = useState<Agent | null>(null)
  const [drawerFarms, setDrawerFarms] = useState<Farm[]>([])
  const [drawerLoading, setDrawerLoading] = useState(false)
  const [logItems, setLogItems] = useState<AgentLog[]>([])
  const [logLoading, setLogLoading] = useState(false)
  const [logHasMore, setLogHasMore] = useState(true)
  const [logCursor, setLogCursor] = useState<string | null>(null)

  const LOG_PAGE_SIZE = 200

  // Upgrade
  const [upgradeModal, setUpgradeModal] = useState(false)
  const [upgradeAgent, setUpgradeAgent] = useState<Agent | null>(null)
  const [upgradeVersions, setUpgradeVersions] = useState<{ id: number; version: string; platform: string; file_size: number; is_active: boolean }[]>([])
  const [selectedVersionId, setSelectedVersionId] = useState<number | null>(null)
  const [upgradeLoading, setUpgradeLoading] = useState(false)

  const fetchAgents = async () => {
    setLoading(true)
    try {
      const res = await farmApi.listAgents({
        status: statusFilter || undefined,
        region: regionFilter || undefined,
      })
      setAgents(res.data?.data ?? [])
    } catch {
      message.error('Failed to load agents')
      setAgents([])
    } finally {
      setLoading(false)
    }
  }

  const fetchFarms = async () => {
    try {
      const res = await farmApi.listFarms()
      setAllFarms(res.data?.data ?? [])
    } catch {
      setAllFarms([])
    }
  }

  useEffect(() => {
    fetchAgents()
    fetchFarms()
  }, [statusFilter, regionFilter])

  const handleAddAgent = () => {
    setModalType('add')
    setEditingAgent(null)
    setEditingFarmIDs([])
    form.resetFields()
    setModalOpen(true)
  }

  const handleEditAgent = async (record: Agent) => {
    setModalType('edit')
    setEditingAgent(record)
    form.setFieldsValue({
      agent_id: record.agent_id,
      name: record.name || '',
      region: record.region || '',
    })
    try {
      const res = await farmApi.getAgentFarms(record.id)
      const farms: Farm[] = res.data?.data ?? []
      setEditingFarmIDs(farms.map((f) => f.id))
      form.setFieldsValue({ farm_ids: farms.map((f) => f.id) })
    } catch {
      setEditingFarmIDs([])
    }
    setModalOpen(true)
  }

  const handleModalOk = async () => {
    try {
      await form.validateFields()
      const values = form.getFieldsValue()
      setSubmitLoading(true)

      if (modalType === 'add') {
        const res = await farmApi.createAgent({
          agent_id: values.agent_id,
          name: values.name,
          region: values.region,
          farm_ids: values.farm_ids ?? [],
        })
        const created = res.data?.data as Agent
        if (created?.token) {
          setNewToken(created.token)
          setNewAgentID(created.agent_id)
          setNewTokenModal(true)
        }
        message.success('Agent 创建成功')
      } else if (editingAgent) {
        await farmApi.updateAgent(editingAgent.id, {
          name: values.name,
          region: values.region,
          farm_ids: values.farm_ids ?? [],
        })
        message.success('Agent 更新成功')
      }

      setModalOpen(false)
      form.resetFields()
      setEditingAgent(null)
      fetchAgents()
    } catch (err: any) {
      if (err?.errorFields) return
      message.error(err?.response?.data?.error || 'Operation failed')
    } finally {
      setSubmitLoading(false)
    }
  }

  const handleDeleteAgent = async (id: number) => {
    try {
      await farmApi.deleteAgent(id)
      message.success('Agent 已删除')
      fetchAgents()
    } catch {
      message.error('删除失败')
    }
  }

  const handleRegenerateToken = async (record: Agent) => {
    try {
      const res = await farmApi.regenerateAgentToken(record.id)
      const agent = res.data?.data as Agent
      if (agent?.token) {
        setNewToken(agent.token)
        setNewAgentID(agent.agent_id)
        setNewTokenModal(true)
      }
      message.success('Token 已重新生成')
      fetchAgents()
    } catch {
      message.error('重新生成 Token 失败')
    }
  }

  const handleViewAgent = async (record: Agent) => {
    setDrawerOpen(true)
    setDrawerAgent(null)
    setDrawerFarms([])
    setDrawerLoading(true)
    setLogItems([])
    setLogCursor(null)
    setLogHasMore(true)

    try {
      const res = await farmApi.getAgent(record.id)
      const payload = res.data as { data?: Agent; farms?: Farm[] }
      setDrawerAgent(payload.data ?? null)
      setDrawerFarms(payload.farms ?? [])
      fetchAgentLogs(record.id, true)
    } catch {
      message.error('加载 Agent 详情失败')
      setDrawerOpen(false)
    } finally {
      setDrawerLoading(false)
    }
  }

  const handleOpenUpgrade = async (record: Agent) => {
    setUpgradeAgent(record)
    setSelectedVersionId(null)
    try {
      const res = await farmApi.listAgentVersions()
      const all = (res.data as { data?: typeof upgradeVersions })?.data ?? []
      const normPlatform = (s: string) => s.replace('-', '/')
      const platform = normPlatform(record.os || 'linux/amd64')
      const filtered = all.filter((v) => v.is_active && normPlatform(v.platform) === platform)
      setUpgradeVersions(filtered)
    } catch {
      setUpgradeVersions([])
    }
    setUpgradeModal(true)
  }

  const handleUpgradeConfirm = async () => {
    if (!upgradeAgent || !selectedVersionId) {
      message.warning('请选择要下发的版本')
      return
    }
    setUpgradeLoading(true)
    try {
      const res = await farmApi.upgradeAgent(upgradeAgent.id, { version_id: selectedVersionId })
      const data = res.data as { message?: string; online?: boolean }
      if (data.online) {
        message.success('升级指令已下发，二进制正在推送中...')
      } else {
        message.info('升级任务已排队，Agent 上线后将自动推送')
      }
      setUpgradeModal(false)
    } catch (err: unknown) {
      const error = err as { response?: { data?: { error?: string } } }
      message.error(error?.response?.data?.error || '下发升级失败')
    } finally {
      setUpgradeLoading(false)
    }
  }

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text)
    message.success('已复制到剪贴板')
  }

  const formatRelativeTime = (val: string | null) => {
    if (!val) return '-'
    return dayjs(val).fromNow()
  }

  const getLogLevelColor = (level: string) => {
    switch ((level || '').toLowerCase()) {
      case 'error':
        return 'red'
      case 'warn':
      case 'warning':
        return 'orange'
      case 'debug':
        return 'blue'
      default:
        return 'default'
    }
  }

  const fetchAgentLogs = async (agentId: number, reset = false) => {
    if (logLoading) return
    setLogLoading(true)
    try {
      const before = reset ? undefined : logCursor ?? undefined
      const res = await farmApi.getAgentLogs(agentId, { limit: LOG_PAGE_SIZE, before })
      const items = (res.data?.data ?? []) as AgentLog[]
      setLogItems((prev) => (reset ? items : [...prev, ...items]))
      if (items.length > 0) {
        setLogCursor(items[items.length - 1].created_at)
      } else if (reset) {
        setLogCursor(null)
      }
      setLogHasMore(items.length === LOG_PAGE_SIZE)
    } catch {
      message.error('加载日志失败')
    } finally {
      setLogLoading(false)
    }
  }

  const columns = [
    {
      title: 'Agent ID',
      dataIndex: 'agent_id',
      key: 'agent_id',
      width: 140,
      ellipsis: true,
    },
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
      width: 120,
      ellipsis: true,
      render: (v: string) => v || '-',
    },
    {
      title: '区域',
      dataIndex: 'region',
      key: 'region',
      width: 100,
      render: (v: string) => v || '-',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 90,
      render: (status: string) => (
        <Tag color={status === 'online' ? 'green' : 'red'}>
          {status === 'online' ? '在线' : '离线'}
        </Tag>
      ),
    },
    {
      title: '版本',
      dataIndex: 'version',
      key: 'version',
      width: 80,
      render: (v: string) => v || '-',
    },
    {
      title: 'IP',
      dataIndex: 'ip',
      key: 'ip',
      width: 130,
      render: (v: string) => v || '-',
    },
    {
      title: '关联矿场',
      dataIndex: 'farm_codes',
      key: 'farm_codes',
      width: 140,
      ellipsis: true,
      render: (v: string) =>
        v
          ? v.split(',').map((code) => (
              <Tag key={code} color="blue" style={{ marginBottom: 2 }}>
                {code.trim()}
              </Tag>
            ))
          : <span style={{ color: '#999' }}>未关联</span>,
    },
    {
      title: '最后心跳',
      dataIndex: 'last_heartbeat',
      key: 'last_heartbeat',
      width: 120,
      render: (v: string | null) => formatRelativeTime(v),
    },
    {
      title: '操作',
      key: 'actions',
      width: 220,
      fixed: 'right' as const,
      render: (_: unknown, record: Agent) => (
        <Space size="small" wrap>
          <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => handleViewAgent(record)}>
            详情
          </Button>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => handleEditAgent(record)}>
            编辑
          </Button>
          <Button type="link" size="small" icon={<CloudUploadOutlined />} onClick={() => handleOpenUpgrade(record)}>
            升级
          </Button>
          <Popconfirm
            title="重新生成 Token"
            description="旧 Token 将立即失效，Agent 需要重新配置。确定？"
            onConfirm={() => handleRegenerateToken(record)}
            okText="确定"
            cancelText="取消"
          >
            <Button type="link" size="small" icon={<KeyOutlined />}>
              重置Token
            </Button>
          </Popconfirm>
          <Popconfirm
            title="确定删除该 Agent？"
            onConfirm={() => handleDeleteAgent(record.id)}
            okText="删除"
            cancelText="取消"
            okButtonProps={{ danger: true }}
          >
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ marginBottom: 16, display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' }}>
        <Space>
          <Select
            placeholder="状态筛选"
            allowClear
            style={{ width: 120 }}
            value={statusFilter || undefined}
            onChange={setStatusFilter}
            options={[
              { label: '全部', value: '' },
              { label: '在线', value: 'online' },
              { label: '离线', value: 'offline' },
            ]}
          />
          <Input
            placeholder="区域"
            style={{ width: 160 }}
            value={regionFilter}
            onChange={(e) => setRegionFilter(e.target.value)}
            allowClear
          />
        </Space>
        <div style={{ flex: 1 }} />
        <Button icon={<ReloadOutlined />} onClick={fetchAgents}>
          刷新
        </Button>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAddAgent}>
          创建 Agent
        </Button>
      </div>

      <Table
        columns={columns}
        dataSource={agents}
        rowKey="id"
        loading={loading}
        scroll={{ x: 1400 }}
        pagination={{ pageSize: 20, showSizeChanger: true, showTotal: (t) => `共 ${t} 个 Agent` }}
      />

      {/* Create / Edit Modal */}
      <Modal
        title={modalType === 'add' ? '创建 Agent' : '编辑 Agent'}
        open={modalOpen}
        onOk={handleModalOk}
        onCancel={() => { setModalOpen(false); form.resetFields(); setEditingAgent(null) }}
        confirmLoading={submitLoading}
        destroyOnClose
        width={560}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item
            name="agent_id"
            label="Agent ID"
            rules={[{ required: true, message: '请输入 Agent ID' }]}
            extra="唯一标识，建议使用有意义的名称如：farm-bj-01"
          >
            <Input placeholder="farm-bj-01" disabled={modalType === 'edit'} />
          </Form.Item>
          <Form.Item name="name" label="名称">
            <Input placeholder="北京矿场 Agent" />
          </Form.Item>
          <Form.Item name="region" label="区域">
            <Input placeholder="beijing" />
          </Form.Item>
          <Form.Item
            name="farm_ids"
            label="关联矿场"
            extra="选择该 Agent 管理的矿场，Agent 只能操控被授权的矿场"
          >
            <Select
              mode="multiple"
              placeholder="选择矿场"
              options={allFarms.map((f) => ({
                label: `${f.name} (${f.code})`,
                value: f.id,
              }))}
              filterOption={(input, option) =>
                (option?.label as string)?.toLowerCase().includes(input.toLowerCase())
              }
            />
          </Form.Item>
        </Form>
      </Modal>

      {/* Token Display Modal */}
      <Modal
        title="Agent Token 已生成"
        open={newTokenModal}
        onOk={() => setNewTokenModal(false)}
        onCancel={() => setNewTokenModal(false)}
        footer={[
          <Button key="copy" type="primary" icon={<CopyOutlined />} onClick={() => copyToClipboard(newToken)}>
            复制 Token
          </Button>,
          <Button key="close" onClick={() => setNewTokenModal(false)}>
            关闭
          </Button>,
        ]}
        width={640}
      >
        <Alert
          message="请妥善保存此 Token，关闭后将无法再次查看完整 Token"
          type="warning"
          showIcon
          style={{ marginBottom: 16 }}
        />
        <Descriptions column={1} bordered size="small">
          <Descriptions.Item label="Agent ID">
            <Typography.Text strong>{newAgentID}</Typography.Text>
          </Descriptions.Item>
          <Descriptions.Item label="Token">
            <Typography.Text code copyable style={{ wordBreak: 'break-all' }}>
              {newToken}
            </Typography.Text>
          </Descriptions.Item>
        </Descriptions>

        <Typography.Title level={5} style={{ marginTop: 20, marginBottom: 8 }}>
          Agent 部署配置
        </Typography.Title>
        <Typography.Paragraph>
          在 Agent 的 <Typography.Text code>config.json</Typography.Text> 中配置：
        </Typography.Paragraph>
        <pre style={{ background: '#f5f5f5', padding: 12, borderRadius: 6, fontSize: 13, overflow: 'auto' }}>
{JSON.stringify({
  farm_api_url: 'https://abchash.hashaltcoin.com/farm-api/v1',
  agent_token: newToken,
}, null, 2)}
        </pre>
      </Modal>

      {/* Upgrade Modal */}
      <Modal
        title={`升级 Agent: ${upgradeAgent?.agent_id ?? ''}`}
        open={upgradeModal}
        onCancel={() => setUpgradeModal(false)}
        onOk={handleUpgradeConfirm}
        confirmLoading={upgradeLoading}
        okText="确认下发"
        cancelText="取消"
        destroyOnClose
        width={480}
      >
        {upgradeAgent && (
          <div style={{ marginTop: 16 }}>
            <Descriptions column={1} size="small" style={{ marginBottom: 16 }}>
              <Descriptions.Item label="当前版本">{upgradeAgent.version || '未知'}</Descriptions.Item>
              <Descriptions.Item label="操作系统">{upgradeAgent.os || '未知'}</Descriptions.Item>
              <Descriptions.Item label="状态">
                <Tag color={upgradeAgent.status === 'online' ? 'green' : 'red'}>
                  {upgradeAgent.status === 'online' ? '在线' : '离线'}
                </Tag>
              </Descriptions.Item>
            </Descriptions>

            {upgradeVersions.length === 0 ? (
              <Alert
                message="没有匹配当前平台的可用版本"
                description={`平台: ${upgradeAgent.os || 'linux-amd64'}，请先在"Agent 版本管理"中上传对应平台的二进制文件。`}
                type="warning"
                showIcon
              />
            ) : (
              <div>
                <Typography.Text strong style={{ display: 'block', marginBottom: 8 }}>
                  选择目标版本:
                </Typography.Text>
                <Select
                  style={{ width: '100%' }}
                  placeholder="选择版本"
                  value={selectedVersionId}
                  onChange={setSelectedVersionId}
                  options={upgradeVersions.map((v) => ({
                    label: `v${v.version} (${v.platform}) - ${(v.file_size / 1024 / 1024).toFixed(1)} MB`,
                    value: v.id,
                  }))}
                />
              </div>
            )}

            {upgradeAgent.status !== 'online' && (
              <Alert
                message="Agent 当前离线"
                description="升级任务将排队，Agent 上线后自动推送。"
                type="info"
                showIcon
                style={{ marginTop: 12 }}
              />
            )}
          </div>
        )}
      </Modal>

      {/* Agent Detail Drawer */}
      <Drawer
        title="Agent 详情"
        placement="right"
        width={520}
        open={drawerOpen}
        onClose={() => {
          setDrawerOpen(false)
          setLogItems([])
          setLogCursor(null)
          setLogHasMore(true)
        }}
        loading={drawerLoading}
      >
        {drawerAgent && !drawerLoading && (
          <>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="Agent ID">{drawerAgent.agent_id}</Descriptions.Item>
              <Descriptions.Item label="名称">{drawerAgent.name || '-'}</Descriptions.Item>
              <Descriptions.Item label="区域">{drawerAgent.region || '-'}</Descriptions.Item>
              <Descriptions.Item label="状态">
                <Tag color={drawerAgent.status === 'online' ? 'green' : 'red'}>
                  {drawerAgent.status === 'online' ? '在线' : '离线'}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label="版本">{drawerAgent.version || '-'}</Descriptions.Item>
              <Descriptions.Item label="主机名">{drawerAgent.hostname || '-'}</Descriptions.Item>
              <Descriptions.Item label="IP">{drawerAgent.ip || '-'}</Descriptions.Item>
              <Descriptions.Item label="操作系统">{drawerAgent.os || '-'}</Descriptions.Item>
              <Descriptions.Item label="最大并发">{drawerAgent.max_concurrency ?? '-'}</Descriptions.Item>
              <Descriptions.Item label="最后心跳">
                {drawerAgent.last_heartbeat
                  ? `${dayjs(drawerAgent.last_heartbeat).format('YYYY-MM-DD HH:mm:ss')} (${formatRelativeTime(drawerAgent.last_heartbeat)})`
                  : '-'}
              </Descriptions.Item>
              <Descriptions.Item label="创建时间">
                {drawerAgent.created_at ? dayjs(drawerAgent.created_at).format('YYYY-MM-DD HH:mm:ss') : '-'}
              </Descriptions.Item>
            </Descriptions>

            <Typography.Title level={5} style={{ marginTop: 24, marginBottom: 12 }}>
              关联矿场
            </Typography.Title>
            {drawerFarms.length === 0 ? (
              <Typography.Text type="secondary">未关联任何矿场</Typography.Text>
            ) : (
              <Table
                size="small"
                dataSource={drawerFarms}
                rowKey="id"
                pagination={false}
                columns={[
                  { title: '代码', dataIndex: 'code', key: 'code', width: 100 },
                  { title: '名称', dataIndex: 'name', key: 'name' },
                  { title: '位置', dataIndex: 'location', key: 'location', render: (v: string) => v || '-' },
                  {
                    title: '状态',
                    dataIndex: 'status',
                    key: 'status',
                    render: (s: string) => <Tag color={s === 'running' ? 'green' : 'default'}>{s || '-'}</Tag>,
                  },
                ]}
              />
            )}

            <Typography.Title level={5} style={{ marginTop: 24, marginBottom: 12 }}>
              运行日志
            </Typography.Title>
            <Space style={{ marginBottom: 12 }}>
              <Button
                size="small"
                icon={<ReloadOutlined />}
                onClick={() => drawerAgent && fetchAgentLogs(drawerAgent.id, true)}
                loading={logLoading}
              >
                刷新
              </Button>
              <Button
                size="small"
                onClick={() => drawerAgent && fetchAgentLogs(drawerAgent.id, false)}
                disabled={!logHasMore}
                loading={logLoading}
              >
                加载更多
              </Button>
            </Space>
            <List
              size="small"
              bordered
              loading={logLoading && logItems.length === 0}
              dataSource={logItems}
              locale={{ emptyText: '暂无日志' }}
              style={{ maxHeight: 320, overflow: 'auto' }}
              renderItem={(item) => (
                <List.Item>
                  <Space direction="vertical" size={4} style={{ width: '100%' }}>
                    <Space size={8}>
                      <Tag color={getLogLevelColor(item.level)}>{item.level || 'info'}</Tag>
                      <Typography.Text type="secondary">
                        {item.created_at ? dayjs(item.created_at).format('YYYY-MM-DD HH:mm:ss') : '-'}
                      </Typography.Text>
                    </Space>
                    <Typography.Text style={{ whiteSpace: 'pre-wrap' }}>{item.message}</Typography.Text>
                  </Space>
                </List.Item>
              )}
            />
          </>
        )}
      </Drawer>
    </div>
  )
}
