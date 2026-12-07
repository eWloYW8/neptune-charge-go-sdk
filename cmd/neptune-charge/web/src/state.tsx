import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { api, ApiError } from './api'
import { clearCredentials, loadCredentials, saveCredentials } from './storage'
import type { SessionSnapshot, SessionState } from './types'

interface ToastItem {
  id: number
  text: string
  kind: 'info' | 'error' | 'success'
}

interface AppContextValue {
  session: SessionState | null
  loading: boolean
  login: (openId: string, areaId: number) => Promise<void>
  logout: () => Promise<void>
  refreshSession: () => Promise<SessionState>
  snapshot: SessionSnapshot | null
  refreshSnapshot: () => Promise<void>
  toast: (text: string, kind?: ToastItem['kind']) => void
}

const AppContext = createContext<AppContextValue | null>(null)

let toastSeq = 0

export function AppProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<SessionState | null>(null)
  const [loading, setLoading] = useState(true)
  const [snapshot, setSnapshot] = useState<SessionSnapshot | null>(null)
  const [toasts, setToasts] = useState<ToastItem[]>([])

  const toast = useCallback((text: string, kind: ToastItem['kind'] = 'info') => {
    const id = ++toastSeq
    setToasts((prev) => [...prev, { id, text, kind }])
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id))
    }, 3200)
  }, [])

  const refreshSession = useCallback(async (): Promise<SessionState> => {
    try {
      const state = await api.get<SessionState>('/api/session')
      setSession(state)
      if (!state.authenticated) setSnapshot(null)
      return state
    } catch (err) {
      setSession({ authenticated: false, defaultAreaId: 6 })
      throw err
    }
  }, [])

  const refreshSnapshot = useCallback(async () => {
    try {
      const snap = await api.get<SessionSnapshot>('/api/session/snapshot')
      setSnapshot(snap)
    } catch {
      // snapshot failure is non-fatal
    }
  }, [])

  const login = useCallback(
    async (openId: string, areaId: number) => {
      await api.post('/api/login', { openId, areaId })
      saveCredentials({ openId, areaId })
      await refreshSession()
      await refreshSnapshot()
    },
    [refreshSession, refreshSnapshot],
  )

  const logout = useCallback(async () => {
    try {
      await api.post('/api/logout')
    } finally {
      clearCredentials()
    }
    setSnapshot(null)
    await refreshSession()
  }, [refreshSession])

  useEffect(() => {
    const bootstrap = async () => {
      // Prefer the stored credentials: sign in again silently so a restart of
      // the server or an expired cookie does not send the user back to login.
      const stored = loadCredentials()
      try {
        if (stored) {
          await api.post('/api/login', { openId: stored.openId, areaId: stored.areaId })
        }
        const state = await refreshSession()
        if (state.authenticated) await refreshSnapshot()
      } catch (err) {
        // Only discard credentials the server actually rejected. A network or
        // upstream failure must not silently log the user out.
        const rejected = err instanceof ApiError && (err.status === 400 || err.status === 401)
        if (stored && rejected) clearCredentials()
        setSession({ authenticated: false, defaultAreaId: stored?.areaId ?? 6 })
      } finally {
        setLoading(false)
      }
    }
    bootstrap()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const value = useMemo<AppContextValue>(
    () => ({ session, loading, login, logout, refreshSession, snapshot, refreshSnapshot, toast }),
    [session, loading, login, logout, refreshSession, snapshot, refreshSnapshot, toast],
  )

  return (
    <AppContext.Provider value={value}>
      {children}
      {toasts.length > 0 && (
        <div className="stack" style={{ position: 'fixed', left: 0, right: 0, bottom: 0, zIndex: 60 }}>
          {toasts.map((t) => (
            <div key={t.id} className="toast" style={{ background: t.kind === 'error' ? 'rgba(185,28,28,.95)' : undefined }}>
              {t.text}
            </div>
          ))}
        </div>
      )}
    </AppContext.Provider>
  )
}

export function useApp(): AppContextValue {
  const ctx = useContext(AppContext)
  if (!ctx) throw new Error('useApp must be used inside AppProvider')
  return ctx
}
