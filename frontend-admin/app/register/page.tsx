'use client'

import { useState } from 'react'
import { useRouter, Link } from '@/i18n/navigation'
import { Form, Input, Button, Card, message, Typography, Space, Alert } from 'antd'
import {
  LockOutlined,
  MailOutlined,
  SafetyCertificateOutlined,
  KeyOutlined,
} from '@ant-design/icons'
import { useTranslations } from 'next-intl'
import { authApi } from '@/lib/api'

const { Title, Text } = Typography

interface RegisterForm {
  email: string
  password: string
  confirmPassword: string
  inviteCode: string
}

export default function RegisterPage() {
  const router = useRouter()
  const t = useTranslations('adminRegister')
  const [loading, setLoading] = useState(false)
  const [form] = Form.useForm()

  const handleRegister = async (values: RegisterForm) => {
    if (values.password !== values.confirmPassword) {
      message.error(t('passwordMismatch'))
      return
    }

    setLoading(true)
    try {
      await authApi.register(values.email, values.password, values.inviteCode)
      message.success(t('registerSuccess'))
      router.push('/login')
    } catch (error: any) {
      const errorMsg = error.response?.data?.error || t('registerFailed')
      message.error(errorMsg)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={{
      minHeight: '100vh',
      display: 'flex',
      justifyContent: 'center',
      alignItems: 'center',
      background: 'linear-gradient(135deg, #0f0c29 0%, #302b63 50%, #24243e 100%)',
      position: 'relative',
      overflow: 'hidden',
    }}>
      <div style={{
        position: 'absolute',
        top: '-10%',
        right: '-5%',
        width: 400,
        height: 400,
        borderRadius: '50%',
        background: 'radial-gradient(circle, rgba(99, 102, 241, 0.15) 0%, transparent 70%)',
      }} />
      <div style={{
        position: 'absolute',
        bottom: '-15%',
        left: '-5%',
        width: 500,
        height: 500,
        borderRadius: '50%',
        background: 'radial-gradient(circle, rgba(139, 92, 246, 0.1) 0%, transparent 70%)',
      }} />

      <Card
        style={{
          width: 420,
          boxShadow: '0 8px 32px rgba(0, 0, 0, 0.3)',
          borderRadius: 16,
          border: '1px solid rgba(255, 255, 255, 0.08)',
          background: 'rgba(255, 255, 255, 0.98)',
        }}
        styles={{ body: { padding: '40px 32px' } }}
      >
        <div style={{ textAlign: 'center', marginBottom: 28 }}>
          <div style={{
            width: 56,
            height: 56,
            borderRadius: 14,
            background: 'linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            margin: '0 auto 16px',
          }}>
            <SafetyCertificateOutlined style={{ fontSize: 28, color: '#fff' }} />
          </div>
          <Title level={3} style={{ marginBottom: 4, color: '#1a1a2e' }}>{t('title')}</Title>
          <Text type="secondary">{t('subtitle')}</Text>
        </div>

        <Alert
          message={t('inviteAlert')}
          type="info"
          showIcon
          style={{ marginBottom: 24, borderRadius: 8 }}
        />

        <Form
          form={form}
          onFinish={handleRegister}
          layout="vertical"
          size="large"
        >
          <Form.Item
            name="email"
            rules={[
              { required: true, message: t('emailRequired') },
              { type: 'email', message: t('emailInvalid') },
            ]}
          >
            <Input
              prefix={<MailOutlined style={{ color: '#bfbfbf' }} />}
              placeholder={t('emailPlaceholder')}
              style={{ borderRadius: 8, height: 44 }}
            />
          </Form.Item>

          <Form.Item
            name="inviteCode"
            rules={[{ required: true, message: t('inviteCodeRequired') }]}
          >
            <Input
              prefix={<KeyOutlined style={{ color: '#bfbfbf' }} />}
              placeholder={t('inviteCode')}
              style={{ borderRadius: 8, height: 44 }}
            />
          </Form.Item>

          <Form.Item
            name="password"
            rules={[
              { required: true, message: t('passwordRequired') },
              { min: 8, message: t('passwordMin') },
              { max: 20, message: t('passwordMax') },
            ]}
          >
            <Input.Password
              prefix={<LockOutlined style={{ color: '#bfbfbf' }} />}
              placeholder={t('passwordPlaceholder')}
              style={{ borderRadius: 8, height: 44 }}
            />
          </Form.Item>

          <Form.Item
            name="confirmPassword"
            dependencies={['password']}
            rules={[
              { required: true, message: t('confirmRequired') },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('password') === value) {
                    return Promise.resolve()
                  }
                  return Promise.reject(new Error(t('passwordMismatch')))
                },
              }),
            ]}
          >
            <Input.Password
              prefix={<LockOutlined style={{ color: '#bfbfbf' }} />}
              placeholder={t('confirmPassword')}
              style={{ borderRadius: 8, height: 44 }}
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 16 }}>
            <Button
              type="primary"
              htmlType="submit"
              loading={loading}
              block
              style={{
                height: 44,
                borderRadius: 8,
                background: 'linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)',
                border: 'none',
                fontWeight: 500,
                fontSize: 15,
              }}
            >
              {t('registerButton')}
            </Button>
          </Form.Item>
        </Form>

        <div style={{ textAlign: 'center' }}>
          <Space>
            <Text type="secondary" style={{ fontSize: 13 }}>{t('hasAccount')}</Text>
            <Link href="/login" style={{ fontSize: 13, fontWeight: 500 }}>
              {t('backToLogin')}
            </Link>
          </Space>
        </div>
      </Card>
    </div>
  )
}
