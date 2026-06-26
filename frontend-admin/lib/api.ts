import axios from 'axios'

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1'

export const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Request interceptor - add auth token
api.interceptors.request.use(
  (config) => {
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('admin_token')
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Response interceptor - handle errors
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401 || error.response?.status === 403) {
      if (typeof window !== 'undefined') {
        localStorage.removeItem('admin_token')
        window.location.href = '/admin/login'
      }
    }
    return Promise.reject(error)
  }
)

// Admin API functions
export const adminApi = {
  // Dashboard
  getDashboard: () => api.get('/admin/dashboard'),

  // Users
  listUsers: (params?: any) => api.get('/admin/users', { params }),
  getUser: (id: number) => api.get(`/admin/users/${id}`),
  updateUser: (id: number, data: any) => api.put(`/admin/users/${id}`, data),
  updateUserStatus: (id: number, status: string) =>
    api.put(`/admin/users/${id}/status`, { status }),

  // Admin management
  listAdmins: (params?: any) => api.get('/admin/admins', { params }),
  getAdmin: (id: number) => api.get(`/admin/admins/${id}`),
  createAdmin: (data: { email: string; username: string; password: string }) =>
    api.post('/admin/admins', data),
  updateAdmin: (id: number, data: any) => api.put(`/admin/admins/${id}`, data),
  updateAdminStatus: (id: number, status: string) =>
    api.put(`/admin/admins/${id}/status`, { status }),
  resetAdminPassword: (id: number, newPassword: string) =>
    api.put(`/admin/admins/${id}/password`, { new_password: newPassword }),
  deleteAdmin: (id: number) => api.delete(`/admin/admins/${id}`),

  // Current admin profile
  getProfile: () => api.get('/admin/profile'),

  // Miner management - base miners
  listMiners: (params?: any) => api.get('/admin/miners', { params }),
  getMiner: (idOrSlug: string) => api.get(`/admin/miners/${idOrSlug}`),
  createMiner: (data: any) => api.post('/admin/miners', data),
  updateMiner: (id: number, data: any) => api.put(`/admin/miners/${id}`, data),
  deleteMiner: (id: number) => api.delete(`/admin/miners/${id}`),
  uploadMinerImage: (file: File) => {
    const formData = new FormData()
    formData.append('image', file)
    return api.post('/admin/miners/upload-image', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },

  // Miner management - hosted miners
  listHostedMiners: (params?: any) => api.get('/admin/miners/hosted', { params }),
  getHostedMiner: (idOrSlug: string) => api.get(`/admin/miners/hosted/${idOrSlug}`),
  createHostedMiner: (data: any) => api.post('/admin/miners/hosted', data),
  updateHostedMiner: (id: number, data: any) => api.put(`/admin/miners/hosted/${id}`, data),
  deleteHostedMiner: (id: number) => api.delete(`/admin/miners/hosted/${id}`),

  // Miner management - direct miners
  listDirectMiners: (params?: any) => api.get('/admin/miners/direct', { params }),
  getDirectMiner: (idOrSlug: string) => api.get(`/admin/miners/direct/${idOrSlug}`),
  createDirectMiner: (data: any) => api.post('/admin/miners/direct', data),
  updateDirectMiner: (id: number, data: any) => api.put(`/admin/miners/direct/${id}`, data),
  deleteDirectMiner: (id: number) => api.delete(`/admin/miners/direct/${id}`),

  // Order management
  listOrders: (params?: any) => api.get('/admin/orders', { params }),
  getOrder: (id: number) => api.get(`/admin/orders/${id}`),
  updateOrderStatus: (id: number, status: string) =>
    api.put(`/admin/orders/${id}/status`, { status }),
  updateOrderShipping: (id: number, data: any) =>
    api.put(`/admin/orders/${id}/shipping`, data),

  // Coupon management
  listCoupons: (params?: any) => api.get('/admin/coupons', { params }),
  createCoupon: (data: any) => api.post('/admin/coupons', data),
  updateCoupon: (id: number, data: any) => api.put(`/admin/coupons/${id}`, data),
  deleteCoupon: (id: number) => api.delete(`/admin/coupons/${id}`),
  issueCoupon: (id: number, data: { user_ids?: number[]; all_users?: boolean }) =>
    api.post(`/admin/coupons/${id}/issue`, data),

  // Payment method management
  listPaymentMethods: () => api.get('/admin/payment-methods'),
  createPaymentMethod: (data: any) => api.post('/admin/payment-methods', data),
  updatePaymentMethod: (id: number, data: any) => api.put(`/admin/payment-methods/${id}`, data),
  deletePaymentMethod: (id: number) => api.delete(`/admin/payment-methods/${id}`),

  // Order payment confirmation
  confirmPayment: (orderId: number, data: { payment_no: string; tx_hash?: string }) =>
    api.post(`/admin/orders/${orderId}/confirm-payment`, data),
  offlineConfirm: (orderId: number, data: { payment_method: string; remark?: string }) =>
    api.post(`/admin/orders/${orderId}/offline-confirm`, data),
  scanPayment: (orderId: number) =>
    api.post(`/admin/orders/${orderId}/scan-payment`),

  // Deposit refund management
  listDepositRefunds: (params?: any) => api.get('/admin/deposits/refunds', { params }),
  reviewDepositRefund: (id: number, data: { status: string; remark?: string }) =>
    api.put(`/admin/deposits/refunds/${id}`, data),

  // KYC management
  listKYC: (params?: any) => api.get('/admin/kyc', { params }),
  getKYC: (id: number) => api.get(`/admin/kyc/${id}`),
  reviewKYC: (id: number, data: { status: string; remark?: string }) =>
    api.put(`/admin/kyc/${id}/review`, data),

  // Electricity recharge management
  listElectricityRecharges: (params?: any) => api.get('/admin/billing/electricity/recharges', { params }),
  getElectricityRechargeDetail: (id: number) => api.get(`/admin/billing/electricity/recharges/${id}`),
  confirmElectricityRecharge: (id: number) =>
    api.put(`/admin/billing/electricity/recharges/${id}/confirm`),

  // Wallet recharge management
  listWalletRecharges: (params?: any) => api.get('/admin/wallet/recharges', { params }),
  getWalletRechargeDetail: (id: number) => api.get(`/admin/wallet/recharges/${id}`),
  confirmWalletRecharge: (id: number) =>
    api.put(`/admin/wallet/recharges/${id}/confirm`),

  // Wallet transactions & balance adjustment
  listWalletTransactions: (params?: any) => api.get('/admin/wallet/transactions', { params }),
  adjustBalance: (data: { user_id: number; amount: number; reason: string }) =>
    api.post('/admin/wallet/adjust-balance', data),

  // HD Wallet management
  getHDOverview: () => api.get('/admin/wallet/hd/overview'),
  listHDAddresses: (params?: any) => api.get('/admin/wallet/hd/addresses', { params }),
  sweepAddress: (id: number) => api.post(`/admin/wallet/hd/sweep/${id}`),

  // Site config management
  listSiteConfigs: () => api.get('/admin/site-config'),
  updateSiteConfig: (key: string, value: string, remark?: string) =>
    api.put(`/admin/site-config/${key}`, { value, remark }),

  // Contract management
  listContracts: (params?: any) => api.get('/admin/contracts', { params }),
  getContract: (id: number) => api.get(`/admin/contracts/${id}`),
  updateContractStatus: (id: number, status: string) =>
    api.put(`/admin/contracts/${id}/status`, { status }),

  // Coin & Pool management (admin)
  listCoins: (params?: any) => api.get('/admin/coins', { params }),
  createCoin: (data: any) => api.post('/admin/coins', data),
  updateCoin: (id: number, data: any) => api.put(`/admin/coins/${id}`, data),
  listPools: (params?: any) => api.get('/admin/pools', { params }),
  createPool: (data: any) => api.post('/admin/pools', data),
  updatePool: (id: number, data: any) => api.put(`/admin/pools/${id}`, data),
  deletePool: (id: number) => api.delete(`/admin/pools/${id}`),

  // Rental management
  listRentals: (params?: any) => api.get('/admin/rentals', { params }),
  createRental: (data: any) => api.post('/admin/rentals', data),
  updateRental: (id: number, data: any) => api.put(`/admin/rentals/${id}`, data),
  deleteRental: (id: number) => api.delete(`/admin/rentals/${id}`),

  // Sales batch management
  listSalesBatches: (params?: any) => api.get('/admin/sales-batches', { params }),
  createSalesBatch: (data: any) => api.post('/admin/sales-batches', data),
  getSalesBatch: (id: number) => api.get(`/admin/sales-batches/${id}`),
  sellBatch: (id: number) => api.put(`/admin/sales-batches/${id}/sell`),
  suspendBatch: (id: number) => api.put(`/admin/sales-batches/${id}/suspend`),
  closeBatch: (id: number) => api.put(`/admin/sales-batches/${id}/close`),
  addBatchStock: (id: number, quantity: number) =>
    api.put(`/admin/sales-batches/${id}/add-stock`, { quantity }),

  // Shipping rules management
  listShippingRules: () => api.get('/admin/shipping-rules'),
  createShippingRule: (data: any) => api.post('/admin/shipping-rules', data),
  updateShippingRule: (id: number, data: any) => api.put(`/admin/shipping-rules/${id}`, data),
  listCountries: () => api.get('/admin/countries'),
  createCountry: (data: any) => api.post('/admin/countries', data),

  // Instalment management
  listInstalments: () => api.get('/admin/instalments'),
  createInstalment: (data: any) => api.post('/admin/instalments', data),
  updateInstalment: (id: number, data: any) => api.put(`/admin/instalments/${id}`, data),

  // Banner management
  listBanners: () => api.get('/admin/banners'),
  createBanner: (data: any) => api.post('/admin/banners', data),
  updateBanner: (id: number, data: any) => api.put(`/admin/banners/${id}`, data),
  deleteBanner: (id: number) => api.delete(`/admin/banners/${id}`),
  uploadBannerImage: (file: File) => {
    const formData = new FormData()
    formData.append('image', file)
    return api.post('/admin/banners/upload-image', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
  // Channel management
  listChannels: () => api.get('/admin/channels'),
  getChannel: (id: number) => api.get(`/admin/channels/${id}`),
  createChannel: (data: any) => api.post('/admin/channels', data),
  updateChannel: (id: number, data: any) => api.put(`/admin/channels/${id}`, data),
  deleteChannel: (id: number) => api.delete(`/admin/channels/${id}`),
  listChannelCommissions: (id: number, params?: any) => api.get(`/admin/channels/${id}/commissions`, { params }),
  listChannelUsers: (params?: any) => api.get('/admin/channels/users', { params }),
  listChannelOrders: (params?: any) => api.get('/admin/channels/orders', { params }),
}

export const authApi = {
  login: (email: string, password: string) =>
    api.post('/admin/auth/login', { email, password }),

  register: (email: string, password: string, inviteCode: string) =>
    api.post('/admin/auth/register', { email, password, invite_code: inviteCode }),

  logout: () => api.post('/auth/logout'),
}
