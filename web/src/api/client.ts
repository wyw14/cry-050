import axios, { AxiosError, type AxiosInstance } from 'axios'
import type { ApiError } from '@/types'

const baseURL = '/api/v1'

export const apiClient: AxiosInstance = axios.create({
  baseURL,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
    'X-Actor-Id': 'demo-user',
    'X-Actor-Name': '演示用户',
    'X-Actor-Role': 'admin'
  }
})

apiClient.interceptors.response.use(
  (r) => r,
  (err: AxiosError<ApiError>) => {
    const body = err.response?.data
    if (body?.error) {
      const e = new Error(body.error.message)
      ;(e as any).code = body.error.code
      ;(e as any).fieldErrors = body.error.field_errors
      ;(e as any).requestId = body.error.request_id
      return Promise.reject(e)
    }
    return Promise.reject(err)
  }
)
