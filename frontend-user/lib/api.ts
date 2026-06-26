import axios from 'axios'

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1'
const API_ORIGIN = API_BASE_URL.startsWith('http') ? new URL(API_BASE_URL).origin : ''

export const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

export const resolveUploadUrl = (url: string) => {
  if (!url) return url
  if (url.startsWith('/') && API_ORIGIN) {
    return `${API_ORIGIN}${url}`
  }
  return url
}

// Request interceptor - add auth token
api.interceptors.request.use(
  (config) => {
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('token')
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
    if (error.response?.status === 401) {
      const url = error.config?.url || ''
      if (!url.includes('/auth/login')) {
        if (typeof window !== 'undefined') {
          localStorage.removeItem('token')
          const pathParts = window.location.pathname.split('/')
          const locale = pathParts[1] || 'zh'
          window.location.href = `/${locale}/login`
        }
      }
    }
    return Promise.reject(error)
  }
)

// API functions
export const authApi = {
  login: (email: string, password: string) =>
    api.post('/auth/login', { email, password }),
  register: (email: string, code: string, password: string, ref?: string) =>
    api.post('/auth/register', { email, code, password, ref }),
  sendCode: (email: string) =>
    api.post('/auth/send-code', { email }),
  logout: () => api.post('/auth/logout'),
  getGoogleAuthUrl: () => api.get('/auth/oauth/google'),
  googleCallback: (code: string) => api.post('/auth/oauth/google/callback', { code }),
  getXAuthUrl: () => api.get('/auth/oauth/x'),
  xCallback: (code: string, codeVerifier: string) =>
    api.post('/auth/oauth/x/callback', { code, code_verifier: codeVerifier }),
}

export const userApi = {
  getMe: () => api.get('/users/me'),
  updateMe: (data: any) => api.put('/users/me', data),
  changePassword: (oldPassword: string, newPassword: string) =>
    api.put('/users/me/password', { old_password: oldPassword, new_password: newPassword }),
  setFundPassword: (data: { old_password?: string; new_password: string }) =>
    api.put('/users/me/fund-password', data),
  changeEmail: (data: { new_email: string; code: string }) =>
    api.put('/users/me/email', data),
  changePhone: (data: { phone: string }) =>
    api.put('/users/me/phone', data),
  uploadAvatar: (file: File) => {
    const formData = new FormData()
    formData.append('avatar', file)
    return api.post('/users/me/avatar', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
}

export const kycApi = {
  getMy: () => api.get('/kyc/me'),
  submit: (data: {
    full_name: string;
    country: string;
    id_type: string;
    id_number: string;
    id_front_url: string;
    id_back_url?: string;
    selfie_url: string;
    address?: string;
  }) => api.post('/kyc/submit', data),
  upload: (file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    return api.post('/kyc/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
}

export const resourceApi = {
  list: (params?: any) => api.get('/resources', { params }),
  getAvailable: (params?: any) => api.get('/resources/available', { params }),
  get: (id: number) => api.get(`/resources/${id}`),
}

export const jobApi = {
  list: (params?: any) => api.get('/jobs', { params }),
  get: (id: number) => api.get(`/jobs/${id}`),
  create: (data: any) => api.post('/jobs', data),
  cancel: (id: number) => api.post(`/jobs/${id}/cancel`),
  getLogs: (id: number) => api.get(`/jobs/${id}/logs`),
}

export const walletApi = {
  getBalance: () => api.get('/wallet/balance'),
  getTransactions: (params?: any) => api.get('/wallet/transactions', { params }),
  getRecharges: (params?: any) => api.get('/wallet/recharges', { params }),
  createRecharge: (amountUSD: number, currency: string, network: string) =>
    api.post('/wallet/recharge', { amount_usd: amountUSD, currency, network }),
  submitTxHash: (orderNo: string, txHash: string) =>
    api.post(`/wallet/recharge/${orderNo}/submit-txhash`, { tx_hash: txHash }),
}

export const billingApi = {
  list: (params?: any) => api.get('/billing', { params }),
  getSummary: () => api.get('/billing/summary'),
  getUsage: (params?: any) => api.get('/billing/usage', { params }),
}

export const minerApi = {
  // 矿机基础数据
  list: (params?: any) => api.get('/miners', { params }),
  get: (idOrSlug: string | number) => api.get(`/miners/${idOrSlug}`),
  // 在架矿机
  listHosted: (params?: any) => api.get('/miners/hosted', { params }),
  listFeaturedHosted: () => api.get('/miners/hosted/featured'),
  getHosted: (idOrSlug: string | number) => api.get(`/miners/hosted/${idOrSlug}`),
  // 矿机直购
  listDirect: (params?: any) => api.get('/miners/direct', { params }),
  getDirect: (idOrSlug: string | number) => api.get(`/miners/direct/${idOrSlug}`),
}

export const rentalApi = {
  list: (params?: any) => api.get('/miners/rentals', { params }),
  get: (slug: string) => api.get(`/miners/rentals/${slug}`),
}

export const cartApi = {
  get: () => api.get('/cart'),
  add: (productType: string, productId: number, quantity?: number) =>
    api.post('/cart', { product_type: productType, product_id: productId, quantity: quantity || 1 }),
  update: (id: number, quantity: number) => api.put(`/cart/${id}`, { quantity }),
  remove: (id: number) => api.delete(`/cart/${id}`),
  batchDelete: (ids: number[]) => api.post('/cart/batch-delete', { ids }),
  clear: () => api.delete('/cart'),
  count: () => api.get('/cart/count'),
}

export const orderApi = {
  create: (data: { cart_item_ids: number[]; shipping_address_id?: number; coupon_id?: number; remark?: string }) =>
    api.post('/orders', data),
  createDirect: (data: { hosted_miner_id: number; quantity: number; electricity_days: number; payment_method: string; payment_network?: string }) =>
    api.post('/orders/direct', data),
  list: (params?: any) => api.get('/orders', { params }),
  get: (id: string | number) => api.get(`/orders/${id}`),
  pay: (id: number, data: { payment_method: string; payment_network?: string; shipping_address_id?: number }) =>
    api.post(`/orders/${id}/pay`, data),
  getPaymentStatus: (id: number) => api.get(`/orders/${id}/payment-status`),
  cancel: (id: number) => api.post(`/orders/${id}/cancel`),
  submitTxHash: (id: number, txHash: string) =>
    api.post(`/orders/${id}/submit-txhash`, { tx_hash: txHash }),
}

export const paymentApi = {
  // 获取可用的支付方式列表（含汇率、网络等配置）
  getMethods: () => api.get('/payment-methods'),
}

export const addressApi = {
  list: () => api.get('/addresses'),
  add: (data: any) => api.post('/addresses', data),
  update: (id: number, data: any) => api.put(`/addresses/${id}`, data),
  remove: (id: number) => api.delete(`/addresses/${id}`),
}

export const couponApi = {
  list: (params?: any) => api.get('/coupons', { params }),
  available: () => api.get('/coupons/available'),
  claim: (couponId: number) => api.post('/coupons/claim', { coupon_id: couponId }),
  claimByCode: (code: string) => api.post('/coupons/claim-code', { code }),
  count: () => api.get('/coupons/count'),
  // 获取可用于充电费的优惠券（electricity + general 类型，available 状态）
  forElectricity: () => api.get('/coupons', { params: { status: 'available' } }),
}

export const electricityApi = {
  getAccount: () => api.get('/billing/electricity/account'),
  createRecharge: (data: { amount: number; payment_method?: string; payment_network?: string; coupon_id?: number }) => api.post('/billing/electricity/recharge', data),
  listRecharges: (params?: { page?: number; page_size?: number }) =>
    api.get('/billing/electricity/recharges', { params }),
  submitTxHash: (orderNo: string, txHash: string) =>
    api.post(`/billing/electricity/recharge/${orderNo}/submit-txhash`, { tx_hash: txHash }),
  regeneratePayment: (orderNo: string) =>
    api.post(`/billing/electricity/recharge/${orderNo}/regenerate`),
}

export const depositApi = {
  getBalance: () => api.get('/deposit/balance'),
  submitRefund: (data: { chain: string; wallet_address: string }) => api.post('/deposit/refund', data),
  listRefunds: () => api.get('/deposit/refunds'),
}

export const profitabilityApi = {
  getMiners: () => api.get('/profitability/miners'),
  getEarnings: (params: { miner_id?: number; hosted_miner_id?: number; days?: number; unit?: 'coin' | 'usd' }) =>
    api.get('/profitability/earnings', { params }),
  estimate: (data: {
    miner_id: number;
    hosted_miner_id?: number;
    quantity?: number;
    elec_price?: number;
    coin_price?: number;
    days?: number;
  }) => api.post('/profitability/estimate', data),
  getNetwork: (coin?: string) => api.get('/profitability/network', { params: { coin } }),
  getNetworkAll: () => api.get('/profitability/network/all'),
}

export const siteConfigApi = {
  get: (key: string) => api.get(`/site-config/${key}`),
}

export const contractApi = {
  list: (params?: { status?: string; page?: number; page_size?: number }) =>
    api.get('/contracts', { params }),
  get: (id: number) => api.get(`/contracts/${id}`),
  setStrategy: (id: number, strategyId: number) =>
    api.post(`/contracts/${id}/set-strategy`, { strategy_id: strategyId }),
  shutdown: (id: number, reason?: string) =>
    api.post(`/contracts/${id}/shutdown`, { reason }),
  start: (id: number) => api.post(`/contracts/${id}/start`),
  getMiningStatus: (id: number) => api.get(`/contracts/${id}/mining-status`),
  getHashrateCurve: (id: number, hours?: number) =>
    api.get(`/contracts/${id}/hashrate-curve`, { params: { hours: hours || 24 } }),
}

export const strategyApi = {
  listCoins: () => api.get('/coins'),
  listPools: () => api.get('/pools'),
  list: (params?: { page?: number; page_size?: number }) =>
    api.get('/strategies', { params }),
  get: (id: number) => api.get(`/strategies/${id}`),
  create: (data: {
    name?: string;
    coin_code: string;
    pool1_url: string;
    pool1_user: string;
    pool1_pass?: string;
    pool2_url?: string;
    pool2_user?: string;
    pool2_pass?: string;
  }) => api.post('/strategies', data),
  update: (id: number, data: any) => api.put(`/strategies/${id}`, data),
  delete: (id: number) => api.delete(`/strategies/${id}`),
}

export const minerGroupApi = {
  list: () => api.get('/miner-groups'),
  create: (name: string) => api.post('/miner-groups', { name }),
  update: (id: number, name: string) => api.put(`/miner-groups/${id}`, { name }),
  remove: (id: number) => api.delete(`/miner-groups/${id}`),
  addMiner: (id: number, contractId: number) =>
    api.post(`/miner-groups/${id}/add-miner`, { contract_id: contractId }),
  removeMiner: (id: number, contractId: number) =>
    api.post(`/miner-groups/${id}/remove-miner`, { contract_id: contractId }),
  setStrategy: (id: number, strategyId: number) =>
    api.post(`/miner-groups/${id}/set-strategy`, { strategy_id: strategyId }),
  getHashrate: (id: number) => api.get(`/miner-groups/${id}/hashrate`),
}

export const exchangeApi = {
  getRates: () => api.get('/exchange-rates'),
}

export const loginHistoryApi = {
  list: (params?: { page?: number; page_size?: number }) =>
    api.get('/users/login-histories', { params }),
}

export const instalmentApi = {
  list: () => api.get('/instalments'),
  listOrders: () => api.get('/instalment-orders'),
  payAll: (id: number) => api.post(`/instalment-orders/${id}/pay-all`),
}

export const shippingApi = {
  getCountries: () => api.get('/countries'),
  calcFreight: (countryCode: string, weightKg: number) =>
    api.post('/countries/freight', { country_code: countryCode, weight_kg: weightKg }),
}

export const bannerApi = {
  list: (position?: string) => api.get('/banners', { params: { position } }),
}
