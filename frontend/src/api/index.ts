import http from './http'

export const login = (username: string, password: string) =>
  http.post('/auth/login', { username, password })

export const fetchDashboard = () => http.get('/dashboard/summary')
export const fetchClusters = (params?: object) => http.get('/clusters', { params })
export const createCluster = (data: object) => http.post('/clusters', data)
export const refreshCluster = (id: number) => http.post(`/clusters/${id}/refresh`)
export const fetchClusterNodes = (id: number) => http.get(`/clusters/${id}/nodes`)
export const fetchRules = () => http.get('/rules')
export const fetchTasks = (params?: object) => http.get('/tasks', { params })
export const createTask = (data: object) => http.post('/tasks', data)
export const runTask = (id: number) => http.post(`/tasks/${id}/run`)
export const fetchAlerts = (params?: object) => http.get('/alerts', { params })
export const fetchReports = (params?: object) => http.get('/reports', { params })
export const generateReport = (inspection_id: number) =>
  http.post('/reports/generate', { inspection_id })
