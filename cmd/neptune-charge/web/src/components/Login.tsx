import { useState } from 'react'
import { useApp } from '../state'
import { ApiError } from '../api'
import { Field } from './ui'
import { loadCredentials } from '../storage'

export function Login() {
  const { login, session } = useApp()
  const stored = loadCredentials()
  const [openId, setOpenId] = useState(stored?.openId ?? '')
  const [areaId, setAreaId] = useState(String(session?.defaultAreaId ?? stored?.areaId ?? 6))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await login(openId.trim(), Number(areaId) || (session?.defaultAreaId ?? 6))
    } catch (err) {
      setError(err instanceof ApiError ? err.message : String(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="login-wrap">
      <form className="login-card" onSubmit={submit}>
        <h1>⚡ neptune-charge</h1>
        <Field label="openId">
          <input
            className="input"
            value={openId}
            onChange={(e) => setOpenId(e.target.value)}
            placeholder="ois…"
            autoCapitalize="off"
            autoCorrect="off"
            spellCheck={false}
            required
          />
        </Field>
        <Field label="区域 ID">
          <input
            className="input mono"
            type="number"
            value={areaId}
            onChange={(e) => setAreaId(e.target.value)}
            required
          />
        </Field>
        {error && <div className="small" style={{ color: 'var(--danger)' }}>{error}</div>}
        <button className="btn primary block" type="submit" disabled={busy || !openId.trim()}>
          {busy ? '登录中…' : '登录'}
        </button>
      </form>
    </div>
  )
}
