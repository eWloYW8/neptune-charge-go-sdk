// Credential persistence. The openId and areaId are kept in localStorage so a
// returning visitor is signed in automatically; the session cookie itself is
// HttpOnly and never touched here.

export interface StoredCredentials {
  openId: string
  areaId: number
}

const KEY = 'neptune.credentials'

export function loadCredentials(): StoredCredentials | null {
  try {
    const raw = window.localStorage.getItem(KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<StoredCredentials>
    const openId = typeof parsed.openId === 'string' ? parsed.openId.trim() : ''
    const areaId = Number(parsed.areaId)
    if (!openId) return null
    return { openId, areaId: Number.isFinite(areaId) && areaId > 0 ? areaId : 6 }
  } catch {
    return null
  }
}

export function saveCredentials(creds: StoredCredentials): void {
  try {
    window.localStorage.setItem(KEY, JSON.stringify(creds))
  } catch {
    // storage can be unavailable in private mode; login still works
  }
}

export function clearCredentials(): void {
  try {
    window.localStorage.removeItem(KEY)
  } catch {
    // ignore
  }
}
