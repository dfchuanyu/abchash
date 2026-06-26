'use client'

import { useState, useCallback } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Popconfirm,
  Select, Tooltip, Descriptions, Steps, Spin, Divider,
} from 'antd'
import {
  CheckCircleOutlined, FileTextOutlined, WalletOutlined,
  SwapOutlined, SafetyCertificateOutlined, BankOutlined,
} from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title, Text } = Typography

const statusColors: Record<string, string> = {
  pending: 'gold',
  submitted: 'processing',
  confirming: 'processing',
  completed: 'success',
  expired: 'default',
  failed: 'error',
}

function getExplorerUrl(network: string, txHash: string): string | null {
  if (!txHash) return null
  const n = (network || '').toLowerCase()
  if (n.includes('tron') || n.includes('trc20')) return `https://tronscan.org/#/transaction/${txHash}`
  if (n.includes('erc20') || n.includes('ethereum') || n.includes('arbitrum')) return `https://etherscan.io/tx/${txHash}`
  if (n.includes('bitcoin') || n.includes('btc')) return `https://blockchair.com/bitcoin/transaction/${txHash}`
  return null
}

function getAddressExplorerUrl(network: string, address: string): string | null {
  if (!address) return null
  const n = (network || '').toLowerCase()
  if (n.includes('tron') || n.includes('trc20')) return `https://tronscan.org/#/address/${address}`
  if (n.includes('erc20') || n.includes('ethereum') || n.includes('arbitrum')) return `https://etherscan.io/address/${address}`
  if (n.includes('bitcoin') || n.includes('btc')) return `https://blockchair.com/bitcoin/address/${address}`
  return null
}

function TxHashLink({ hash, network }: { hash: string; network: string }) {
  const url = getExplorerUrl(network, hash)
  const short = hash.length > 20 ? `${hash.slice(0, 10)}...${hash.slice(-8)}` : hash
  if (url) {
    return (
      <Text copyable={{ text: hash }}>
        <a href={url} target="_blank" rel="noopener noreferrer">{short}</a>
      </Text>
    )
  }
  return <Text copyable style={{ wordBreak: 'break-all', fontSize: 13 }}>{hash}</Text>
}

function AddressLink({ address, network, label }: { address: string; network: string; label?: string }) {
  const url = getAddressExplorerUrl(network, address)
  const short = address.length > 20 ? `${address.slice(0, 8)}...${address.slice(-6)}` : address
  const display = label ? `${label} (${short})` : short
  if (url) {
    return (
      <Text copyable={{ text: address }}>
        <a href={url} target="_blank" rel="noopener noreferrer">{display}</a>
      </Text>
    )
  }
  return <Text copyable style={{ fontSize: 13 }}>{display}</Text>
}

function RechargeDetail({ record }: { record: any }) {
  const t = useTranslations('walletRecharges')

  const { data: detail, isLoading } = useQuery({
    queryKey: ['wallet-recharge-detail', record.id],
    queryFn: async () => {
      const res = await adminApi.getWalletRechargeDetail(record.id)
      return res.data?.data
    },
  })

  if (isLoading) {
    return <div style={{ padding: 24, textAlign: 'center' }}><Spin /></div>
  }

  const recharge = detail?.recharge || record
  const deposit = detail?.deposit
  const hotWallet = detail?.hot_wallet
  const network = recharge.network || ''

  const currentStep = (() => {
    if (deposit?.swept) return 4
    if (recharge.status === 'completed') return 3
    if (recharge.tx_hash) return 2
    if (recharge.wallet_address) return 1
    return 0
  })()

  return (
    <div>
      <Descriptions
        bordered
        size="small"
        column={{ xs: 1, sm: 2, md: 3 }}
        labelStyle={{ fontWeight: 500, whiteSpace: 'nowrap' }}
      >
        <Descriptions.Item label={t('network')}>
          {recharge.network || '—'}
        </Descriptions.Item>
        <Descriptions.Item label={t('cryptoAmount')}>
          {recharge.crypto_amount ? `${recharge.crypto_amount} ${recharge.currency}` : '—'}
        </Descriptions.Item>
        <Descriptions.Item label={t('exchangeRate')}>
          {recharge.exchange_rate ? `1 ${recharge.currency} = $${recharge.exchange_rate}` : '—'}
        </Descriptions.Item>
        <Descriptions.Item label={t('walletAddress')}>
          {recharge.wallet_address ? (
            <AddressLink address={recharge.wallet_address} network={network} />
          ) : '—'}
        </Descriptions.Item>
        <Descriptions.Item label={t('confirmations')}>
          {recharge.confirmations ?? 0}
        </Descriptions.Item>
      </Descriptions>

      <Divider orientation="left" style={{ marginTop: 20, marginBottom: 12 }}>
        {t('flowTitle')}
      </Divider>

      <Steps
        direction="vertical"
        size="small"
        current={currentStep}
        style={{ maxWidth: 800 }}
        items={[
          {
            title: t('flowOrderCreated'),
            icon: <FileTextOutlined />,
            description: (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>{t('orderNo')}: {recharge.order_no}</div>
                <div>{t('amountUsdLabel')}: ${recharge.amount_usd?.toLocaleString()} ({recharge.currency})</div>
                <div>{t('createdAt')}: {dayjs(recharge.created_at).format('YYYY-MM-DD HH:mm:ss')}</div>
              </Space>
            ),
            status: 'finish',
          },
          {
            title: t('flowAddressGenerated'),
            icon: <WalletOutlined />,
            description: recharge.wallet_address ? (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>
                  {t('walletAddress')}:{' '}
                  <AddressLink address={recharge.wallet_address} network={network} />
                </div>
                {deposit?.derivation_path && (
                  <div>{t('derivationPath')}: {deposit.derivation_path} (index: {deposit.derivation_index})</div>
                )}
              </Space>
            ) : t('flowWaiting'),
            status: recharge.wallet_address ? 'finish' : 'wait',
          },
          {
            title: t('flowPaymentDetected'),
            icon: <SwapOutlined />,
            description: recharge.tx_hash ? (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>
                  {t('txHash')}:{' '}
                  <TxHashLink hash={recharge.tx_hash} network={network} />
                </div>
                <div>
                  {t('flowDirection')}: {t('flowUserWallet')} → <AddressLink address={recharge.wallet_address} network={network} label={t('flowDepositAddr')} />
                </div>
                <div>{t('cryptoAmount')}: {recharge.crypto_amount} {recharge.currency}</div>
                <div>{t('confirmations')}: {recharge.confirmations ?? 0}</div>
              </Space>
            ) : t('flowWaitingPayment'),
            status: recharge.tx_hash ? 'finish' : 'wait',
          },
          {
            title: t('flowPaymentConfirmed'),
            icon: <SafetyCertificateOutlined />,
            description: recharge.status === 'completed' ? (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>{t('paidAt')}: {recharge.paid_at ? dayjs(recharge.paid_at).format('YYYY-MM-DD HH:mm:ss') : '—'}</div>
                <div>{t('amountUsdLabel')}: ${recharge.amount_usd?.toLocaleString()}</div>
              </Space>
            ) : t('flowWaitingConfirm'),
            status: recharge.status === 'completed' ? 'finish' : 'wait',
          },
          {
            title: t('flowSwept'),
            icon: <BankOutlined />,
            description: deposit?.swept ? (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>
                  {t('flowDirection')}:{' '}
                  <AddressLink address={recharge.wallet_address} network={network} label={t('flowDepositAddr')} />
                  {' → '}
                  {hotWallet ? (
                    <AddressLink address={hotWallet} network={network} label={t('flowHotWallet')} />
                  ) : t('flowHotWallet')}
                </div>
                {deposit.swept_tx_hash && (
                  <div>
                    {t('txHash')}:{' '}
                    <TxHashLink hash={deposit.swept_tx_hash} network={network} />
                  </div>
                )}
              </Space>
            ) : (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                {recharge.status === 'completed' ? (
                  <>
                    <div>
                      {t('flowDirection')}:{' '}
                      <AddressLink address={recharge.wallet_address} network={network} label={t('flowDepositAddr')} />
                      {' → '}
                      {hotWallet ? (
                        <AddressLink address={hotWallet} network={network} label={t('flowHotWallet')} />
                      ) : t('flowHotWallet')}
                    </div>
                    <div><Tag color="processing">{t('flowSweptPending')}</Tag></div>
                  </>
                ) : t('flowWaitingSweep')}
              </Space>
            ),
            status: deposit?.swept ? 'finish' : 'wait',
          },
        ]}
      />
    </div>
  )
}

export default function WalletRechargesPage() {
  const t = useTranslations('walletRecharges')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [statusFilter, setStatusFilter] = useState<string>('')

  const { data, isLoading } = useQuery({
    queryKey: ['wallet-recharges', page, statusFilter],
    queryFn: async () => {
      const params: any = { page, page_size: 10 }
      if (statusFilter) params.status = statusFilter
      const res = await adminApi.listWalletRecharges(params)
      return res.data
    },
  })

  const confirmMutation = useMutation({
    mutationFn: (id: number) => adminApi.confirmWalletRecharge(id),
    onSuccess: () => {
      message.success(t('confirmSuccess'))
      queryClient.invalidateQueries({ queryKey: ['wallet-recharges'] })
    },
    onError: (err: any) => {
      message.error(err?.response?.data?.error || tc('failed'))
    },
  })

  const columns = [
    {
      title: t('orderNo'),
      dataIndex: 'order_no',
      key: 'order_no',
      width: 180,
      render: (v: string) => <Text copyable style={{ fontSize: 12 }}>{v}</Text>,
    },
    {
      title: t('userId'),
      dataIndex: 'user_id',
      key: 'user_id',
      width: 80,
    },
    {
      title: t('amountUsd'),
      dataIndex: 'amount_usd',
      key: 'amount_usd',
      width: 100,
      render: (v: number) => <Text strong>${v?.toFixed(2)}</Text>,
    },
    {
      title: t('cryptoAmount'),
      key: 'crypto',
      width: 160,
      render: (_: any, r: any) => (
        <div>
          <div>{r.crypto_amount} {r.currency}</div>
          <Text type="secondary" style={{ fontSize: 11 }}>{r.network}</Text>
        </div>
      ),
    },
    {
      title: t('exchangeRate'),
      dataIndex: 'exchange_rate',
      key: 'exchange_rate',
      width: 100,
      render: (v: number) => v?.toFixed(4),
    },
    {
      title: t('txHash'),
      dataIndex: 'tx_hash',
      key: 'tx_hash',
      width: 160,
      ellipsis: true,
      render: (v: string) => v ? (
        <Tooltip title={v}>
          <Text copyable={{ text: v }} style={{ fontSize: 12, fontFamily: 'monospace' }}>
            {v.slice(0, 10)}...{v.slice(-6)}
          </Text>
        </Tooltip>
      ) : <Text type="secondary">—</Text>,
    },
    {
      title: t('confirmations'),
      dataIndex: 'confirmations',
      key: 'confirmations',
      width: 80,
      render: (v: number) => v || 0,
    },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (s: string) => (
        <Tag color={statusColors[s] || 'default'}>{t(`status_${s}`)}</Tag>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 150,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: t('paidAt'),
      dataIndex: 'paid_at',
      key: 'paid_at',
      width: 150,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: t('actions'),
      key: 'actions',
      width: 120,
      fixed: 'right' as const,
      render: (_: unknown, record: any) => {
        if (record.status === 'completed' || record.status === 'expired') return <Text type="secondary">—</Text>
        return (
          <Popconfirm
            title={t('confirmTitle')}
            description={t('confirmDesc')}
            onConfirm={() => confirmMutation.mutate(record.id)}
            okText={tc('confirm')}
            cancelText={tc('cancel')}
          >
            <Button
              type="primary"
              size="small"
              icon={<CheckCircleOutlined />}
              loading={confirmMutation.isPending}
            >
              {t('confirm')}
            </Button>
          </Popconfirm>
        )
      },
    },
  ]

  const expandedRowRender = useCallback((record: any) => (
    <RechargeDetail record={record} />
  ), [])

  return (
    <Card>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>{t('title')}</Title>
        <Space>
          <Select
            style={{ width: 140 }}
            placeholder={t('allStatuses')}
            allowClear
            value={statusFilter || undefined}
            onChange={(v) => { setStatusFilter(v || ''); setPage(1) }}
          >
            <Select.Option value="pending">{t('status_pending')}</Select.Option>
            <Select.Option value="submitted">{t('status_submitted')}</Select.Option>
            <Select.Option value="confirming">{t('status_confirming')}</Select.Option>
            <Select.Option value="completed">{t('status_completed')}</Select.Option>
            <Select.Option value="expired">{t('status_expired')}</Select.Option>
            <Select.Option value="failed">{t('status_failed')}</Select.Option>
          </Select>
        </Space>
      </div>

      <Table
        columns={columns}
        dataSource={data?.data || []}
        loading={isLoading}
        rowKey="id"
        expandable={{
          expandedRowRender,
          expandRowByClick: true,
        }}
        pagination={{
          current: page,
          pageSize: 10,
          total: data?.total || 0,
          onChange: (p) => setPage(p),
          showSizeChanger: false,
          showTotal: (total) => `${t('total')} ${total} ${t('records')}`,
        }}
        scroll={{ x: 1400 }}
      />
    </Card>
  )
}
