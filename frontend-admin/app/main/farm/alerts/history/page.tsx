'use client'

import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Table, Button, Space, Select, Tag, Modal, Descriptions, message, Tooltip, Badge,
} from 'antd'
import {
  CheckOutlined, EyeOutlined, ExclamationCircleOutlined,
} from '@ant-design/icons'
import { farmApi } from '@/lib/farm-api'
import dayjs from 'dayjs'

const typeLabel: Record<string, string> = {
  hashrate_drop: '算力下降',
  temp_high: '温度过高',
  miner_offline: '矿机离线',
  fan_abnormal: '风扇异常',
  agent_offline: 'Agent离线',
  miner_error: '矿机错误',
}

const severityColor: Record<string, string> = {
  info: 'blue',
  warning: 'orange',
  critical: 'red',
}

const statusConfig: Record<string, { color: string; text: string }> = {
  active: { color: 'red', text: '活跃' },
  acknowledged: { color: 'orange', text: '已确认' },
  resolved: { color: 'green', text: '已解决' },
}

export default function AlertHistoryPage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [statusFilter, setStatusFilter] = useState<string>('')
  const [typeFilter, setTypeFilter] = useState<string>('')
  const [severityFilter, setSeverityFilter] = useState<string>('')
  const [detailModal, setDetailModal] = useState<any>(null)
  const [selectedRowKeys, setSelectedRowKeys] = useState<React.Key[]>([])

  const { data, isLoading } = useQuery({
    queryKey: ['alertRecords', page, pageSize, statusFilter, typeFilter, severityFilter],
    queryFn: () => farmApi.listAlertRecords({
      page,
      page_size: pageSize,
      status: statusFilter || undefined,
      alert_type: typeFilter || undefined,
      severity: severityFilter || undefined,
    }),
  })

  const ackMutation = useMutation({
    mutationFn: (id: number) => farmApi.acknowledgeAlert(id),
    onSuccess: () => {
      message.success('已确认')
      queryClient.invalidateQueries({ queryKey: ['alertRecords'] })
    },
  })

  const resolveMutation = useMutation({
    mutationFn: (id: number) => farmApi.resolveAlert(id),
    onSuccess: () => {
      message.success('已解决')
      queryClient.invalidateQueries({ queryKey: ['alertRecords'] })
    },
  })

  const batchAckMutation = useMutation({
    mutationFn: (ids: number[]) => farmApi.batchAcknowledgeAlerts(ids),
    onSuccess: () => {
      message.success('批量确认成功')
      queryClient.invalidateQueries({ queryKey: ['alertRecords'] })
      setSelectedRowKeys([])
    },
  })

  const batchResolveMutation = useMutation({
    mutationFn: (ids: number[]) => farmApi.batchResolveAlerts(ids),
    onSuccess: () => {
      message.success('批量解决成功')
      queryClient.invalidateQueries({ queryKey: ['alertRecords'] })
      setSelectedRowKeys([])
    },
  })

  const records = data?.data?.data || []
  const total = data?.data?.total || 0

  const columns = [
    {
      title: '时间 / Time',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 170,
      render: (v: string) => dayjs(v).format('YYYY-MM-DD HH:mm:ss'),
    },
    {
      title: '状态 / Status',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (s: string) => {
        const cfg = statusConfig[s] || { color: 'default', text: s }
        return <Badge status={s === 'active' ? 'error' : s === 'acknowledged' ? 'warning' : 'success'} text={cfg.text} />
      },
    },
    {
      title: '级别 / Severity',
      dataIndex: 'severity',
      key: 'severity',
      width: 90,
      render: (s: string) => <Tag color={severityColor[s]}>{s?.toUpperCase()}</Tag>,
    },
    {
      title: '类型 / Type',
      dataIndex: 'alert_type',
      key: 'alert_type',
      width: 120,
      render: (t: string) => typeLabel[t] || t,
    },
    {
      title: '规则 / Rule',
      dataIndex: 'rule_name',
      key: 'rule_name',
      width: 160,
      ellipsis: true,
    },
    {
      title: '消息 / Message',
      dataIndex: 'message',
      key: 'message',
      ellipsis: true,
    },
    {
      title: 'IP',
      dataIndex: 'miner_ip',
      key: 'miner_ip',
      width: 130,
    },
    {
      title: '操作 / Actions',
      key: 'actions',
      width: 160,
      render: (_: any, record: any) => (
        <Space>
          <Tooltip title="查看详情">
            <Button size="small" icon={<EyeOutlined />} onClick={() => setDetailModal(record)} />
          </Tooltip>
          {record.status === 'active' && (
            <Tooltip title="确认">
              <Button size="small" icon={<ExclamationCircleOutlined />}
                onClick={() => ackMutation.mutate(record.id)} />
            </Tooltip>
          )}
          {record.status !== 'resolved' && (
            <Tooltip title="解决">
              <Button size="small" type="primary" icon={<CheckOutlined />}
                onClick={() => resolveMutation.mutate(record.id)} />
            </Tooltip>
          )}
        </Space>
      ),
    },
  ]

  const parseDetail = (detail: string) => {
    try { return JSON.parse(detail) } catch { return null }
  }

  return (
    <div>
      <h2 style={{ marginBottom: 16 }}>告警历史 / Alert History</h2>

      <Space style={{ marginBottom: 16 }} wrap>
        <Select
          value={statusFilter}
          onChange={v => { setStatusFilter(v); setPage(1) }}
          style={{ width: 150 }}
          placeholder="状态"
          allowClear
          onClear={() => setStatusFilter('')}
        >
          <Select.Option value="">全部</Select.Option>
          <Select.Option value="active">活跃</Select.Option>
          <Select.Option value="acknowledged">已确认</Select.Option>
          <Select.Option value="resolved">已解决</Select.Option>
        </Select>
        <Select
          value={typeFilter}
          onChange={v => { setTypeFilter(v); setPage(1) }}
          style={{ width: 180 }}
          placeholder="类型"
          allowClear
          onClear={() => setTypeFilter('')}
        >
          <Select.Option value="">全部</Select.Option>
          {Object.entries(typeLabel).map(([k, v]) => (
            <Select.Option key={k} value={k}>{v}</Select.Option>
          ))}
        </Select>
        <Select
          value={severityFilter}
          onChange={v => { setSeverityFilter(v); setPage(1) }}
          style={{ width: 130 }}
          placeholder="级别"
          allowClear
          onClear={() => setSeverityFilter('')}
        >
          <Select.Option value="">全部</Select.Option>
          <Select.Option value="info">Info</Select.Option>
          <Select.Option value="warning">Warning</Select.Option>
          <Select.Option value="critical">Critical</Select.Option>
        </Select>

        {selectedRowKeys.length > 0 && (
          <>
            <Button
              onClick={() => batchAckMutation.mutate(selectedRowKeys as number[])}
              loading={batchAckMutation.isPending}
            >
              批量确认 ({selectedRowKeys.length})
            </Button>
            <Button
              type="primary"
              onClick={() => batchResolveMutation.mutate(selectedRowKeys as number[])}
              loading={batchResolveMutation.isPending}
            >
              批量解决 ({selectedRowKeys.length})
            </Button>
          </>
        )}
      </Space>

      <Table
        dataSource={records}
        columns={columns}
        rowKey="id"
        loading={isLoading}
        rowSelection={{
          selectedRowKeys,
          onChange: setSelectedRowKeys,
        }}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          showTotal: (t) => `共 ${t} 条`,
          onChange: (p, ps) => { setPage(p); setPageSize(ps) },
        }}
      />

      <Modal
        title="告警详情 / Alert Detail"
        open={!!detailModal}
        onCancel={() => setDetailModal(null)}
        footer={null}
        width={640}
      >
        {detailModal && (
          <Descriptions bordered column={1} size="small">
            <Descriptions.Item label="ID">{detailModal.id}</Descriptions.Item>
            <Descriptions.Item label="规则">{detailModal.rule_name}</Descriptions.Item>
            <Descriptions.Item label="类型">{typeLabel[detailModal.alert_type] || detailModal.alert_type}</Descriptions.Item>
            <Descriptions.Item label="级别">
              <Tag color={severityColor[detailModal.severity]}>{detailModal.severity?.toUpperCase()}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="状态">
              {(() => {
                const cfg = statusConfig[detailModal.status] || { color: 'default', text: detailModal.status }
                return <Tag color={cfg.color}>{cfg.text}</Tag>
              })()}
            </Descriptions.Item>
            <Descriptions.Item label="消息">{detailModal.message}</Descriptions.Item>
            <Descriptions.Item label="矿机IP">{detailModal.miner_ip || '-'}</Descriptions.Item>
            <Descriptions.Item label="Agent">{detailModal.agent_id || '-'}</Descriptions.Item>
            <Descriptions.Item label="创建时间">{dayjs(detailModal.created_at).format('YYYY-MM-DD HH:mm:ss')}</Descriptions.Item>
            {detailModal.acknowledged_at && (
              <Descriptions.Item label="确认时间">{dayjs(detailModal.acknowledged_at).format('YYYY-MM-DD HH:mm:ss')}</Descriptions.Item>
            )}
            {detailModal.resolved_at && (
              <Descriptions.Item label="解决时间">{dayjs(detailModal.resolved_at).format('YYYY-MM-DD HH:mm:ss')}</Descriptions.Item>
            )}
            {detailModal.detail && (
              <Descriptions.Item label="详情">
                <pre style={{ margin: 0, whiteSpace: 'pre-wrap', fontSize: 12 }}>
                  {JSON.stringify(parseDetail(detailModal.detail), null, 2)}
                </pre>
              </Descriptions.Item>
            )}
          </Descriptions>
        )}
      </Modal>
    </div>
  )
}
