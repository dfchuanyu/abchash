'use client'

import { useState, useEffect } from 'react'
import {
  Table,
  Button,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  Tabs,
  Space,
  message,
  Typography,
  Popconfirm,
} from 'antd'
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  DownloadOutlined,
} from '@ant-design/icons'
import { farmApi } from '@/lib/farm-api'
import type { ColumnsType } from 'antd/es/table'

type IpRule = {
  id: number
  ip: string
  freq_code: string
  panel_code: string
  created_at: string
}

type MinerFreq = {
  id: number
  farm_code: string
  algo: string
  code: string
  freq: string | number
  voltage: string
  sram_voltage: string
  mem_param: string
  created_at: string
  updated_at: string
}

type Farm = {
  id: number
  name: string
  code: string
}

export default function AdvancedPage() {
  const [ipRules, setIpRules] = useState<IpRule[]>([])
  const [ipRulesLoading, setIpRulesLoading] = useState(false)
  const [ipRuleForm] = Form.useForm()
  const [ipRuleModalOpen, setIpRuleModalOpen] = useState(false)
  const [ipRuleSubmitLoading, setIpRuleSubmitLoading] = useState(false)

  const [minerFreqs, setMinerFreqs] = useState<MinerFreq[]>([])
  const [minerFreqsLoading, setMinerFreqsLoading] = useState(false)
  const [minerFreqModalOpen, setMinerFreqModalOpen] = useState(false)
  const [minerFreqModalType, setMinerFreqModalType] = useState<'add' | 'edit'>('add')
  const [editingMinerFreq, setEditingMinerFreq] = useState<MinerFreq | null>(null)
  const [minerFreqForm] = Form.useForm()
  const [minerFreqSubmitLoading, setMinerFreqSubmitLoading] = useState(false)

  const [exchangeIpForm] = Form.useForm()
  const [exchangeMinerForm] = Form.useForm()
  const [exchangeIpLoading, setExchangeIpLoading] = useState(false)
  const [exchangeMinerLoading, setExchangeMinerLoading] = useState(false)

  const [farms, setFarms] = useState<Farm[]>([])
  const [farmsLoading, setFarmsLoading] = useState(false)
  const [exportFarmId, setExportFarmId] = useState<number | undefined>(undefined)
  const [exportStatus, setExportStatus] = useState<string | undefined>(undefined)
  const [exportLoading, setExportLoading] = useState(false)

  const fetchIpRules = async () => {
    setIpRulesLoading(true)
    try {
      const res = await farmApi.listIpRules()
      setIpRules((res.data as { data?: IpRule[] })?.data ?? [])
    } catch (err: any) {
      message.error(err.response?.data?.error || 'Failed to load IP rules')
      setIpRules([])
    } finally {
      setIpRulesLoading(false)
    }
  }

  const fetchMinerFreqs = async () => {
    setMinerFreqsLoading(true)
    try {
      const res = await farmApi.listMinerFreqs()
      setMinerFreqs((res.data as { data?: MinerFreq[] })?.data ?? [])
    } catch (err: any) {
      message.error(err.response?.data?.error || 'Failed to load miner frequencies')
      setMinerFreqs([])
    } finally {
      setMinerFreqsLoading(false)
    }
  }

  const fetchFarms = async () => {
    setFarmsLoading(true)
    try {
      const res = await farmApi.listFarms()
      setFarms((res.data as { data?: Farm[] })?.data ?? [])
    } catch (err: any) {
      message.error(err.response?.data?.error || 'Failed to load farms')
      setFarms([])
    } finally {
      setFarmsLoading(false)
    }
  }

  useEffect(() => {
    fetchIpRules()
    fetchMinerFreqs()
    fetchFarms()
  }, [])

  const handleAddIpRule = () => {
    ipRuleForm.resetFields()
    setIpRuleModalOpen(true)
  }

  const handleIpRuleSubmit = async () => {
    try {
      const values = await ipRuleForm.validateFields()
      setIpRuleSubmitLoading(true)
      await farmApi.createIpRule({
        ip: values.ip,
        freq_code: values.freq_code,
        panel_code: values.panel_code,
      })
      message.success('IP rule created')
      setIpRuleModalOpen(false)
      ipRuleForm.resetFields()
      fetchIpRules()
    } catch (err) {
      if (err && typeof err === 'object' && 'errorFields' in err) return
      const e = err as { response?: { data?: { error?: string } } }
      message.error(e.response?.data?.error || 'Failed to create IP rule')
    } finally {
      setIpRuleSubmitLoading(false)
    }
  }

  const handleDeleteIpRule = async (id: number) => {
    try {
      await farmApi.deleteIpRule(id)
      message.success('IP rule deleted')
      fetchIpRules()
    } catch (err: any) {
      message.error(err.response?.data?.error || 'Failed to delete IP rule')
    }
  }

  const handleAddMinerFreq = () => {
    setMinerFreqModalType('add')
    setEditingMinerFreq(null)
    minerFreqForm.resetFields()
    setMinerFreqModalOpen(true)
  }

  const handleEditMinerFreq = (record: MinerFreq) => {
    setMinerFreqModalType('edit')
    setEditingMinerFreq(record)
    minerFreqForm.setFieldsValue({
      farm_code: record.farm_code || undefined,
      algo: record.algo,
      code: record.code,
      freq: record.freq,
      voltage: record.voltage,
      sram_voltage: record.sram_voltage,
      mem_param: record.mem_param,
    })
    setMinerFreqModalOpen(true)
  }

  const handleMinerFreqSubmit = async () => {
    try {
      const values = await minerFreqForm.validateFields()
      setMinerFreqSubmitLoading(true)
      const payload = {
        farm_code: values.farm_code || '',
        algo: values.algo,
        code: values.code,
        freq: String(values.freq || ''),
        voltage: String(values.voltage || ''),
        sram_voltage: String(values.sram_voltage || ''),
        mem_param: String(values.mem_param || ''),
      }
      if (minerFreqModalType === 'add') {
        await farmApi.createMinerFreq(payload)
        message.success('频率配置已创建')
      } else if (editingMinerFreq) {
        await farmApi.updateMinerFreq(editingMinerFreq.id, payload)
        message.success('频率配置已更新')
      }
      setMinerFreqModalOpen(false)
      minerFreqForm.resetFields()
      setEditingMinerFreq(null)
      fetchMinerFreqs()
    } catch (err) {
      if (err && typeof err === 'object' && 'errorFields' in err) return
      const e = err as { response?: { data?: { error?: string } } }
      message.error(e.response?.data?.error || '保存失败')
    } finally {
      setMinerFreqSubmitLoading(false)
    }
  }

  const handleDeleteMinerFreq = async (id: number) => {
    try {
      await farmApi.deleteMinerFreq(id)
      message.success('Miner frequency deleted')
      fetchMinerFreqs()
    } catch (err: any) {
      message.error(err.response?.data?.error || 'Failed to delete miner frequency')
    }
  }

  const handleExchangeIp = async () => {
    try {
      const values = await exchangeIpForm.validateFields()
      setExchangeIpLoading(true)
      await farmApi.exchangeIp({
        miner_id_1: values.miner_id_a,
        miner_id_2: values.miner_id_b,
      })
      message.success('IP exchange completed')
      exchangeIpForm.resetFields()
    } catch (err) {
      if (err && typeof err === 'object' && 'errorFields' in err) return
      const e = err as { response?: { data?: { error?: string } } }
      message.error(e.response?.data?.error || 'Failed to exchange IP')
    } finally {
      setExchangeIpLoading(false)
    }
  }

  const handleExchangeMiner = async () => {
    try {
      const values = await exchangeMinerForm.validateFields()
      setExchangeMinerLoading(true)
      await farmApi.exchangeMiner({
        miner_id_1: values.miner_id_a,
        miner_id_2: values.miner_id_b,
      })
      message.success('Miner exchange completed')
      exchangeMinerForm.resetFields()
    } catch (err) {
      if (err && typeof err === 'object' && 'errorFields' in err) return
      const e = err as { response?: { data?: { error?: string } } }
      message.error(e.response?.data?.error || 'Failed to exchange miner')
    } finally {
      setExchangeMinerLoading(false)
    }
  }

  const handleExport = async () => {
    try {
      setExportLoading(true)
      const res = await farmApi.exportMiners({
        farm_id: exportFarmId,
        status: exportStatus,
      })
      const blob = new Blob([res.data as Blob])
      const url = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `miners-export-${new Date().toISOString().slice(0, 10)}.xlsx`
      document.body.appendChild(a)
      a.click()
      window.URL.revokeObjectURL(url)
      document.body.removeChild(a)
      message.success('Export downloaded')
    } catch (err: any) {
      message.error(err.response?.data?.error || 'Failed to export')
    } finally {
      setExportLoading(false)
    }
  }

  const ipRuleColumns: ColumnsType<IpRule> = [
    { title: 'IP', dataIndex: 'ip', key: 'ip', width: 140 },
    { title: 'Freq Code', dataIndex: 'freq_code', key: 'freq_code', width: 120 },
    { title: 'Panel Code', dataIndex: 'panel_code', key: 'panel_code', width: 120 },
    {
      title: 'Created At',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
    {
      title: 'Delete',
      key: 'delete',
      width: 80,
      render: (_: unknown, record: IpRule) => (
        <Popconfirm
          title="Delete this IP rule?"
          onConfirm={() => handleDeleteIpRule(record.id)}
          okText="Yes"
          cancelText="No"
          okButtonProps={{ danger: true }}
        >
          <Button type="link" size="small" danger icon={<DeleteOutlined />}>
            Delete
          </Button>
        </Popconfirm>
      ),
    },
  ]

  const minerFreqColumns: ColumnsType<MinerFreq> = [
    {
      title: '矿场',
      dataIndex: 'farm_code',
      key: 'farm_code',
      width: 120,
      render: (v: string) => v || <Typography.Text type="secondary">全局</Typography.Text>,
    },
    { title: '算法', dataIndex: 'algo', key: 'algo', width: 80 },
    { title: '矿机型号', dataIndex: 'code', key: 'code', width: 100 },
    { title: '频率', dataIndex: 'freq', key: 'freq', width: 80 },
    {
      title: '电压',
      dataIndex: 'voltage',
      key: 'voltage',
      width: 80,
      render: (v: string) => v || '-',
    },
    {
      title: 'EMA',
      dataIndex: 'sram_voltage',
      key: 'sram_voltage',
      width: 80,
      render: (v: string) => v || '-',
    },
    {
      title: '内存参数',
      dataIndex: 'mem_param',
      key: 'mem_param',
      width: 100,
      render: (v: string) => v || '-',
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      key: 'updated_at',
      width: 170,
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
    {
      title: '操作',
      key: 'action',
      width: 140,
      render: (_: unknown, record: MinerFreq) => (
        <Space size="small">
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => handleEditMinerFreq(record)}>
            编辑
          </Button>
          <Popconfirm
            title="确定删除此频率配置？"
            onConfirm={() => handleDeleteMinerFreq(record.id)}
            okText="确定"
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

  const tabItems = [
    {
      key: 'ip-rules',
      label: 'IP Rules',
      children: (
        <>
          <div style={{ marginBottom: 12, textAlign: 'right' }}>
            <Button type="primary" icon={<PlusOutlined />} onClick={handleAddIpRule}>
              Add
            </Button>
          </div>
          <Table
            columns={ipRuleColumns}
            dataSource={ipRules}
            rowKey="id"
            loading={ipRulesLoading}
            size="small"
          />
        </>
      ),
    },
    {
      key: 'miner-freqs',
      label: '矿机频率配置',
      children: (
        <>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 8 }}>
            按矿场、算法和矿机型号配置频率/电压覆盖，矿场为空时作为全局默认值。矿场级配置优先于全局配置。
          </Typography.Paragraph>
          <div style={{ marginBottom: 12, textAlign: 'right' }}>
            <Button type="primary" icon={<PlusOutlined />} onClick={handleAddMinerFreq}>
              新增
            </Button>
          </div>
          <Table
            columns={minerFreqColumns}
            dataSource={minerFreqs}
            rowKey="id"
            loading={minerFreqsLoading}
            size="small"
          />
        </>
      ),
    },
    {
      key: 'exchange-ip',
      label: 'Exchange IP',
      children: (
        <div style={{ maxWidth: 400, padding: 24 }}>
          <Typography.Paragraph>
            Exchange IP addresses between two miners by their IDs.
          </Typography.Paragraph>
          <Form form={exchangeIpForm} layout="vertical">
            <Form.Item
              name="miner_id_a"
              label="Miner A ID"
              rules={[{ required: true, message: 'Miner A ID is required' }]}
            >
              <InputNumber placeholder="Miner A ID" style={{ width: '100%' }} min={1} />
            </Form.Item>
            <Form.Item
              name="miner_id_b"
              label="Miner B ID"
              rules={[{ required: true, message: 'Miner B ID is required' }]}
            >
              <InputNumber placeholder="Miner B ID" style={{ width: '100%' }} min={1} />
            </Form.Item>
            <Form.Item>
              <Button type="primary" onClick={handleExchangeIp} loading={exchangeIpLoading}>
                Submit
              </Button>
            </Form.Item>
          </Form>
        </div>
      ),
    },
    {
      key: 'exchange-miner',
      label: 'Exchange Miner',
      children: (
        <div style={{ maxWidth: 400, padding: 24 }}>
          <Typography.Paragraph>
            Exchange miner configurations between two miners by their IDs.
          </Typography.Paragraph>
          <Form form={exchangeMinerForm} layout="vertical">
            <Form.Item
              name="miner_id_a"
              label="Miner A ID"
              rules={[{ required: true, message: 'Miner A ID is required' }]}
            >
              <InputNumber placeholder="Miner A ID" style={{ width: '100%' }} min={1} />
            </Form.Item>
            <Form.Item
              name="miner_id_b"
              label="Miner B ID"
              rules={[{ required: true, message: 'Miner B ID is required' }]}
            >
              <InputNumber placeholder="Miner B ID" style={{ width: '100%' }} min={1} />
            </Form.Item>
            <Form.Item>
              <Button type="primary" onClick={handleExchangeMiner} loading={exchangeMinerLoading}>
                Submit
              </Button>
            </Form.Item>
          </Form>
        </div>
      ),
    },
    {
      key: 'export',
      label: 'Export',
      children: (
        <div style={{ maxWidth: 500, padding: 24 }}>
          <Typography.Paragraph>
            Export miners to Excel. Select a farm and status to filter, or leave empty for all.
          </Typography.Paragraph>
          <Space wrap align="start">
            <Form layout="vertical" style={{ minWidth: 200 }}>
              <Form.Item label="Farm">
                <Select
                  placeholder="Select farm"
                  allowClear
                  style={{ width: 240 }}
                  loading={farmsLoading}
                  value={exportFarmId}
                  onChange={setExportFarmId}
                  options={farms.map((f) => ({ label: `${f.name} (${f.code})`, value: f.id }))}
                />
              </Form.Item>
            </Form>
            <Form layout="vertical" style={{ minWidth: 200 }}>
              <Form.Item label="Status">
                <Select
                  placeholder="Select status"
                  allowClear
                  style={{ width: 240 }}
                  value={exportStatus}
                  onChange={setExportStatus}
                  options={[
                    { label: 'Online', value: 'online' },
                    { label: 'Offline', value: 'offline' },
                    { label: 'Unknown', value: 'unknown' },
                  ]}
                />
              </Form.Item>
            </Form>
          </Space>
          <div style={{ marginTop: 16 }}>
            <Button
              type="primary"
              icon={<DownloadOutlined />}
              onClick={handleExport}
              loading={exportLoading}
            >
              Export Excel
            </Button>
          </div>
        </div>
      ),
    },
  ]

  return (
    <div>
      <Typography.Title level={4} style={{ marginBottom: 16 }}>
        Advanced Settings
      </Typography.Title>
      <Tabs items={tabItems} />

      <Modal
        title="Add IP Rule"
        open={ipRuleModalOpen}
        onCancel={() => setIpRuleModalOpen(false)}
        onOk={handleIpRuleSubmit}
        confirmLoading={ipRuleSubmitLoading}
        destroyOnClose
      >
        <Form form={ipRuleForm} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="ip" label="IP" rules={[{ required: true, message: 'IP is required' }]}>
            <Input placeholder="e.g. 192.168.1.1" />
          </Form.Item>
          <Form.Item name="freq_code" label="Freq Code" rules={[{ required: true, message: 'Freq code is required' }]}>
            <Input placeholder="Freq code" />
          </Form.Item>
          <Form.Item name="panel_code" label="Panel Code" rules={[{ required: true, message: 'Panel code is required' }]}>
            <Input placeholder="Panel code" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={minerFreqModalType === 'add' ? '新增频率配置' : '编辑频率配置'}
        open={minerFreqModalOpen}
        onCancel={() => {
          setMinerFreqModalOpen(false)
          setEditingMinerFreq(null)
        }}
        onOk={handleMinerFreqSubmit}
        confirmLoading={minerFreqSubmitLoading}
        destroyOnClose
      >
        <Form form={minerFreqForm} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="farm_code" label="矿场" extra="留空表示全局默认，矿场级配置优先">
            <Select
              placeholder="全局（不限矿场）"
              allowClear
              options={farms.map((f) => ({ label: `${f.name} (${f.code})`, value: f.code }))}
            />
          </Form.Item>
          <Form.Item name="algo" label="算法" rules={[{ required: true, message: '请输入算法' }]}>
            <Input placeholder="例如 SHA256" />
          </Form.Item>
          <Form.Item name="code" label="矿机型号" rules={[{ required: true, message: '请输入矿机型号' }]}>
            <Input placeholder="例如 BHB42601" />
          </Form.Item>
          <Form.Item name="freq" label="频率">
            <Input placeholder="例如 550" />
          </Form.Item>
          <Form.Item name="voltage" label="电压">
            <Input placeholder="例如 1250" />
          </Form.Item>
          <Form.Item name="sram_voltage" label="EMA (SRAM 电压)">
            <Input placeholder="例如 1050" />
          </Form.Item>
          <Form.Item name="mem_param" label="自定义内存参数">
            <Input placeholder="例如 mem_clk=900" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
