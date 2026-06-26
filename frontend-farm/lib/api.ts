import axios from 'axios'

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8180/api/v1'

export const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

api.interceptors.request.use(
  (config) => {
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('farm_token')
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
    }
    return config
  },
  (error) => Promise.reject(error)
)

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401 || error.response?.status === 403) {
      if (typeof window !== 'undefined') {
        localStorage.removeItem('farm_token')
        window.location.href = '/login'
      }
    }
    return Promise.reject(error)
  }
)

export const authApi = {
  login: (email: string, password: string) =>
    api.post('/admin/auth/login', { email, password }),
  register: (email: string, password: string, inviteCode: string) =>
    api.post('/admin/auth/register', { email, password, invite_code: inviteCode }),
  logout: () => api.post('/auth/logout'),
}

export const farmApi = {
  // Dashboard
  getDashboard: () => api.get('/admin/dashboard'),

  // Farms
  listFarms: (params?: any) => api.get('/admin/farms', { params }),
  getFarm: (id: number) => api.get(`/admin/farms/${id}`),
  createFarm: (data: any) => api.post('/admin/farms', data),
  updateFarm: (id: number, data: any) => api.put(`/admin/farms/${id}`, data),

  // IP Ranges
  listIpRanges: (farmId: number) => api.get('/admin/ip_ranges', { params: { farm_id: farmId } }),
  createIpRange: (data: any) => api.post('/admin/ip_ranges', data),
  deleteIpRange: (id: number) => api.delete(`/admin/ip_ranges/${id}`),

  // Miners
  listMiners: (params?: any) => api.get('/admin/miners', { params }),
  getMiner: (id: number) => api.get(`/admin/miners/${id}`),
  getMinerStatuses: (id: number, limit?: number) =>
    api.get(`/admin/miners/${id}/statuses`, { params: { limit: limit || 100 } }),
  getMinerEvents: (id: number, params?: any) =>
    api.get(`/admin/miners/${id}/events`, { params }),
  upgradeMiner: (id: number, category: string) =>
    api.post(`/admin/miners/${id}/upgrade`, { category }),
  shutdownMiner: (no: string, reason?: string) =>
    api.post('/miner_resources/shutdown', { no, reason }),
  startMiner: (no: string) => api.post('/miner_resources/start', { no }),

  // Firmware
  listBits: () => api.get('/admin/firmware/bits'),
  createBit: (data: any) => api.post('/admin/firmware/bits', data),
  listRootfs: () => api.get('/admin/firmware/rootfs'),
  createRootfs: (data: any) => api.post('/admin/firmware/rootfs', data),

  // Scan
  scanFarm: (farmId: number) => api.post(`/admin/farms/${farmId}/scan`),
}

export const ipRuleApi = {
  list: () => api.get('/admin/ip-rules'),
  create: (data: any) => api.post('/admin/ip-rules', data),
  remove: (id: number) => api.delete(`/admin/ip-rules/${id}`),
}

export const minerFreqApi = {
  list: () => api.get('/admin/miner-freqs'),
  create: (data: any) => api.post('/admin/miner-freqs', data),
  update: (id: number, data: any) => api.put(`/admin/miner-freqs/${id}`, data),
  remove: (id: number) => api.delete(`/admin/miner-freqs/${id}`),
}

export const minerAdvancedApi = {
  exchangeIP: (minerId1: number, minerId2: number) =>
    api.post('/admin/miners/exchange-ip', { miner_id_1: minerId1, miner_id_2: minerId2 }),
  exchangeMiner: (minerId1: number, minerId2: number) =>
    api.post('/admin/miners/exchange-miner', { miner_id_1: minerId1, miner_id_2: minerId2 }),
  exportExcel: (params?: { farm_id?: number; status?: string }) =>
    api.get('/admin/miners/export', { params, responseType: 'blob' }),
}
