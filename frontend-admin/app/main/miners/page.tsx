'use client'

import { useState, useEffect } from 'react'
import {
  Card, Table, Button, Space, Typography, message, Modal, Form, Input,
  InputNumber, Popconfirm, Image, Upload, Select,
} from 'antd'
import type { UploadFile, UploadProps } from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'

const { Title } = Typography

function parseImages(images: string | undefined): string[] {
  if (!images) return []
  try {
    const parsed = JSON.parse(images)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return images ? [images] : []
  }
}

function imagesToFileList(images: string[]): UploadFile[] {
  return images.map((url, i) => ({
    uid: `existing-${i}`,
    name: url.split('/').pop() || `image-${i}`,
    status: 'done' as const,
    url,
  }))
}

export default function MinersPage() {
  const t = useTranslations('miners')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<any>(null)
  const [form] = Form.useForm()
  const [fileList, setFileList] = useState<UploadFile[]>([])

  const { data, isLoading } = useQuery({
    queryKey: ['miners'],
    queryFn: async () => {
      const res = await adminApi.listMiners()
      return res.data
    },
  })

  const saveMutation = useMutation({
    mutationFn: (values: any) => {
      const urls = fileList
        .filter((f) => f.status === 'done')
        .map((f) => f.url || f.response?.url)
        .filter(Boolean)
      const payload = {
         ...values,
         images: urls.length > 0 ? JSON.stringify(urls) : '[]',
       }
      return editing
        ? adminApi.updateMiner(editing.id, payload)
        : adminApi.createMiner(payload)
    },
    onSuccess: () => {
      message.success(editing ? t('updateSuccess') : t('createSuccess'))
      setModalOpen(false)
      form.resetFields()
      setFileList([])
      setEditing(null)
      queryClient.invalidateQueries({ queryKey: ['miners'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => adminApi.deleteMiner(id),
    onSuccess: () => {
      message.success(t('deleteSuccess'))
      queryClient.invalidateQueries({ queryKey: ['miners'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const handleEdit = (record: any) => {
    setEditing(record)
    form.setFieldsValue({
      ...record,
      hashrate_value: record.hashrate_value || 0,
      hashrate_unit: record.hashrate_unit || 'G',
      power_value: record.power_value || 0,
      power_unit: record.power_unit || 'W',
      efficiency_value: record.efficiency_value || 0,
      efficiency_unit: record.efficiency_unit || 'J/GH',
    })
    setFileList(imagesToFileList(parseImages(record.images)))
    setModalOpen(true)
  }

  const handleAdd = () => {
    setEditing(null)
    form.resetFields()
    setFileList([])
    setModalOpen(true)
  }

  const uploadProps: UploadProps = {
    listType: 'picture-card',
    fileList,
    multiple: true,
    accept: '.jpg,.jpeg,.png,.gif,.webp',
    customRequest: async (options) => {
      const { file, onSuccess, onError } = options
      try {
        const res = await adminApi.uploadMinerImage(file as File)
        onSuccess?.(res.data)
      } catch (err: any) {
        message.error(err.response?.data?.error || tc('uploadFailed'))
        onError?.(err)
      }
    },
    onChange: ({ fileList: newFileList }) => {
      setFileList(newFileList)
    },
    onRemove: () => true,
  }

  const miners = data?.miners || data || []

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 70 },
    {
      title: t('name'),
      dataIndex: 'name',
      key: 'name',
      ellipsis: true,
    },
    { title: t('model'), dataIndex: 'model', key: 'model' },
    { title: t('algorithm'), dataIndex: 'algorithm', key: 'algorithm' },
    { title: t('hashrate'), dataIndex: 'hashrate', key: 'hashrate' },
    { title: t('power'), dataIndex: 'power', key: 'power' },
    { title: t('currency'), dataIndex: 'currency', key: 'currency' },
    {
      title: t('actions'),
      key: 'action',
      width: 160,
      render: (record: any) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => handleEdit(record)}>
            {tc('edit')}
          </Button>
          <Popconfirm title={t('confirmDelete')} onConfirm={() => deleteMutation.mutate(record.id)} okText={tc('confirm')} cancelText={tc('cancel')}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>{tc('delete')}</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>{t('title')}</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>{t('addMiner')}</Button>
      </div>

      <Card>
        <Table columns={columns} dataSource={miners} rowKey="id" loading={isLoading} />
      </Card>

      <Modal
        title={editing ? t('editMiner') : t('addMiner')}
        open={modalOpen}
        width={720}
        onCancel={() => { setModalOpen(false); form.resetFields(); setFileList([]); setEditing(null) }}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
      >
        <Form form={form} layout="vertical" onFinish={(values) => saveMutation.mutate(values)}>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0 16px' }}>
            <Form.Item name="name" label={t('name')} rules={[{ required: true }]}>
              <Input placeholder={t('namePlaceholder')} />
            </Form.Item>
            <Form.Item name="slug" label="Slug" rules={[{ required: true }]}>
              <Input placeholder="e.g. antminer-s21" />
            </Form.Item>
            <Form.Item name="model" label={t('model')}>
              <Input />
            </Form.Item>
            <Form.Item name="algorithm" label={t('algorithm')}>
              <Input />
            </Form.Item>
            <Form.Item label={t('hashrate')} required>
              <Space.Compact style={{ width: '100%' }}>
                <Form.Item name="hashrate_value" noStyle rules={[{ required: true }]}>
                  <InputNumber style={{ width: '100%' }} min={0} step={0.1} placeholder="Value" />
                </Form.Item>
                <Form.Item name="hashrate_unit" noStyle>
                  <Select style={{ width: 100 }}>
                    <Select.Option value="G">G</Select.Option>
                    <Select.Option value="M">M</Select.Option>
                    <Select.Option value="T">T</Select.Option>
                    <Select.Option value="K">K</Select.Option>
                  </Select>
                </Form.Item>
              </Space.Compact>
            </Form.Item>
            <Form.Item label={t('power')} required>
              <Space.Compact style={{ width: '100%' }}>
                <Form.Item name="power_value" noStyle rules={[{ required: true }]}>
                  <InputNumber style={{ width: '100%' }} min={0} step={1} placeholder="Value" />
                </Form.Item>
                <Form.Item name="power_unit" noStyle>
                  <Select style={{ width: 100 }}>
                    <Select.Option value="W">W</Select.Option>
                    <Select.Option value="kW">kW</Select.Option>
                  </Select>
                </Form.Item>
              </Space.Compact>
            </Form.Item>
            <Form.Item label={t('efficiency')} required>
              <Space.Compact style={{ width: '100%' }}>
                <Form.Item name="efficiency_value" noStyle rules={[{ required: true }]}>
                  <InputNumber style={{ width: '100%' }} min={0} step={0.1} placeholder="Value" />
                </Form.Item>
                <Form.Item name="efficiency_unit" noStyle>
                  <Select style={{ width: 100 }}>
                    <Select.Option value="J/GH">J/GH</Select.Option>
                    <Select.Option value="J/MH">J/MH</Select.Option>
                    <Select.Option value="J/TH">J/TH</Select.Option>
                    <Select.Option value="W/GH">W/GH</Select.Option>
                  </Select>
                </Form.Item>
              </Space.Compact>
            </Form.Item>
            <Form.Item name="currency" label={t('currency')}>
              <Input placeholder="LTC,DOGE" />
            </Form.Item>
            <Form.Item name="cooling_method" label={t('coolingMethod')}>
              <Input />
            </Form.Item>
            <Form.Item name="sort_order" label={t('sortOrder')}>
              <InputNumber style={{ width: '100%' }} min={0} />
            </Form.Item>
          </div>
          <Form.Item name="function_desc" label={t('functionDesc')}>
            <Input.TextArea rows={3} />
          </Form.Item>
          <Form.Item label={t('images')}>
            <Upload {...uploadProps}>
              {fileList.length < 10 && (
                <div>
                  <PlusOutlined />
                  <div style={{ marginTop: 8 }}>{tc('upload')}</div>
                </div>
              )}
            </Upload>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
