'use client'

import { useState, useCallback } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Popconfirm,
  Descriptions, Steps, Spin, Divider,
} from 'antd'
import {
  CheckCircleOutlined, WalletOutlined, SwapOutlined,
  SafetyCertificateOutlined, BankOutlined, FileTextOutlined,
} from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title, Text } = Typography

const statusColors: Record<string, string> = {
  pending: 'processing',
  completed: 'success',
  failed: 'error',
}

function getExplorerUrl(network: string, txHash: string): string | null {
  if (!txHash) return null
  const n = (network || '').toLowerCase()
  if (n.includes('tron') || n.includes('trc20')) {
    return `https://tronscan.org/#/transaction/${txHash}`
  }
  if (n.includes('erc20') || n.includes('ethereum')) {
    return `https://etherscan.io/tx/${txHash}`
  }
  if (n.includes('bitcoin') || n.includes('btc')) {
    return `https://blockchair.com/bitcoin/transaction/${txHash}`
  }
  return null
}

function getAddressExplorerUrl(network: string, address: string): string | null {
  if (!address) return null
  const n = (network || '').toLowerCase()
  if (n.includes('tron') || n.includes('trc20')) {
    return `https://tronscan.org/#/address/${address}`
  }
  if (n.includes('erc20') || n.includes('ethereum')) {
    return `https://etherscan.io/address/${address}`
  }
  if (n.includes('bitcoin') || n.includes('btc')) {
    return `https://blockchair.com/bitcoin/address/${address}`
  }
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
  const t = useTranslations('electricityPage')

  const { data: detail, isLoading } = useQuery({
    queryKey: ['electricity-recharge-detail', record.id],
    queryFn: async () => {
      const res = await adminApi.getElectricityRechargeDetail(record.id)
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
          {recharge.crypto_amount ? `${recharge.crypto_amount} ${recharge.payment_method}` : '—'}
        </Descriptions.Item>
        <Descriptions.Item label={t('exchangeRate')}>
          {recharge.exchange_rate ? `1 ${recharge.payment_method} = $${recharge.exchange_rate}` : '—'}
        </Descriptions.Item>
        <Descriptions.Item label={t('bonusAmount')}>
          {recharge.bonus_amount > 0 ? `$${recharge.bonus_amount.toLocaleString()}` : '—'}
        </Descriptions.Item>
        <Descriptions.Item label={t('balanceAfter')}>
          {recharge.balance_after > 0 ? `$${recharge.balance_after.toLocaleString()}` : '—'}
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
                <div>{t('amount')}: ${recharge.amount?.toLocaleString()} {recharge.payment_method}</div>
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
                <div>{t('cryptoAmount')}: {recharge.crypto_amount} {recharge.payment_method}</div>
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
                <div>{t('actualAmount')}: ${recharge.actual_amount?.toLocaleString()}</div>
                <div>{t('balanceAfter')}: ${recharge.balance_after?.toLocaleString()}</div>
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

export default function ElectricityRechargePage() {
  const t = useTranslations('electricityPage')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)

  const statusTextMap: Record<string, string> = {
    pending: t('statusPending'),
    completed: t('statusCompleted'),
    failed: t('statusFailed'),
  }

  const { data, isLoading } = useQuery({
    queryKey: ['electricity-recharges', page],
    queryFn: async () => {
      const res = await adminApi.listElectricityRecharges({ page, page_size: 10 })
      return res.data
    },
  })

  const confirmMutation = useMutation({
    mutationFn: (id: number) => adminApi.confirmElectricityRecharge(id),
    onSuccess: () => {
      message.success(t('confirmSuccess'))
      queryClient.invalidateQueries({ queryKey: ['electricity-recharges'] })
    },
    onError: (err: any) => {
      message.error(err?.response?.data?.error || 'Error')
    },
  })

  const columns = [
    {
      title: t('orderNo'),
      dataIndex: 'order_no',
      key: 'order_no',
      width: 180,
    },
    {
      title: t('userId'),
      dataIndex: 'user_id',
      key: 'user_id',
      width: 80,
    },
    {
      title: t('amount'),
      dataIndex: 'amount',
      key: 'amount',
      width: 120,
      render: (v: number) => `$${v.toLocaleString()}`,
    },
    {
      title: t('discount'),
      dataIndex: 'discount',
      key: 'discount',
      width: 80,
      render: (v: string) => v || '—',
    },
    {
      title: t('actualAmount'),
      dataIndex: 'actual_amount',
      key: 'actual_amount',
      width: 120,
      render: (v: number) => `$${v.toLocaleString()}`,
    },
    {
      title: t('paymentMethod'),
      dataIndex: 'payment_method',
      key: 'payment_method',
      width: 100,
    },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => (
        <Tag color={statusColors[status] || 'default'}>
          {statusTextMap[status] || status}
        </Tag>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 170,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: t('paidAt'),
      dataIndex: 'paid_at',
      key: 'paid_at',
      width: 170,
      render: (v: string) => v ? dayjs(v).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: t('actions'),
      key: 'actions',
      width: 140,
      render: (_: unknown, record: any) => {
        if (record.status !== 'pending') return '-'
        return (
          <Popconfirm
            title={t('confirmTitle')}
            onConfirm={() => confirmMutation.mutate(record.id)}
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
      <Space style={{ marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>{t('title')}</Title>
      </Space>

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
        }}
        scroll={{ x: 1200 }}
      />
    </Card>
  )
}
