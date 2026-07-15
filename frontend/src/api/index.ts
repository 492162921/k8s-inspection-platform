import http from './http'

export type PageResult<T = any> = {
  items: T[]
  total: number
  page: number
  page_size: number
}

export const login = (username: string, password: string) =>
  http.post('/auth/login', { username, password })

export const fetchDashboard = () => http.get('/dashboard/summary')

export const fetchClusters = (params?: object) =>
  http.get('/clusters', { params }) as Promise<PageResult>
export const createCluster = (data: object) => http.post('/clusters', data)
export const updateCluster = (id: number, data: object) => http.put(`/clusters/${id}`, data)
export const deleteCluster = (id: number) => http.delete(`/clusters/${id}`)
export const refreshCluster = (id: number) => http.post(`/clusters/${id}/refresh`)
export const fetchClusterNodes = (id: number) => http.get(`/clusters/${id}/nodes`)

export const fetchRules = (params?: object) =>
  http.get('/rules', { params }) as Promise<PageResult>
export const createRule = (data: object) => http.post('/rules', data)
export const updateRule = (id: number, data: object) => http.put(`/rules/${id}`, data)
export const patchRuleEnabled = (id: number, enabled: boolean) =>
  http.patch(`/rules/${id}/enabled`, { enabled })
export const deleteRule = (id: number) => http.delete(`/rules/${id}`)

export const fetchTasks = (params?: object) =>
  http.get('/tasks', { params }) as Promise<PageResult>
export const getTask = (id: number) => http.get(`/tasks/${id}`)
export const createTask = (data: object) => http.post('/tasks', data)
export const updateTask = (id: number, data: object) => http.put(`/tasks/${id}`, data)
export const deleteTask = (id: number) => http.delete(`/tasks/${id}`)
export const runTask = (id: number) => http.post(`/tasks/${id}/run`)
export const fetchTaskInspections = (id: number, params?: object) =>
  http.get(`/tasks/${id}/inspections`, { params }) as Promise<PageResult>

export const fetchAlerts = (params?: object) =>
  http.get('/alerts', { params }) as Promise<PageResult>
export const patchAlertStatus = (id: number, status: string) =>
  http.patch(`/alerts/${id}/status`, { status })
export const deleteAlert = (id: number) => http.delete(`/alerts/${id}`)
export const batchDeleteAlerts = (ids: number[]) =>
  http.post('/alerts/batch-delete', { ids })

export const fetchReports = (params?: object) =>
  http.get('/reports', { params }) as Promise<PageResult>
export const getReport = (id: number) => http.get(`/reports/${id}`)
export const generateReport = (inspection_id: number) =>
  http.post('/reports/generate', { inspection_id })
export const deleteReport = (id: number) => http.delete(`/reports/${id}`)
export const pushReport = (id: number) => http.post(`/reports/${id}/push`)
