import { useEffect, useState } from 'react'
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useApp } from '../state'
import { money } from '../api'
import { Login } from './Login'

const NAV = [
  { to: '/', label: '首页', glyph: '⚡', end: true },
  { to: '/orders', label: '订单', glyph: '🧾' },
  { to: '/wallet', label: '钱包', glyph: '💳' },
  { to: '/nearby', label: '附近', glyph: '📍' },
  { to: '/me', label: '我的', glyph: '👤' },
]

export function Layout() {
  const { session, loading, logout, toast } = useApp()
  const navigate = useNavigate()
  const location = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)

  useEffect(() => {
    setMenuOpen(false)
  }, [location.pathname])

  if (loading) {
    return (
      <div className="empty" style={{ minHeight: '100vh', display: 'grid', placeItems: 'center' }}>
        加载中…
      </div>
    )
  }

  if (!session?.authenticated) {
    return <Login />
  }

  const user = session.user

  return (
    <>
      <div className="shell">
        <header className="topbar">
          <h1>⚡ neptune-charge</h1>
          <div className="spacer" />
          <div className="user-chip" onClick={() => setMenuOpen((v) => !v)}>
            <span className="dot" />
            <span>{user ? `余额 ¥${money(user.readyaccountmoney)}` : '未登录'}</span>
          </div>
        </header>

        {menuOpen && (
          <div className="card tight" style={{ marginBottom: 14 }}>
            <div className="row between">
              <div>
                <div style={{ fontWeight: 600 }}>{user?.nickname || user?.employeename || '用户'}</div>
                <div className="small muted">openId {session.openId?.slice(0, 10)}… · 区域 {session.areaId}</div>
              </div>
              <button
                className="btn sm danger"
                onClick={async () => {
                  await logout()
                  toast('已退出登录')
                  navigate('/')
                }}
              >
                退出登录
              </button>
            </div>
          </div>
        )}

        <main className="content">
          <Outlet />
        </main>
      </div>

      <nav className="nav">
        <div className="nav-inner">
          {NAV.map((item) => (
            <NavLink key={item.to} to={item.to} end={item.end} className={({ isActive }) => (isActive ? 'active' : '')}>
              <span className="glyph">{item.glyph}</span>
              <span>{item.label}</span>
            </NavLink>
          ))}
        </div>
      </nav>
    </>
  )
}
