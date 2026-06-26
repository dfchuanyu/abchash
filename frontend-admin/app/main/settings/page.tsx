'use client'

import { useEffect } from 'react'
import { Card, Form, Select, Button, Typography, message, Spin } from 'antd'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'

const { Title } = Typography

export default function SettingsPage() {
  const t = useTranslations('settings')
  const tc = useTranslations('common')
  const [form] = Form.useForm()
  const queryClient = useQueryClient()

  const { data: miners, isLoading: minersLoading } = useQuery({
    queryKey: ['allMiners'],
    queryFn: async () => {
      const res = await adminApi.listMiners({ page: 1, page_size: 100 })
      return res.data?.data || res.data?.miners || []
    },
  })

  const { data: configs, isLoading: configsLoading } = useQuery({
    queryKey: ['siteConfigs'],
    queryFn: async () => {
      const res = await adminApi.listSiteConfigs()
      return res.data?.data || []
    },
  })

  useEffect(() => {
    if (configs) {
      const analysisMiner = configs.find((c: any) => c.config_key === 'homepage_analysis_miner_id')
      if (analysisMiner) {
        form.setFieldsValue({ analysisMinerID: analysisMiner.config_value })
      }
    }
  }, [configs, form])

  const saveMutation = useMutation({
    mutationFn: async (values: { analysisMinerID: string }) => {
      await adminApi.updateSiteConfig(
        'homepage_analysis_miner_id',
        values.analysisMinerID,
        '首页静态收益分析使用的矿机ID'
      )
    },
    onSuccess: () => {
      message.success(tc('saveSuccess') || 'Saved')
      queryClient.invalidateQueries({ queryKey: ['siteConfigs'] })
    },
    onError: () => {
      message.error(tc('saveFailed') || 'Failed')
    },
  })

  const handleSave = (values: any) => {
    saveMutation.mutate(values)
  }

  if (minersLoading || configsLoading) {
    return <Spin size="large" style={{ display: 'block', margin: '100px auto' }} />
  }

  const currentVal = configs?.find((c: any) => c.config_key === 'homepage_analysis_miner_id')?.config_value

  return (
    <div>
      <Title level={3}>{t('title')}</Title>

      <Card title={t('homepageAnalysis')} style={{ maxWidth: 600 }}>
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSave}
          initialValues={{ analysisMinerID: currentVal || '' }}
        >
          <Form.Item
            name="analysisMinerID"
            label={t('analysisMiner')}
            rules={[{ required: true, message: t('selectMiner') }]}
          >
            <Select placeholder={t('selectMiner')} showSearch optionFilterProp="label">
              {(miners || []).map((m: any) => (
                <Select.Option key={m.id} value={String(m.id)} label={`${m.name} (${m.hashrate})`}>
                  {m.name} — {m.hashrate} / {m.power}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" loading={saveMutation.isPending}>
              {tc('save')}
            </Button>
          </Form.Item>
        </Form>
      </Card>
    </div>
  )
}
