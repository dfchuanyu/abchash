'use client'

import { useState } from 'react'
import { Card, Select, Button, Space, message, Typography } from 'antd'
import { ScanOutlined } from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation } from '@tanstack/react-query'
import { farmApi } from '@/lib/api'

const { Title } = Typography

export default function ScansPage() {
  const t = useTranslations('scans')
  const [selectedFarm, setSelectedFarm] = useState<number | null>(null)

  const { data: farms } = useQuery({
    queryKey: ['farms-for-scan'],
    queryFn: async () => {
      const res = await farmApi.listFarms({ status: 'running' })
      return res.data.data || []
    },
  })

  const scanMutation = useMutation({
    mutationFn: (farmId: number) => farmApi.scanFarm(farmId),
    onSuccess: () => message.success(t('scanStarted')),
    onError: (err: any) => message.error(err.response?.data?.error || 'Failed'),
  })

  const handleScan = () => {
    if (!selectedFarm) {
      message.warning(t('noFarm'))
      return
    }
    scanMutation.mutate(selectedFarm)
  }

  return (
    <div>
      <Title level={3}>{t('title')}</Title>
      <Card>
        <Space size={16}>
          <Select
            placeholder={t('selectFarm')}
            style={{ width: 240 }}
            value={selectedFarm}
            onChange={setSelectedFarm}
            options={(farms || []).map((f: any) => ({ label: `${f.name} (${f.code})`, value: f.id }))}
          />
          <Button
            type="primary"
            icon={<ScanOutlined />}
            onClick={handleScan}
            loading={scanMutation.isPending}
          >
            {t('startScan')}
          </Button>
        </Space>
      </Card>
    </div>
  )
}
