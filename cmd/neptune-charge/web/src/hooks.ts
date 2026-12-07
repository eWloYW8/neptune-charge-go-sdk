import { useEffect, useState } from 'react'
import { api, ApiError, money } from './api'
import { Empty, Loading, Modal } from './components/ui'
import type { InvoiceInfo, InvoiceLog, InvoiceTitle, Result, UserInfo } from './types'

export interface UseApiState<T> {
  data: T | null
  error: string | null
  loading: boolean
  reload: () => Promise<void>
}

export function useApi<T>(path: string | null): UseApiState<T> {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(path !== null)
  const [nonce, setNonce] = useState(0)

  useEffect(() => {
    if (!path) {
      setLoading(false)
      return
    }
    let cancelled = false
    setLoading(true)
    setError(null)
    api
      .get<T>(path)
      .then((res) => {
        if (!cancelled) setData(res)
      })
      .catch((err) => {
        if (!cancelled) setError(err instanceof ApiError ? err.message : String(err))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [path, nonce])

  return {
    data,
    error,
    loading,
    reload: async () => setNonce((n) => n + 1),
  }
}

export function useAction() {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const run = async <T,>(fn: () => Promise<T>): Promise<T | null> => {
    setBusy(true)
    setError(null)
    try {
      return await fn()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : String(err))
      return null
    } finally {
      setBusy(false)
    }
  }
  return { busy, error, run }
}

export function statusText(status: number): string {
  switch (status) {
    case 0:
      return '待开票'
    case 1:
      return '开票中'
    case 2:
      return '已开票'
    case 3:
      return '已作废'
    default:
      return '未知状态'
  }
}
