'use client'

import { useState } from 'react'
import {
  Card, Table, Button, Space, Modal, Form, Input, Switch, Upload,
  InputNumber, Select, Typography, message, Image, Popconfirm,
} from 'antd'
import { PlusOutlined, UploadOutlined, DeleteOutlined, EditOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'

const { Title } = Typography
const { TextArea } = Input

interface Banner {
  id: number
  title: string
  image_url: string
  link_url: string
  position: string
  remark: string
  sort_order: number
  enabled: boolean
  created_at: string
  updated_at: string
}

const POSITION_OPTIONS = [
  { label: '电费充值页', value: 'electricity' },
  { label: '首页', value: 'home' },
  { label: '矿机列表页', value: 'miners' },
]

export default function BannersPage() {
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Banner | null>(null)
  const [form] = Form.useForm()
  const [uploading, setUploading] = useState(false)
  const queryClient = useQueryClient()

  const { data: banners = [], isLoading } = useQuery({
    queryKey: ['banners'],
    queryFn: async () => {
      const res = await adminApi.listBanners()
      return (res.data?.data || []) as Banner[]
    },
  })

  const createMutation = useMutation({
    mutationFn: (data: any) => adminApi.createBanner(data),
    onSuccess: () => {
      message.success('创建成功')
      queryClient.invalidateQueries({ queryKey: ['banners'] })
      setModalOpen(false)
      form.resetFields()
    },
    onError: () => message.error('创建失败'),
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: any }) => adminApi.updateBanner(id, data),
    onSuccess: () => {
      message.success('更新成功')
      queryClient.invalidateQueries({ queryKey: ['banners'] })
      setModalOpen(false)
      setEditing(null)
      form.resetFields()
    },
    onError: () => message.error('更新失败'),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deleteBanner(id),
    onSuccess: () => {
      message.success('删除成功')
      queryClient.invalidateQueries({ queryKey: ['banners'] })
    },
    onError: () => message.error('删除失败'),
  })

  const toggleMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: number; enabled: boolean }) =>
      adminApi.updateBanner(id, { enabled }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['banners'] })
    },
  })

  const handleOpenCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ position: 'electricity', sort_order: 0, enabled: true })
    setModalOpen(true)
  }

  const handleOpenEdit = (record: Banner) => {
    setEditing(record)
    form.setFieldsValue({
      title: record.title,
      image_url: record.image_url,
      link_url: record.link_url,
      position: record.position,
      remark: record.remark,
      sort_order: record.sort_order,
      enabled: record.enabled,
    })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    const values = await form.validateFields()
    if (editing) {
      updateMutation.mutate({ id: editing.id, data: values })
    } else {
      createMutation.mutate(values)
    }
  }

  const handleUpload = async (file: File) => {
    setUploading(true)
    try {
      const res = await adminApi.uploadBannerImage(file)
      const url = res.data?.url
      if (url) {
        form.setFieldsValue({ image_url: url })
        message.success('上传成功')
      }
    } catch {
      message.error('上传失败')
    } finally {
      setUploading(false)
    }
    return false
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 60,
    },
    {
      title: '预览',
      dataIndex: 'image_url',
      width: 200,
      render: (url: string) => url ? (
        <Image src={url} alt="banner" height={40} style={{ borderRadius: 4, objectFit: 'cover' }} />
      ) : '--',
    },
    {
      title: '标题',
      dataIndex: 'title',
      width: 200,
    },
    {
      title: '位置',
      dataIndex: 'position',
      width: 120,
      render: (v: string) => POSITION_OPTIONS.find(o => o.value === v)?.label || v,
    },
    {
      title: '排序',
      dataIndex: 'sort_order',
      width: 80,
    },
    {
      title: '状态',
      dataIndex: 'enabled',
      width: 100,
      render: (enabled: boolean, record: Banner) => (
        <Switch
          checked={enabled}
          onChange={(checked) => toggleMutation.mutate({ id: record.id, enabled: checked })}
          checkedChildren="启用"
          unCheckedChildren="禁用"
        />
      ),
    },
    {
      title: '备注',
      dataIndex: 'remark',
      ellipsis: true,
    },
    {
      title: '操作',
      width: 150,
      render: (_: any, record: Banner) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => handleOpenEdit(record)}>
            编辑
          </Button>
          <Popconfirm title="确认删除?" onConfirm={() => deleteMutation.mutate(record.id)}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>Banner 管理</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleOpenCreate}>
          新建 Banner
        </Button>
      </div>

      <Card>
        <Table
          dataSource={banners}
          columns={columns}
          rowKey="id"
          loading={isLoading}
          pagination={false}
        />
      </Card>

      <Modal
        title={editing ? '编辑 Banner' : '新建 Banner'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => { setModalOpen(false); setEditing(null); form.resetFields() }}
        confirmLoading={createMutation.isPending || updateMutation.isPending}
        width={600}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="title" label="标题" rules={[{ required: true, message: '请输入标题' }]}>
            <Input placeholder="例如：充值满减活动" />
          </Form.Item>

          <Form.Item name="image_url" label="图片地址" rules={[{ required: true, message: '请上传图片或输入地址' }]}>
            <Input placeholder="https://..." />
          </Form.Item>

          <Form.Item label="上传图片">
            <Upload
              beforeUpload={(file) => { handleUpload(file); return false }}
              showUploadList={false}
              accept="image/*"
            >
              <Button icon={<UploadOutlined />} loading={uploading}>
                选择图片
              </Button>
            </Upload>
            {form.getFieldValue('image_url') && (
              <div style={{ marginTop: 8 }}>
                <Image src={form.getFieldValue('image_url')} alt="preview" height={60} style={{ borderRadius: 4 }} />
              </div>
            )}
          </Form.Item>

          <Form.Item name="link_url" label="跳转链接">
            <Input placeholder="点击 Banner 跳转的链接（可选）" />
          </Form.Item>

          <Space style={{ width: '100%' }} size={16}>
            <Form.Item name="position" label="展示位置" style={{ width: 200 }}>
              <Select options={POSITION_OPTIONS} />
            </Form.Item>
            <Form.Item name="sort_order" label="排序（越小越前）" style={{ width: 200 }}>
              <InputNumber min={0} style={{ width: '100%' }} />
            </Form.Item>
          </Space>

          <Form.Item name="enabled" label="启用状态" valuePropName="checked">
            <Switch checkedChildren="启用" unCheckedChildren="禁用" />
          </Form.Item>

          <Form.Item name="remark" label="备注">
            <TextArea rows={3} placeholder="活动说明、备注信息等" />
          </Form.Item>
        </Form>
      </Modal>
    </>
  )
}
