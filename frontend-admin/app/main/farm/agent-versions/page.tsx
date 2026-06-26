'use client'

import { useState } from 'react'
import {
  Table,
  Button,
  Modal,
  Form,
  Input,
  Select,
  Upload,
  Tag,
  Switch,
  Popconfirm,
  Space,
  message,
  Typography,
} from 'antd'
import { PlusOutlined, UploadOutlined, DeleteOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { farmApi } from '@/lib/farm-api'
import type { ColumnsType } from 'antd/es/table'
import type { UploadFile } from 'antd/es/upload'

const { Title } = Typography

type AgentVersionRecord = {
  id: number
  version: string
  platform: string
  description: string
  sha256: string
  file_size: number
  is_active: boolean
  created_at: string
  updated_at: string
}

const platformOptions = [
  { label: 'Linux AMD64', value: 'linux-amd64' },
  { label: 'Linux ARM64', value: 'linux-arm64' },
  { label: 'Windows AMD64', value: 'windows-amd64' },
  { label: 'Darwin AMD64', value: 'darwin-amd64' },
  { label: 'Darwin ARM64', value: 'darwin-arm64' },
]

function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

export default function AgentVersionsPage() {
  const queryClient = useQueryClient()
  const [uploadModal, setUploadModal] = useState(false)
  const [uploadForm] = Form.useForm()
  const [fileList, setFileList] = useState<UploadFile[]>([])
  const [uploading, setUploading] = useState(false)

  const { data: versions = [], isLoading } = useQuery({
    queryKey: ['agent-versions'],
    queryFn: async () => {
      const res = await farmApi.listAgentVersions()
      return (res.data as { data?: AgentVersionRecord[] })?.data ?? []
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => farmApi.deleteAgentVersion(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agent-versions'] })
      message.success('版本已删除')
    },
    onError: (err: { response?: { data?: { error?: string } } }) =>
      message.error(err.response?.data?.error || '删除失败'),
  })

  const toggleMutation = useMutation({
    mutationFn: ({ id, is_active }: { id: number; is_active: boolean }) =>
      farmApi.updateAgentVersion(id, { is_active }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agent-versions'] })
    },
    onError: (err: { response?: { data?: { error?: string } } }) =>
      message.error(err.response?.data?.error || '更新失败'),
  })

  const handleUpload = async () => {
    try {
      const values = await uploadForm.validateFields()
      if (fileList.length === 0) {
        message.error('请选择要上传的二进制文件')
        return
      }

      setUploading(true)
      const formData = new FormData()
      formData.append('version', values.version)
      formData.append('platform', values.platform)
      formData.append('description', values.description || '')
      formData.append('file', fileList[0] as unknown as Blob)

      await farmApi.uploadAgentVersion(formData)
      queryClient.invalidateQueries({ queryKey: ['agent-versions'] })
      setUploadModal(false)
      uploadForm.resetFields()
      setFileList([])
      message.success('版本上传成功')
    } catch (err: unknown) {
      const error = err as { response?: { data?: { error?: string } } }
      message.error(error?.response?.data?.error || '上传失败')
    } finally {
      setUploading(false)
    }
  }

  const columns: ColumnsType<AgentVersionRecord> = [
    {
      title: '版本号',
      dataIndex: 'version',
      key: 'version',
      width: 120,
      render: (v: string) => <Tag color="blue">{v}</Tag>,
    },
    {
      title: '平台',
      dataIndex: 'platform',
      key: 'platform',
      width: 140,
      render: (p: string) => <Tag>{p}</Tag>,
    },
    {
      title: '文件大小',
      dataIndex: 'file_size',
      key: 'file_size',
      width: 100,
      render: (s: number) => formatFileSize(s),
    },
    {
      title: 'SHA256',
      dataIndex: 'sha256',
      key: 'sha256',
      width: 200,
      ellipsis: true,
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      width: 200,
      ellipsis: true,
      render: (v: string) => v || '-',
    },
    {
      title: '启用',
      dataIndex: 'is_active',
      key: 'is_active',
      width: 80,
      render: (active: boolean, record: AgentVersionRecord) => (
        <Switch
          checked={active}
          size="small"
          onChange={(checked) =>
            toggleMutation.mutate({ id: record.id, is_active: checked })
          }
        />
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
    {
      title: '操作',
      key: 'action',
      width: 80,
      render: (_: unknown, record: AgentVersionRecord) => (
        <Popconfirm
          title="确定删除此版本？"
          onConfirm={() => deleteMutation.mutate(record.id)}
        >
          <Button type="link" danger size="small" icon={<DeleteOutlined />}>
            删除
          </Button>
        </Popconfirm>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>
          Agent 版本管理
        </Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setUploadModal(true)}>
          上传版本
        </Button>
      </div>

      <Table
        columns={columns}
        dataSource={versions}
        rowKey="id"
        loading={isLoading}
        scroll={{ x: 1100 }}
        size="small"
      />

      <Modal
        title="上传 Agent 版本"
        open={uploadModal}
        onCancel={() => {
          setUploadModal(false)
          setFileList([])
          uploadForm.resetFields()
        }}
        onOk={handleUpload}
        confirmLoading={uploading}
        destroyOnClose
        width={520}
      >
        <Form form={uploadForm} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item
            name="version"
            label="版本号"
            rules={[{ required: true, message: '请输入版本号' }]}
          >
            <Input placeholder="例如: 2.1.0" />
          </Form.Item>
          <Form.Item
            name="platform"
            label="目标平台"
            rules={[{ required: true, message: '请选择平台' }]}
          >
            <Select options={platformOptions} placeholder="选择平台" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={2} placeholder="版本更新说明（可选）" />
          </Form.Item>
          <Form.Item label="二进制文件" required>
            <Upload
              beforeUpload={(file) => {
                setFileList([file])
                return false
              }}
              fileList={fileList}
              onRemove={() => setFileList([])}
              maxCount={1}
            >
              <Button icon={<UploadOutlined />}>选择文件</Button>
            </Upload>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
