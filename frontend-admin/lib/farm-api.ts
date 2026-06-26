import { api } from './api'

export const farmApi = {
  // Miner Brands
  listBrands: (params?: { status?: string }) =>
    api.get('/admin/farm/brands', { params }),
  getBrand: (id: number) => api.get(`/admin/farm/brands/${id}`),
  createBrand: (data: any) => api.post('/admin/farm/brands', data),
  updateBrand: (id: number, data: any) => api.put(`/admin/farm/brands/${id}`, data),
  deleteBrand: (id: number) => api.delete(`/admin/farm/brands/${id}`),

  // Dashboard
  getDashboard: () => api.get('/admin/farm/dashboard'),
  getDashboardWorkers: () => api.get('/admin/farm/dashboard/workers'),

  // Agents
  listAgents: (params?: { status?: string; region?: string }) =>
    api.get('/admin/farm/agents', { params }),
  getAgent: (id: number) => api.get(`/admin/farm/agents/${id}`),
  getAgentLogs: (id: number, params?: { limit?: number; before?: string }) =>
    api.get(`/admin/farm/agents/${id}/logs`, { params }),
  createAgent: (data: { agent_id: string; name?: string; region?: string; farm_ids?: number[] }) =>
    api.post('/admin/farm/agents', data),
  updateAgent: (id: number, data: { name?: string; region?: string; farm_ids?: number[] }) =>
    api.put(`/admin/farm/agents/${id}`, data),
  deleteAgent: (id: number) => api.delete(`/admin/farm/agents/${id}`),
  regenerateAgentToken: (id: number) => api.post(`/admin/farm/agents/${id}/regenerate_token`),
  getAgentFarms: (id: number) => api.get(`/admin/farm/agents/${id}/farms`),

  // Farms
  listFarms: (params?: { status?: string }) =>
    api.get('/admin/farm/farms', { params }),
  getFarm: (id: number) => api.get(`/admin/farm/farms/${id}`),
  createFarm: (data: any) => api.post('/admin/farm/farms', data),
  updateFarm: (id: number, data: any) => api.put(`/admin/farm/farms/${id}`, data),
  deleteFarm: (id: number) => api.delete(`/admin/farm/farms/${id}`),

  // IP Ranges
  listIpRanges: (farmId: number) =>
    api.get('/admin/farm/ip_ranges', { params: { farm_id: farmId } }),
  createIpRange: (data: any) => api.post('/admin/farm/ip_ranges', data),
  deleteIpRange: (id: number) => api.delete(`/admin/farm/ip_ranges/${id}`),

  // Miners
  listMinerResources: (params?: { farm_id?: number; status?: string; page?: number; page_size?: number }) =>
    api.get('/admin/farm/miners', { params }),
  getMinerResource: (id: number) => api.get(`/admin/farm/miners/${id}`),
  deleteMinerResource: (id: number) => api.delete(`/admin/farm/miners/${id}`),
  getMinerStatuses: (id: number, params?: { page?: number; page_size?: number }) =>
    api.get(`/admin/farm/miners/${id}/statuses`, { params }),
  getMinerHashrateCurve: (id: number, hours?: number) =>
    api.get(`/admin/farm/miners/${id}/hashrate_curve`, { params: { hours } }),
  getMinerEvents: (id: number, params?: { page?: number; page_size?: number }) =>
    api.get(`/admin/farm/miners/${id}/events`, { params }),
  pollMinerStatus: (id: number) => api.post(`/admin/farm/miners/${id}/poll`),
  upgradeMiner: (id: number, category: string) =>
    api.post(`/admin/farm/miners/${id}/upgrade`, { category }),
  rebootMiner: (id: number) => api.post(`/admin/farm/miners/${id}/reboot`),
  resetMiner: (id: number) => api.post(`/admin/farm/miners/${id}/reset`),
  killCgminer: (id: number) => api.post(`/admin/farm/miners/${id}/kill_cgminer`),
  clearRefine: (id: number) => api.post(`/admin/farm/miners/${id}/clear_refine`),
  syncTime: (id: number) => api.post(`/admin/farm/miners/${id}/sync_time`),
  backupMiner: (id: number) => api.post(`/admin/farm/miners/${id}/backup`),
  setLed: (id: number, type: string) =>
    api.post(`/admin/farm/miners/${id}/led`, { type }),
  setNetwork: (id: number, data: any) =>
    api.post(`/admin/farm/miners/${id}/set_network`, data),
  changePassword: (id: number, curPassword: string, newPassword: string) =>
    api.post(`/admin/farm/miners/${id}/change_password`, { cur_password: curPassword, new_password: newPassword }),
  networkDiag: (id: number, diagType: string, diagAddress: string) =>
    api.post(`/admin/farm/miners/${id}/network_diag`, { diag_type: diagType, diag_address: diagAddress }),
  setSilentReboot: (id: number, mode: string) =>
    api.post(`/admin/farm/miners/${id}/set_silent_reboot`, { mode }),
  setNoNetwork: (id: number, mode: string) =>
    api.post(`/admin/farm/miners/${id}/set_no_network`, { mode }),
  debugMiner: (id: number, data: Record<string, unknown>) =>
    api.post(`/admin/farm/miners/${id}/debug`, data),
  debugMinerDirect: (data: Record<string, unknown>) =>
    api.post('/admin/farm/miners/debug', data),
  getMinerMonitor: (id: number) => api.get(`/admin/farm/miners/${id}/monitor`),
  getMinerLogs: (id: number) => api.get(`/admin/farm/miners/${id}/logs`),
  getMinerLogContent: (id: number, filename: string) =>
    api.get(`/admin/farm/miners/${id}/logs/${filename}`),

  // Batch operations
  batchReboot: (minerIds: number[]) =>
    api.post('/admin/farm/miners/batch_reboot', { miner_ids: minerIds }),
  batchConfig: (minerIds: number[], strategy: Record<string, string>, forceUpgrade?: boolean) =>
    api.post('/admin/farm/miners/batch_config', { miner_ids: minerIds, strategy, force_upgrade: forceUpgrade }),
  batchUpgrade: (minerIds: number[], category: string) =>
    api.post('/admin/farm/miners/batch_upgrade', { miner_ids: minerIds, category }),
  batchShutdown: (minerIds: number[], reason?: string) =>
    api.post('/admin/farm/miners/batch_shutdown', { miner_ids: minerIds, reason }),
  batchStart: (minerIds: number[]) =>
    api.post('/admin/farm/miners/batch_start', { miner_ids: minerIds }),

  // Firmware
  listBits: () => api.get('/admin/farm/firmware/bits'),
  createBit: (data: any) => api.post('/admin/farm/firmware/bits', data),
  listRootfs: () => api.get('/admin/farm/firmware/rootfs'),
  createRootfs: (data: any) => api.post('/admin/farm/firmware/rootfs', data),

  // Scan
  scanFarm: (farmId: number) => api.post(`/admin/farm/farms/${farmId}/scan`),
  listScanTasks: (params?: { farm_id?: number; page?: number; page_size?: number }) =>
    api.get('/admin/farm/scan_tasks', { params }),
  getScanTask: (id: number) => api.get(`/admin/farm/scan_tasks/${id}`),

  // Advanced - IP Rules
  listIpRules: () => api.get('/admin/farm/ip-rules'),
  createIpRule: (data: any) => api.post('/admin/farm/ip-rules', data),
  deleteIpRule: (id: number) => api.delete(`/admin/farm/ip-rules/${id}`),

  // Advanced - Miner Frequencies
  listMinerFreqs: () => api.get('/admin/farm/miner-freqs'),
  createMinerFreq: (data: any) => api.post('/admin/farm/miner-freqs', data),
  updateMinerFreq: (id: number, data: any) => api.put(`/admin/farm/miner-freqs/${id}`, data),
  deleteMinerFreq: (id: number) => api.delete(`/admin/farm/miner-freqs/${id}`),

  // Advanced - Exchange
  exchangeIp: (data: { miner_id_1: number; miner_id_2: number }) =>
    api.post('/admin/farm/miners/exchange-ip', data),
  exchangeMiner: (data: { miner_id_1: number; miner_id_2: number }) =>
    api.post('/admin/farm/miners/exchange-miner', data),

  // Advanced - Export
  exportMiners: (params?: { farm_id?: number; status?: string }) =>
    api.get('/admin/farm/miners/export', { params, responseType: 'blob' }),

  // Alerts - Rules
  listAlertRules: () => api.get('/admin/farm/alerts/rules'),
  getAlertRule: (id: number) => api.get(`/admin/farm/alerts/rules/${id}`),
  createAlertRule: (data: any) => api.post('/admin/farm/alerts/rules', data),
  updateAlertRule: (id: number, data: any) => api.put(`/admin/farm/alerts/rules/${id}`, data),
  deleteAlertRule: (id: number) => api.delete(`/admin/farm/alerts/rules/${id}`),
  toggleAlertRule: (id: number) => api.post(`/admin/farm/alerts/rules/${id}/toggle`),

  // Alerts - Records
  listAlertRecords: (params?: { status?: string; alert_type?: string; severity?: string; farm_id?: number; miner_id?: number; page?: number; page_size?: number }) =>
    api.get('/admin/farm/alerts/records', { params }),
  getAlertRecord: (id: number) => api.get(`/admin/farm/alerts/records/${id}`),
  acknowledgeAlert: (id: number) => api.post(`/admin/farm/alerts/records/${id}/acknowledge`),
  resolveAlert: (id: number) => api.post(`/admin/farm/alerts/records/${id}/resolve`),
  batchAcknowledgeAlerts: (ids: number[]) => api.post('/admin/farm/alerts/records/batch_acknowledge', { ids }),
  batchResolveAlerts: (ids: number[]) => api.post('/admin/farm/alerts/records/batch_resolve', { ids }),

  // Alerts - Stats
  getAlertStats: () => api.get('/admin/farm/alerts/stats'),

  // Temperature
  getTemperatureOverview: (params?: { farm_id?: number }) =>
    api.get('/admin/farm/temperature', { params }),

  // Miner Groups
  listMinerGroups: (farmId?: number) =>
    api.get('/admin/farm/miner-groups', { params: { farm_id: farmId } }),
  createMinerGroup: (data: any) => api.post('/admin/farm/miner-groups', data),
  updateMinerGroup: (id: number, data: any) => api.put(`/admin/farm/miner-groups/${id}`, data),
  deleteMinerGroup: (id: number) => api.delete(`/admin/farm/miner-groups/${id}`),

  // Miner Tags
  listMinerTags: () => api.get('/admin/farm/miner-tags'),
  createMinerTag: (data: { name: string; color?: string }) =>
    api.post('/admin/farm/miner-tags', data),
  deleteMinerTag: (id: number) => api.delete(`/admin/farm/miner-tags/${id}`),
  setMinerTags: (minerId: number, tagIds: number[]) =>
    api.post(`/admin/farm/miners/${minerId}/tags`, { tag_ids: tagIds }),
  getMinerTags: (minerId: number) => api.get(`/admin/farm/miners/${minerId}/tags`),

  // Rack Locations
  listRacks: (farmId?: number) =>
    api.get('/admin/farm/racks', { params: { farm_id: farmId } }),
  createRack: (data: any) => api.post('/admin/farm/racks', data),
  updateRack: (id: number, data: any) => api.put(`/admin/farm/racks/${id}`, data),
  deleteRack: (id: number) => api.delete(`/admin/farm/racks/${id}`),
  getRackSlots: (id: number) => api.get(`/admin/farm/racks/${id}/slots`),
  setMinerRack: (minerId: number, data: { rack_location_id: number; slot_number: number }) =>
    api.post(`/admin/farm/miners/${minerId}/rack`, data),
  removeMinerRack: (minerId: number) => api.delete(`/admin/farm/miners/${minerId}/rack`),
  getMinerRack: (minerId: number) => api.get(`/admin/farm/miners/${minerId}/rack`),

  // Agent Versions
  listAgentVersions: () => api.get('/admin/farm/agent-versions'),
  uploadAgentVersion: (formData: FormData) =>
    api.post('/admin/farm/agent-versions/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
      timeout: 300000,
    }),
  updateAgentVersion: (id: number, data: { description?: string; is_active?: boolean }) =>
    api.put(`/admin/farm/agent-versions/${id}`, data),
  deleteAgentVersion: (id: number) => api.delete(`/admin/farm/agent-versions/${id}`),

  // Agent Upgrade
  upgradeAgent: (id: number, data: { version_id: number }) =>
    api.post(`/admin/farm/agents/${id}/upgrade`, data),
  getAgentUpgradeTasks: (agentId: number) =>
    api.get(`/admin/farm/agents/${agentId}/upgrade_tasks`),
}
