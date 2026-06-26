'use client'

import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Table, Button, Space, Modal, Form, Input, Select, Tag, Tabs,
  Card, Row, Col, ColorPicker, InputNumber, message, Popconfirm, Tooltip,
  Descriptions,
} from 'antd'
import {
  PlusOutlined, EditOutlined, DeleteOutlined, TagsOutlined,
  AppstoreOutlined, HddOutlined,
} from '@ant-design/icons'
import { farmApi } from '@/lib/farm-api'
import dayjs from 'dayjs'

export default function GroupsPage() {
  return (
    <div>
      <h2 style={{ marginBottom: 16 }}>分组 & 标签 & 机架 / Groups, Tags & Racks</h2>
      <Tabs
        items={[
          { key: 'groups', label: <span><AppstoreOutlined /> 矿机分组</span>, children: <GroupsTab /> },
          { key: 'tags', label: <span><TagsOutlined /> 矿机标签</span>, children: <TagsTab /> },
          { key: 'racks', label: <span><HddOutlined /> 机架位置</span>, children: <RacksTab /> },
        ]}
      />
    </div>
  )
}

function GroupsTab() {
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()

  const { data: farmsData } = useQuery({
    queryKey: ['farms'],
    queryFn: () => farmApi.listFarms(),
  })

  const { data, isLoading } = useQuery({
    queryKey: ['minerGroups'],
    queryFn: () => farmApi.listMinerGroups(),
  })

  const createMut = useMutation({
    mutationFn: (d: any) => farmApi.createMinerGroup(d),
    onSuccess: () => { message.success('创建成功'); queryClient.invalidateQueries({ queryKey: ['minerGroups'] }); setModalOpen(false) },
  })
  const updateMut = useMutation({
    mutationFn: ({ id, d }: { id: number; d: any }) => farmApi.updateMinerGroup(id, d),
    onSuccess: () => { message.success('更新成功'); queryClient.invalidateQueries({ queryKey: ['minerGroups'] }); setModalOpen(false); setEditing(null) },
  })
  const deleteMut = useMutation({
    mutationFn: (id: number) => farmApi.deleteMinerGroup(id),
    onSuccess: () => { message.success('已删除'); queryClient.invalidateQueries({ queryKey: ['minerGroups'] }) },
  })

  const farms = farmsData?.data?.data || []
  const groups = data?.data?.data || []

  const openCreate = () => { setEditing(null); form.resetFields(); form.setFieldsValue({ color: '#1890ff' }); setModalOpen(true) }
  const openEdit = (r: any) => { setEditing(r); form.setFieldsValue(r); setModalOpen(true) }
  const handleSubmit = async () => {
    const vals = await form.validateFields()
    const color = typeof vals.color === 'string' ? vals.color : vals.color?.toHexString?.() || '#1890ff'
    const payload = { ...vals, color }
    if (editing) updateMut.mutate({ id: editing.id, d: payload })
    else createMut.mutate(payload)
  }

  return (
    <>
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 16 }}>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建分组</Button>
      </div>
      <Table dataSource={groups} rowKey="id" loading={isLoading} pagination={false} columns={[
        { title: '名称', dataIndex: 'name', width: 200 },
        { title: '颜色', dataIndex: 'color', width: 80, render: (c: string) => <div style={{ width: 24, height: 24, background: c, borderRadius: 4 }} /> },
        { title: '矿场', dataIndex: 'farm_id', width: 150, render: (id: number) => farms.find((f: any) => f.id === id)?.name || `#${id}` },
        { title: '描述', dataIndex: 'description', ellipsis: true },
        { title: '创建时间', dataIndex: 'created_at', width: 170, render: (v: string) => dayjs(v).format('YYYY-MM-DD HH:mm') },
        {
          title: '操作', width: 120, render: (_: any, r: any) => (
            <Space>
              <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(r)} />
              <Popconfirm title="确认删除?" onConfirm={() => deleteMut.mutate(r.id)}>
                <Button size="small" danger icon={<DeleteOutlined />} />
              </Popconfirm>
            </Space>
          ),
        },
      ]} />
      <Modal title={editing ? '编辑分组' : '新建分组'} open={modalOpen}
        onCancel={() => { setModalOpen(false); setEditing(null) }} onOk={handleSubmit}>
        <Form form={form} layout="vertical">
          <Form.Item name="farm_id" label="矿场" rules={[{ required: true }]}>
            <Select placeholder="选择矿场">
              {farms.map((f: any) => <Select.Option key={f.id} value={f.id}>{f.name}</Select.Option>)}
            </Select>
          </Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="description" label="描述"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item name="color" label="颜色"><ColorPicker /></Form.Item>
        </Form>
      </Modal>
    </>
  )
}

function TagsTab() {
  const queryClient = useQueryClient()
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({
    queryKey: ['minerTags'],
    queryFn: () => farmApi.listMinerTags(),
  })

  const createMut = useMutation({
    mutationFn: (d: any) => farmApi.createMinerTag(d),
    onSuccess: () => { message.success('创建成功'); queryClient.invalidateQueries({ queryKey: ['minerTags'] }); form.resetFields() },
    onError: () => message.error('创建失败（标签名称可能已存在）'),
  })
  const deleteMut = useMutation({
    mutationFn: (id: number) => farmApi.deleteMinerTag(id),
    onSuccess: () => { message.success('已删除'); queryClient.invalidateQueries({ queryKey: ['minerTags'] }) },
  })

  const tags = data?.data?.data || []

  return (
    <>
      <Card size="small" style={{ marginBottom: 16 }}>
        <Form form={form} layout="inline" onFinish={(vals: any) => {
          const color = typeof vals.color === 'string' ? vals.color : vals.color?.toHexString?.() || '#1890ff'
          createMut.mutate({ name: vals.name, color })
        }}>
          <Form.Item name="name" rules={[{ required: true, message: '请输入标签名称' }]}>
            <Input placeholder="标签名称" style={{ width: 200 }} />
          </Form.Item>
          <Form.Item name="color" initialValue="#1890ff">
            <ColorPicker />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" icon={<PlusOutlined />}>添加标签</Button>
          </Form.Item>
        </Form>
      </Card>
      <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
        {tags.map((t: any) => (
          <Tag key={t.id} color={t.color} closable onClose={() => deleteMut.mutate(t.id)}
            style={{ fontSize: 14, padding: '4px 12px', margin: 4 }}>
            {t.name}
          </Tag>
        ))}
        {tags.length === 0 && !isLoading && <span style={{ color: '#999' }}>暂无标签</span>}
      </div>
    </>
  )
}

function RacksTab() {
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [slotModal, setSlotModal] = useState<any>(null)
  const [form] = Form.useForm()

  const { data: farmsData } = useQuery({
    queryKey: ['farms'],
    queryFn: () => farmApi.listFarms(),
  })

  const { data, isLoading } = useQuery({
    queryKey: ['racks'],
    queryFn: () => farmApi.listRacks(),
  })

  const { data: slotsData } = useQuery({
    queryKey: ['rackSlots', slotModal?.id],
    queryFn: () => farmApi.getRackSlots(slotModal.id),
    enabled: !!slotModal,
  })

  const createMut = useMutation({
    mutationFn: (d: any) => farmApi.createRack(d),
    onSuccess: () => { message.success('创建成功'); queryClient.invalidateQueries({ queryKey: ['racks'] }); setModalOpen(false) },
  })
  const updateMut = useMutation({
    mutationFn: ({ id, d }: { id: number; d: any }) => farmApi.updateRack(id, d),
    onSuccess: () => { message.success('更新成功'); queryClient.invalidateQueries({ queryKey: ['racks'] }); setModalOpen(false); setEditing(null) },
  })
  const deleteMut = useMutation({
    mutationFn: (id: number) => farmApi.deleteRack(id),
    onSuccess: () => { message.success('已删除'); queryClient.invalidateQueries({ queryKey: ['racks'] }) },
  })

  const farms = farmsData?.data?.data || []
  const racks = data?.data?.data || []
  const slots = slotsData?.data?.data || []

  const openCreate = () => { setEditing(null); form.resetFields(); form.setFieldsValue({ slot_count: 42 }); setModalOpen(true) }
  const openEdit = (r: any) => { setEditing(r); form.setFieldsValue(r); setModalOpen(true) }
  const handleSubmit = async () => {
    const vals = await form.validateFields()
    if (editing) updateMut.mutate({ id: editing.id, d: vals })
    else createMut.mutate(vals)
  }

  return (
    <>
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 16 }}>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建机架</Button>
      </div>
      <Table dataSource={racks} rowKey="id" loading={isLoading} pagination={false} columns={[
        { title: '机架编号', dataIndex: 'rack_no', width: 120 },
        { title: '矿场', dataIndex: 'farm_id', width: 120, render: (id: number) => farms.find((f: any) => f.id === id)?.name || `#${id}` },
        { title: '楼栋', dataIndex: 'building', width: 100 },
        { title: '房间', dataIndex: 'room', width: 100 },
        { title: '排', dataIndex: 'row', width: 80 },
        { title: '槽位数', dataIndex: 'slot_count', width: 80 },
        { title: '描述', dataIndex: 'description', ellipsis: true },
        {
          title: '操作', width: 160, render: (_: any, r: any) => (
            <Space>
              <Tooltip title="查看槽位">
                <Button size="small" icon={<HddOutlined />} onClick={() => setSlotModal(r)} />
              </Tooltip>
              <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(r)} />
              <Popconfirm title="确认删除?" onConfirm={() => deleteMut.mutate(r.id)}>
                <Button size="small" danger icon={<DeleteOutlined />} />
              </Popconfirm>
            </Space>
          ),
        },
      ]} />

      <Modal title={editing ? '编辑机架' : '新建机架'} open={modalOpen}
        onCancel={() => { setModalOpen(false); setEditing(null) }} onOk={handleSubmit}>
        <Form form={form} layout="vertical">
          <Form.Item name="farm_id" label="矿场" rules={[{ required: true }]}>
            <Select placeholder="选择矿场">
              {farms.map((f: any) => <Select.Option key={f.id} value={f.id}>{f.name}</Select.Option>)}
            </Select>
          </Form.Item>
          <Row gutter={16}>
            <Col span={12}><Form.Item name="rack_no" label="机架编号" rules={[{ required: true }]}><Input placeholder="A-01" /></Form.Item></Col>
            <Col span={12}><Form.Item name="slot_count" label="槽位数"><InputNumber style={{ width: '100%' }} min={1} max={100} /></Form.Item></Col>
          </Row>
          <Row gutter={16}>
            <Col span={8}><Form.Item name="building" label="楼栋"><Input placeholder="1号厂房" /></Form.Item></Col>
            <Col span={8}><Form.Item name="room" label="房间"><Input placeholder="A区" /></Form.Item></Col>
            <Col span={8}><Form.Item name="row" label="排"><Input placeholder="第3排" /></Form.Item></Col>
          </Row>
          <Form.Item name="description" label="描述"><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>

      <Modal title={`机架 ${slotModal?.rack_no} - 槽位占用`} open={!!slotModal}
        onCancel={() => setSlotModal(null)} footer={null} width={640}>
        {slotModal && (
          <>
            <Descriptions size="small" column={3} style={{ marginBottom: 16 }}>
              <Descriptions.Item label="位置">{slotModal.building} / {slotModal.room} / {slotModal.row}</Descriptions.Item>
              <Descriptions.Item label="总槽位">{slotModal.slot_count}</Descriptions.Item>
              <Descriptions.Item label="已占用">{slots.length}</Descriptions.Item>
            </Descriptions>
            <Table dataSource={slots} rowKey="id" pagination={false} size="small" columns={[
              { title: '槽位号', dataIndex: 'slot_number', width: 80 },
              { title: 'IP', width: 130, render: (_: any, r: any) => r.miner?.ip || '-' },
              { title: '主机名', width: 140, render: (_: any, r: any) => r.miner?.hostname || '-' },
              { title: '型号', render: (_: any, r: any) => r.miner?.miner_type || '-' },
              { title: '状态', width: 100, render: (_: any, r: any) => r.miner?.status ? <Tag>{r.miner.status}</Tag> : '-' },
            ]} />
          </>
        )}
      </Modal>
    </>
  )
}
