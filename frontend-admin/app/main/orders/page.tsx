'use client'

import { useState } from 'react'
import {
  Card, Table, Tag, Button, Space, Typography, message, Modal, Select, Form, Input,
  Descriptions, Steps, Divider, Alert, Spin,
} from 'antd'
import {
  EyeOutlined, TruckOutlined, CheckCircleOutlined, CloseCircleOutlined, DollarOutlined,
  FileTextOutlined, WalletOutlined, SwapOutlined, SafetyCertificateOutlined, BankOutlined,
  RadarChartOutlined,
} from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@/lib/api'
import dayjs from 'dayjs'

const { Title, Text } = Typography

const statusColors: Record<string, string> = {
  pending: 'orange',
  paid: 'blue',
  processing: 'cyan',
  shipping: 'geekblue',
  delivered: 'green',
  completed: 'green',
  cancelled: 'default',
  refunded: 'red',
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

function PaymentFlowTimeline({ payment, t }: { payment: any; t: any }) {
  const deposit = payment.deposit
  const hotWallet = payment.hot_wallet
  const network = payment.payment_network || ''

  const currentStep = (() => {
    if (deposit?.swept) return 4
    if (payment.status === 'paid') return 3
    if (payment.tx_hash) return 2
    if (payment.wallet_address) return 1
    return 0
  })()

  return (
    <div style={{ padding: '8px 0' }}>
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
                <div>{t('paymentNo')}: {payment.payment_no}</div>
                <div>{t('amount')}: ${(payment.amount || 0).toFixed(2)}</div>
                <div>{t('paymentMethodLabel')}: {payment.payment_method} / {payment.payment_network || '-'}</div>
                <div>{t('createdAt')}: {dayjs(payment.created_at).format('YYYY-MM-DD HH:mm:ss')}</div>
              </Space>
            ),
            status: 'finish',
          },
          {
            title: t('flowAddressGenerated'),
            icon: <WalletOutlined />,
            description: payment.wallet_address ? (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>
                  {t('walletAddress')}:{' '}
                  <AddressLink address={payment.wallet_address} network={network} />
                </div>
                {deposit?.derivation_path && (
                  <div>{t('derivationPath')}: {deposit.derivation_path} (index: {deposit.derivation_index})</div>
                )}
              </Space>
            ) : t('flowWaiting'),
            status: payment.wallet_address ? 'finish' : 'wait',
          },
          {
            title: t('flowPaymentDetected'),
            icon: <SwapOutlined />,
            description: payment.tx_hash ? (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>
                  {t('txHash')}:{' '}
                  <TxHashLink hash={payment.tx_hash} network={network} />
                </div>
                <div>
                  {t('flowDirection')}: {t('flowUserWallet')} → <AddressLink address={payment.wallet_address} network={network} label={t('flowDepositAddr')} />
                </div>
                {payment.crypto_amount && (
                  <div>{t('cryptoAmount')}: {payment.crypto_amount} {payment.crypto_currency}</div>
                )}
                <div>{t('confirmations')}: {payment.confirmations ?? 0}</div>
              </Space>
            ) : t('flowWaitingPayment'),
            status: payment.tx_hash ? 'finish' : 'wait',
          },
          {
            title: t('flowPaymentConfirmed'),
            icon: <SafetyCertificateOutlined />,
            description: payment.status === 'paid' ? (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>{t('createdAt')}: {payment.paid_at ? dayjs(payment.paid_at).format('YYYY-MM-DD HH:mm:ss') : '—'}</div>
              </Space>
            ) : t('flowWaitingConfirm'),
            status: payment.status === 'paid' ? 'finish' : 'wait',
          },
          {
            title: t('flowSwept'),
            icon: <BankOutlined />,
            description: deposit?.swept ? (
              <Space direction="vertical" size={2} style={{ fontSize: 13 }}>
                <div>
                  {t('flowDirection')}:{' '}
                  <AddressLink address={payment.wallet_address} network={network} label={t('flowDepositAddr')} />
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
                {payment.status === 'paid' ? (
                  <>
                    <div>
                      {t('flowDirection')}:{' '}
                      <AddressLink address={payment.wallet_address} network={network} label={t('flowDepositAddr')} />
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

export default function OrdersPage() {
  const t = useTranslations('orders')
  const tc = useTranslations('common')
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [statusFilter, setStatusFilter] = useState('')
  const [detailModal, setDetailModal] = useState(false)
  const [currentOrder, setCurrentOrder] = useState<any>(null)
  const [shippingModal, setShippingModal] = useState(false)
  const [shippingForm] = Form.useForm()
  const [confirmPayModal, setConfirmPayModal] = useState(false)
  const [confirmPayForm] = Form.useForm()
  const [offlineConfirmModal, setOfflineConfirmModal] = useState(false)
  const [offlineConfirmForm] = Form.useForm()
  const [scanModal, setScanModal] = useState(false)
  const [scanResult, setScanResult] = useState<any>(null)
  const [scanLoading, setScanLoading] = useState(false)

  const statusText: Record<string, string> = {
    pending: t('statusPending'),
    paid: t('statusPaid'),
    processing: t('statusProcessing'),
    shipping: t('statusShipping'),
    delivered: t('statusDelivered'),
    completed: t('statusCompleted'),
    cancelled: t('statusCancelled'),
    refunded: t('statusRefunded'),
  }

  const { data, isLoading } = useQuery({
    queryKey: ['orders', page, statusFilter],
    queryFn: async () => {
      const params: any = { page, page_size: 10 }
      if (statusFilter) params.status = statusFilter
      const res = await adminApi.listOrders(params)
      return res.data
    },
  })

  const statusMutation = useMutation({
    mutationFn: ({ id, status }: { id: number; status: string }) =>
      adminApi.updateOrderStatus(id, status),
    onSuccess: () => {
      message.success(t('statusUpdateSuccess'))
      queryClient.invalidateQueries({ queryKey: ['orders'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const shippingMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: any }) =>
      adminApi.updateOrderShipping(id, data),
    onSuccess: () => {
      message.success(t('shippingUpdateSuccess'))
      setShippingModal(false)
      shippingForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['orders'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const confirmPayMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: { payment_no: string; tx_hash?: string } }) =>
      adminApi.confirmPayment(id, data),
    onSuccess: () => {
      message.success(t('paymentConfirmSuccess'))
      setConfirmPayModal(false)
      confirmPayForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['orders'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const offlineConfirmMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: { payment_method: string; remark?: string } }) =>
      adminApi.offlineConfirm(id, data),
    onSuccess: () => {
      message.success(t('offlineConfirmSuccess'))
      setOfflineConfirmModal(false)
      offlineConfirmForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['orders'] })
    },
    onError: (err: any) => {
      message.error(err.response?.data?.error || tc('failed'))
    },
  })

  const handleConfirmPay = async (record: any) => {
    try {
      const res = await adminApi.getOrder(record.id)
      setCurrentOrder(res.data?.data || res.data)
    } catch {
      setCurrentOrder(record)
    }
    confirmPayForm.resetFields()
    setConfirmPayModal(true)
  }

  const handleOfflineConfirm = (record: any) => {
    setCurrentOrder(record)
    offlineConfirmForm.resetFields()
    setOfflineConfirmModal(true)
  }

  const handleViewDetail = async (record: any) => {
    try {
      const res = await adminApi.getOrder(record.id)
      setCurrentOrder(res.data?.data || res.data)
      setDetailModal(true)
    } catch {
      setCurrentOrder(record)
      setDetailModal(true)
    }
  }

  const handleShipping = (record: any) => {
    setCurrentOrder(record)
    shippingForm.setFieldsValue({
      tracking_no: record.tracking_no,
      shipping_company: record.shipping_company,
    })
    setShippingModal(true)
  }

  const handleScanPayment = async (record: any) => {
    setCurrentOrder(record)
    setScanResult(null)
    setScanLoading(true)
    setScanModal(true)
    try {
      const res = await adminApi.scanPayment(record.id)
      setScanResult(res.data)
      if (res.data?.confirmed) {
        queryClient.invalidateQueries({ queryKey: ['orders'] })
      }
    } catch (err: any) {
      setScanResult({ error: err.response?.data?.error || t('scanRequestFailed') })
    } finally {
      setScanLoading(false)
    }
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', key: 'id', width: 70 },
    { title: t('orderNo'), dataIndex: 'order_no', key: 'order_no', width: 180 },
    { title: t('userId'), dataIndex: 'user_id', key: 'user_id', width: 80 },
    {
      title: t('amount'),
      dataIndex: 'payable_amount',
      key: 'payable_amount',
      render: (v: number) => `$${(v || 0).toFixed(2)}`,
    },
    { title: t('itemCount'), dataIndex: 'item_count', key: 'item_count', width: 80 },
    {
      title: t('status'),
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (s: string) => <Tag color={statusColors[s] || 'default'}>{statusText[s] || s}</Tag>,
    },
    {
      title: t('paymentStatus'),
      dataIndex: 'payment_status',
      key: 'payment_status',
      width: 100,
      render: (s: string) => <Tag>{s}</Tag>,
    },
    {
      title: t('createdAt'),
      dataIndex: 'created_at',
      key: 'created_at',
      width: 160,
      render: (time: string) => dayjs(time).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: t('actions'),
      key: 'action',
      width: 280,
      render: (record: any) => (
        <Space wrap>
          <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => handleViewDetail(record)}>
            {tc('details')}
          </Button>
          {record.status === 'pending' && (
            <>
              <Button type="link" size="small" icon={<CheckCircleOutlined />} style={{ color: '#52c41a' }} onClick={() => handleConfirmPay(record)}>
                {t('confirmPayment')}
              </Button>
              <Button type="link" size="small" icon={<DollarOutlined />} style={{ color: '#1677ff' }} onClick={() => handleOfflineConfirm(record)}>
                {t('offlineConfirm')}
              </Button>
              <Button type="link" size="small" icon={<RadarChartOutlined />} style={{ color: '#722ed1' }} onClick={() => handleScanPayment(record)}>
                {t('onChainScan')}
              </Button>
            </>
          )}
          {(record.status === 'paid' || record.status === 'processing') && (
            <Button type="link" size="small" icon={<TruckOutlined />} onClick={() => handleShipping(record)}>
              {t('ship')}
            </Button>
          )}
          {record.status === 'pending' && (
            <Button
              type="link" size="small" danger icon={<CloseCircleOutlined />}
              onClick={() => {
                Modal.confirm({
                  title: t('confirmCancelOrder'),
                  content: t('confirmCancelOrderContent'),
                  okText: tc('confirm'),
                  cancelText: tc('cancel'),
                  onOk: () => statusMutation.mutate({ id: record.id, status: 'cancelled' }),
                })
              }}
            >
              {tc('cancel')}
            </Button>
          )}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>{t('title')}</Title>
        <Select
          value={statusFilter}
          onChange={setStatusFilter}
          style={{ width: 150 }}
          placeholder={t('statusFilter')}
          allowClear
        >
          <Select.Option value="">{t('allStatus')}</Select.Option>
          {Object.keys(statusText).map((key) => (
            <Select.Option key={key} value={key}>{statusText[key]}</Select.Option>
          ))}
        </Select>
      </div>

      <Card>
        <Table
          columns={columns}
          dataSource={data?.data || []}
          rowKey="id"
          loading={isLoading}
          scroll={{ x: 1100 }}
          pagination={{
            current: page,
            pageSize: 10,
            total: data?.total || 0,
            onChange: setPage,
            showTotal: (total) => tc('total', { count: total }),
          }}
        />
      </Card>

      {/* Order Detail Modal */}
      <Modal
        title={`${t('orderDetail')} - ${currentOrder?.order_no || currentOrder?.order?.order_no || ''}`}
        open={detailModal}
        onCancel={() => setDetailModal(false)}
        footer={null}
        width={800}
      >
        {currentOrder && (() => {
          const order = currentOrder.order || currentOrder
          const payments = currentOrder.payments || []
          const items = currentOrder.items || []
          return (
            <>
              <Descriptions column={2} bordered size="small">
                <Descriptions.Item label={t('orderNo')}>{order.order_no}</Descriptions.Item>
                <Descriptions.Item label={t('userId')}>{order.user_id}</Descriptions.Item>
                <Descriptions.Item label={t('status')}>
                  <Tag color={statusColors[order.status]}>{statusText[order.status] || order.status}</Tag>
                </Descriptions.Item>
                <Descriptions.Item label={t('paymentStatus')}>{order.payment_status}</Descriptions.Item>
                <Descriptions.Item label={t('amount')}>${(order.payable_amount || 0).toFixed(2)}</Descriptions.Item>
                <Descriptions.Item label={t('itemCount')}>{order.item_count || items.length}</Descriptions.Item>
                <Descriptions.Item label={t('paymentMethodLabel')}>{order.payment_method || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('paymentNetwork')}>{order.payment_network || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('shippingName')}>{order.shipping_name || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('shippingPhone')}>{order.shipping_phone || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('shippingAddress')} span={2}>{order.shipping_address || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('trackingNo')}>{order.tracking_no || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('shippingCompany')}>{order.shipping_company || '-'}</Descriptions.Item>
                <Descriptions.Item label={t('createdAt')}>{dayjs(order.created_at).format('YYYY-MM-DD HH:mm:ss')}</Descriptions.Item>
                <Descriptions.Item label={t('remark')}>{order.remark || '-'}</Descriptions.Item>
              </Descriptions>

              {payments && payments.length > 0 && (
                <div style={{ marginTop: 16 }}>
                  {payments.map((p: any, idx: number) => (
                    <div key={p.id || idx}>
                      <Divider orientation="left" style={{ marginTop: 20, marginBottom: 12 }}>
                        {t('flowTitle')} — {p.payment_no}
                      </Divider>
                      <PaymentFlowTimeline payment={p} t={t} />
                    </div>
                  ))}
                </div>
              )}
            </>
          )
        })()}
      </Modal>

      {/* Shipping Modal */}
      <Modal
        title={t('updateShipping')}
        open={shippingModal}
        onCancel={() => { setShippingModal(false); shippingForm.resetFields() }}
        onOk={() => shippingForm.submit()}
        confirmLoading={shippingMutation.isPending}
      >
        <Form
          form={shippingForm}
          layout="vertical"
          onFinish={(values) => shippingMutation.mutate({ id: currentOrder.id || currentOrder.order?.id, data: values })}
        >
          <Form.Item name="shipping_company" label={t('shippingCompany')} rules={[{ required: true }]}>
            <Input placeholder={t('shippingCompanyPlaceholder')} />
          </Form.Item>
          <Form.Item name="tracking_no" label={t('trackingNo')} rules={[{ required: true }]}>
            <Input placeholder={t('trackingNoPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>

      {/* Confirm Payment Modal */}
      <Modal
        title={t('confirmPayment')}
        open={confirmPayModal}
        onCancel={() => { setConfirmPayModal(false); confirmPayForm.resetFields() }}
        footer={null}
        width={700}
      >
        {(() => {
          const order = currentOrder?.order || currentOrder
          const payments = currentOrder?.payments || []
          return (
            <>
              <div style={{ marginBottom: 16, padding: '12px 16px', background: '#f6f6f6', borderRadius: 6 }}>
                <p style={{ margin: '0 0 4px', color: '#666' }}>{t('orderNo')}: <strong>{order?.order_no}</strong></p>
                <p style={{ margin: '0 0 4px', color: '#666' }}>{t('amount')}: <strong>${(order?.payable_amount || 0).toFixed(2)}</strong></p>
                <p style={{ margin: 0, color: '#666' }}>{t('paymentMethodLabel')}: <strong>{order?.payment_method || '-'} / {order?.payment_network || '-'}</strong></p>
              </div>

              {payments && payments.length > 0 ? (
                <div>
                  <Typography.Text strong style={{ display: 'block', marginBottom: 8 }}>{t('existingPayments')}</Typography.Text>
                  <Table
                    dataSource={payments.filter((p: any) => p.status === 'pending')}
                    rowKey="id"
                    size="small"
                    pagination={false}
                    locale={{ emptyText: t('noPaymentRecords') }}
                    columns={[
                      { title: t('paymentNo'), dataIndex: 'payment_no', key: 'payment_no', width: 160, ellipsis: true },
                      { title: t('paymentMethodLabel'), dataIndex: 'payment_method', key: 'payment_method', width: 80 },
                      { title: t('paymentNetwork'), dataIndex: 'payment_network', key: 'payment_network', width: 120 },
                      {
                        title: t('walletAddress'),
                        dataIndex: 'wallet_address',
                        key: 'wallet_address',
                        ellipsis: true,
                        render: (v: string) => <span style={{ fontFamily: 'monospace', fontSize: 11 }}>{v || '-'}</span>,
                      },
                      {
                        title: t('txHash'),
                        dataIndex: 'tx_hash',
                        key: 'tx_hash',
                        ellipsis: true,
                        render: (v: string) => <span style={{ fontFamily: 'monospace', fontSize: 11 }}>{v || '-'}</span>,
                      },
                      {
                        title: t('actions'),
                        key: 'action',
                        width: 100,
                        render: (record: any) => (
                          <Button
                            type="primary"
                            size="small"
                            loading={confirmPayMutation.isPending}
                            onClick={() => {
                              Modal.confirm({
                                title: t('confirmPayment'),
                                content: `${t('paymentNo')}: ${record.payment_no}`,
                                onOk: () => confirmPayMutation.mutate({
                                  id: order.id,
                                  data: { payment_no: record.payment_no, tx_hash: record.tx_hash || '' },
                                }),
                              })
                            }}
                          >
                            {tc('confirm')}
                          </Button>
                        ),
                      },
                    ]}
                  />
                </div>
              ) : (
                <div style={{ textAlign: 'center', padding: '24px 0', color: '#999' }}>
                  {t('noPaymentRecords')}
                </div>
              )}
            </>
          )
        })()}
      </Modal>

      {/* Offline Confirm Modal */}
      <Modal
        title={t('offlineConfirmTitle')}
        open={offlineConfirmModal}
        onCancel={() => { setOfflineConfirmModal(false); offlineConfirmForm.resetFields() }}
        onOk={() => offlineConfirmForm.submit()}
        confirmLoading={offlineConfirmMutation.isPending}
      >
        <div style={{ marginBottom: 16, padding: '12px 16px', background: '#fff7e6', borderRadius: 6, border: '1px solid #ffd591' }}>
          <p style={{ margin: '0 0 4px', color: '#d48806', fontWeight: 500 }}>{t('offlineConfirmDesc')}</p>
        </div>
        <div style={{ marginBottom: 16, padding: '12px 16px', background: '#f6f6f6', borderRadius: 6 }}>
          <p style={{ margin: '0 0 4px', color: '#666' }}>{t('orderNo')}: <strong>{currentOrder?.order_no || currentOrder?.order?.order_no}</strong></p>
          <p style={{ margin: 0, color: '#666' }}>{t('amount')}: <strong>${(currentOrder?.payable_amount || currentOrder?.order?.payable_amount || 0).toFixed(2)}</strong></p>
        </div>
        <Form
          form={offlineConfirmForm}
          layout="vertical"
          onFinish={(values) => offlineConfirmMutation.mutate({ id: currentOrder.id || currentOrder.order?.id, data: values })}
        >
          <Form.Item name="payment_method" label={t('offlinePaymentMethod')} rules={[{ required: true, message: t('offlinePaymentMethodRequired') }]}>
            <Select placeholder={t('offlinePaymentMethodPlaceholder')}>
              <Select.Option value="bank_transfer">{t('offlineMethodBank')}</Select.Option>
              <Select.Option value="cash">{t('offlineMethodCash')}</Select.Option>
              <Select.Option value="wire">{t('offlineMethodWire')}</Select.Option>
              <Select.Option value="other">{t('offlineMethodOther')}</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item name="remark" label={t('adminRemark')}>
            <Input.TextArea rows={3} placeholder={t('adminRemarkPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>

      {/* Scan Payment Modal */}
      <Modal
        title={
          <Space>
            <RadarChartOutlined style={{ color: '#722ed1' }} />
            {t('onChainScanPay')}
          </Space>
        }
        open={scanModal}
        onCancel={() => { setScanModal(false); setScanResult(null) }}
        footer={
          <Button onClick={() => { setScanModal(false); setScanResult(null) }}>{t('close')}</Button>
        }
        width={560}
      >
        <div style={{ marginBottom: 16, padding: '10px 14px', background: '#f6f6f6', borderRadius: 6 }}>
          <p style={{ margin: '0 0 2px', color: '#666' }}>{t('orderNo')}: <strong>{currentOrder?.order_no}</strong></p>
          <p style={{ margin: 0, color: '#666' }}>{t('amount')}: <strong>${(currentOrder?.payable_amount || 0).toFixed(2)}</strong></p>
        </div>

        {scanLoading && (
          <div style={{ textAlign: 'center', padding: '32px 0' }}>
            <Spin size="large" />
            <p style={{ marginTop: 12, color: '#666' }}>{t('queryingBlockchain')}</p>
          </div>
        )}

        {!scanLoading && scanResult && (
          <>
            {scanResult.error && (
              <Alert type="error" message={t("scanFailed")} description={scanResult.error} showIcon style={{ marginBottom: 12 }} />
            )}

            {!scanResult.error && (
              <>
                {scanResult.confirmed ? (
                  <Alert type="success" message={t("paymentConfirmed")} description={t("paymentConfirmedDesc")} showIcon style={{ marginBottom: 12 }} />
                ) : scanResult.matched_tx_hash ? (
                  <Alert type="warning" message={t("txDetectedInsufficient")} description={t('txDetectedInsufficientDesc', { confirmations: scanResult.confirmations, required: scanResult.required_confirm })} showIcon style={{ marginBottom: 12 }} />
                ) : (
                  <Alert type="info" message={t("noMatchingTx")} description={t('noMatchingTxDesc', { count: scanResult.tx_count ?? 0 })} showIcon style={{ marginBottom: 12 }} />
                )}

                <Descriptions size="small" bordered column={1}>
                  <Descriptions.Item label={t("network")}>{scanResult.network}</Descriptions.Item>
                  <Descriptions.Item label={t("recipientAddress")}>
                    <span style={{ fontFamily: 'monospace', fontSize: 11, wordBreak: 'break-all' }}>
                      {scanResult.wallet_address}
                    </span>
                  </Descriptions.Item>
                  <Descriptions.Item label={t("expectedCurrencyAmount")}>
                    {scanResult.currency} {scanResult.expected_amount}
                  </Descriptions.Item>
                  <Descriptions.Item label={t("scannedTxCount")}>{scanResult.tx_count ?? '-'}</Descriptions.Item>
                  {scanResult.matched_tx_hash && (
                    <>
                      <Descriptions.Item label={t("matchedTx")}>
                        {(() => {
                          const url = getExplorerUrl(scanResult.network, scanResult.matched_tx_hash)
                          return url ? (
                            <a href={url} target="_blank" rel="noopener noreferrer" style={{ fontFamily: 'monospace', fontSize: 11 }}>
                              {scanResult.matched_tx_hash.slice(0, 12)}...{scanResult.matched_tx_hash.slice(-8)}
                            </a>
                          ) : (
                            <span style={{ fontFamily: 'monospace', fontSize: 11 }}>{scanResult.matched_tx_hash}</span>
                          )
                        })()}
                      </Descriptions.Item>
                      <Descriptions.Item label={t("actualAmount")}>{scanResult.matched_token} {scanResult.matched_amount}</Descriptions.Item>
                      <Descriptions.Item label={t("confirmationsRequired")}>{scanResult.confirmations} / {scanResult.required_confirm}</Descriptions.Item>
                    </>
                  )}
                </Descriptions>
              </>
            )}
          </>
        )}
      </Modal>
    </div>
  )
}
