'use client'

import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Table, Button, Space, Modal, Form, Input, Select, Switch, Tag,
  Card, Row, Col, Statistic, InputNumber, message, Popconfirm, Tooltip,
} from 'antd'
import {
  PlusOutlined, EditOutlined, DeleteOutlined, BellOutlined,
  AlertOutlined, CheckCircleOutlined, ExclamationCircleOutlined,
} from '@ant-design/icons'
import { farmApi } from '@/lib/farm-api'

const ALERT_TYPES = [
  { value: 'hashrate_drop', label: '算力下降 / Hashrate Drop' },
  { value: 'temp_high', label: '温度过高 / High Temperature' },
  { value: 'miner_offline', label: '矿机离线 / Miner Offline' },
  { value: 'fan_abnormal', label: '风扇异常 / Fan Abnormal' },
  { value: 'agent_offline', label: 'Agent离线 / Agent Offline' },
  { value: 'miner_error', label: '矿机错误 / Miner Error' },
]

const SEVERITY_OPTIONS = [
  { value: 'info', label: '信息 / Info' },
  { value: 'warning', label: '警告 / Warning' },
  { value: 'critical', label: '严重 / Critical' },
]

const severityColor: Record<string, string> = {
  info: 'blue',
  warning: 'orange',
  critical: 'red',
}

const typeLabel: Record<string, string> = {
  hashrate_drop: '算力下降',
  temp_high: '温度过高',
  miner_offline: '矿机离线',
  fan_abnormal: '风扇异常',
  agent_offline: 'Agent离线',
  miner_error: '矿机错误',
}

export default function AlertRulesPage() {
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editingRule, setEditingRule] = useState<any>(null)
  const [form] = Form.useForm()

  const { data: rulesData, isLoading } = useQuery({
    queryKey: ['alertRules'],
    queryFn: () => farmApi.listAlertRules(),
  })

  const { data: statsData } = useQuery({
    queryKey: ['alertStats'],
    queryFn: () => farmApi.getAlertStats(),
  })

  const { data: farmsData } = useQuery({
    queryKey: ['farms'],
    queryFn: () => farmApi.listFarms(),
  })

  const createMutation = useMutation({
    mutationFn: (data: any) => farmApi.createAlertRule(data),
    onSuccess: () => {
      message.success('规则创建成功')
      queryClient.invalidateQueries({ queryKey: ['alertRules'] })
      setModalOpen(false)
      form.resetFields()
    },
    onError: () => message.error('创建失败'),
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: any }) => farmApi.updateAlertRule(id, data),
    onSuccess: () => {
      message.success('规则更新成功')
      queryClient.invalidateQueries({ queryKey: ['alertRules'] })
      setModalOpen(false)
      form.resetFields()
      setEditingRule(null)
    },
    onError: () => message.error('更新失败'),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => farmApi.deleteAlertRule(id),
    onSuccess: () => {
      message.success('规则已删除')
      queryClient.invalidateQueries({ queryKey: ['alertRules'] })
    },
  })

  const toggleMutation = useMutation({
    mutationFn: (id: number) => farmApi.toggleAlertRule(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['alertRules'] })
    },
  })

  const rules = rulesData?.data?.data || []
  const stats = statsData?.data?.data || {}
  const farms = farmsData?.data?.data || []

  const openCreate = () => {
    setEditingRule(null)
    form.resetFields()
    form.setFieldsValue({ enabled: true, severity: 'warning', cooldown: 300 })
    setModalOpen(true)
  }

  const openEdit = (record: any) => {
    setEditingRule(record)
    let condition = {}
    try { condition = JSON.parse(record.condition || '{}') } catch { /* use empty default */ }
    form.setFieldsValue({
      ...record,
      condition_threshold: (condition as any).threshold,
      condition_duration: (condition as any).duration,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    const values = await form.validateFields()
    const condition = JSON.stringify({
      threshold: values.condition_threshold || 0,
      duration: values.condition_duration || 0,
    })
    const payload = {
      name: values.name,
      type: values.type,
      enabled: values.enabled ?? true,
      farm_id: values.farm_id || 0,
      severity: values.severity || 'warning',
      condition,
      notify_emails: values.notify_emails || '',
      webhook_url: values.webhook_url || '',
      cooldown: values.cooldown || 300,
    }

    if (editingRule) {
      updateMutation.mutate({ id: editingRule.id, data: payload })
    } else {
      createMutation.mutate(payload)
    }
  }

  const conditionHint: Record<string, string> = {
    hashrate_drop: '阈值: 最低算力(GH/s)，低于此值触发',
    temp_high: '阈值: 最高温度(°C)，超过此值触发',
    miner_offline: '持续时间: 离线分钟数，超过此值触发',
    fan_abnormal: '阈值: 最低转速(RPM)，低于此值触发',
    agent_offline: '持续时间: 离线分钟数，超过此值触发',
    miner_error: '错误码不为0时触发',
  }

  const selectedType = Form.useWatch('type', form)

  const columns = [
    {
      title: '名称 / Name',
      dataIndex: 'name',
      key: 'name',
      width: 200,
    },
    {
      title: '类型 / Type',
      dataIndex: 'type',
      key: 'type',
      width: 140,
      render: (t: string) => <Tag>{typeLabel[t] || t}</Tag>,
    },
    {
      title: '级别 / Severity',
      dataIndex: 'severity',
      key: 'severity',
      width: 100,
      render: (s: string) => <Tag color={severityColor[s]}>{s.toUpperCase()}</Tag>,
    },
    {
      title: '矿场 / Farm',
      dataIndex: 'farm_id',
      key: 'farm_id',
      width: 120,
      render: (id: number) => {
        if (!id) return <Tag>全部</Tag>
        const farm = farms.find((f: any) => f.id === id)
        return farm ? farm.name : `#${id}`
      },
    },
    {
      title: '启用 / Enabled',
      dataIndex: 'enabled',
      key: 'enabled',
      width: 80,
      render: (enabled: boolean, record: any) => (
        <Switch checked={enabled} onChange={() => toggleMutation.mutate(record.id)} />
      ),
    },
    {
      title: '冷却(秒) / Cooldown',
      dataIndex: 'cooldown',
      key: 'cooldown',
      width: 110,
      render: (v: number) => `${v}s`,
    },
    {
      title: '操作 / Actions',
      key: 'actions',
      width: 150,
      render: (_: any, record: any) => (
        <Space>
          <Tooltip title="编辑">
            <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(record)} />
          </Tooltip>
          <Popconfirm title="确认删除?" onConfirm={() => deleteMutation.mutate(record.id)}>
            <Button size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <Card>
            <Statistic title="活跃告警 / Active Alerts" value={stats.active_alerts || 0}
              prefix={<AlertOutlined style={{ color: '#ff4d4f' }} />} />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic title="严重告警 / Critical" value={stats.critical_alerts || 0}
              valueStyle={{ color: '#cf1322' }}
              prefix={<ExclamationCircleOutlined />} />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic title="规则总数 / Total Rules" value={stats.total_rules || 0}
              prefix={<BellOutlined />} />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic title="启用规则 / Enabled Rules" value={stats.enabled_rules || 0}
              prefix={<CheckCircleOutlined style={{ color: '#52c41a' }} />} />
          </Card>
        </Col>
      </Row>

      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2 style={{ margin: 0 }}>告警规则 / Alert Rules</h2>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
          新建规则 / New Rule
        </Button>
      </div>

      <Table
        dataSource={rules}
        columns={columns}
        rowKey="id"
        loading={isLoading}
        pagination={false}
      />

      <Modal
        title={editingRule ? '编辑规则 / Edit Rule' : '新建规则 / New Rule'}
        open={modalOpen}
        onCancel={() => { setModalOpen(false); setEditingRule(null); form.resetFields() }}
        onOk={handleSubmit}
        confirmLoading={createMutation.isPending || updateMutation.isPending}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="规则名称 / Rule Name" rules={[{ required: true }]}>
            <Input placeholder="例: 矿机算力过低告警" />
          </Form.Item>

          <Row gutter={16}>
            <Col span={12}>
              <Form.Item name="type" label="告警类型 / Alert Type" rules={[{ required: true }]}>
                <Select options={ALERT_TYPES} placeholder="选择类型" />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="severity" label="级别 / Severity">
                <Select options={SEVERITY_OPTIONS} />
              </Form.Item>
            </Col>
          </Row>

          <Form.Item name="farm_id" label="矿场 / Farm (空=全部)">
            <Select allowClear placeholder="全部矿场">
              {farms.map((f: any) => (
                <Select.Option key={f.id} value={f.id}>{f.name} ({f.code})</Select.Option>
              ))}
            </Select>
          </Form.Item>

          {selectedType && (
            <Card size="small" style={{ marginBottom: 16, background: '#fafafa' }}>
              <p style={{ margin: 0, color: '#666', fontSize: 12 }}>
                {conditionHint[selectedType] || ''}
              </p>
            </Card>
          )}

          <Row gutter={16}>
            <Col span={12}>
              <Form.Item name="condition_threshold" label="阈值 / Threshold">
                <InputNumber style={{ width: '100%' }} min={0} step={0.1}
                  placeholder={selectedType === 'temp_high' ? '85' : selectedType === 'hashrate_drop' ? '1000' : '1000'} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="condition_duration" label="持续时间(分钟) / Duration(min)">
                <InputNumber style={{ width: '100%' }} min={1}
                  placeholder="15" />
              </Form.Item>
            </Col>
          </Row>

          <Form.Item name="cooldown" label="冷却时间(秒) / Cooldown(s)">
            <InputNumber style={{ width: '100%' }} min={60} step={60} />
          </Form.Item>

          <Form.Item name="notify_emails" label="通知邮箱 / Notify Emails (逗号分隔)">
            <Input placeholder="admin@example.com, ops@example.com" />
          </Form.Item>

          <Form.Item name="webhook_url" label="Webhook URL">
            <Input placeholder="https://hooks.slack.com/services/..." />
          </Form.Item>

          <Form.Item name="enabled" label="启用 / Enabled" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
