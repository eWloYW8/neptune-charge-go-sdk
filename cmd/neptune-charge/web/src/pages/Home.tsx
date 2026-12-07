import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { durationText, formatBegin, money } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Loading } from '../components/ui'
import { useApi } from '../hooks'
import type { ChargeLog, ChargingSession, Result, SystemMessage } from '../types'
import { ScanModal, extractDevAddress } from './Scan'

export function Home() {
  const { snapshot, refreshSnapshot, toast } = useApp()
  const navigate = useNavigate()
  const [address, setAddress] = useState('')
  const [scanning, setScanning] = useState(false)

  const active = snapshot?.activeCharges ?? []
  const user = snapshot?.user
  const orders = useApi<{ term: string; orders: ChargeLog[] }>('/api/orders?kind=wallet')
  const system = useApi<Result<SystemMessage[]>>('/api/messages/system')
  const unread = (system.data?.data ?? []).filter((m) => Number(m.dealmark) === 0).length

  useEffect(() => {
    refreshSnapshot()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const recent = (orders.data?.orders ?? []).slice(0, 3)

  const submitAddress = (e: React.FormEvent) => {
    e.preventDefault()
    const addr = extractDevAddress(address)
    if (!addr) {
      toast('请输入设备号或扫描二维码', 'error')
      return
    }
    navigate(`/device?devAddress=${encodeURIComponent(addr)}`)
  }

  return (
    <>
      <section className="card">
        <div className="row between">
          <div>
            <div className="small muted">账户余额</div>
            <div className="big mono">¥{money(user?.readyaccountmoney)}</div>
          </div>
          <div className="stack" style={{ alignItems: 'flex-end' }}>
            <Badge kind={(user?.readyaccountmoney ?? 0) > 0 ? 'ok' : 'warn'}>
              {(user?.readyaccountmoney ?? 0) > 0 ? '余额可用' : '余额不足'}
            </Badge>
            {snapshot && snapshot.refundableCents > 0 && (
              <span className="small muted">可退款 ¥{money(snapshot.refundableCents)}</span>
            )}
          </div>
        </div>
        <div className="divider" />
        <div className="grid grid-2 small muted">
          <span>赠送余额 ¥{money(user?.givenaccountmoney)}</span>
          <span style={{ textAlign: 'right' }}>电子卡 {snapshot?.cards?.length ?? 0} 张</span>
        </div>
      </section>

      {active.length > 0 && (
        <section className="card" style={{ borderColor: 'var(--brand)' }}>
          <div className="card-title">充电中</div>
          <div className="stack">
            {active.map((s) => (
              <ActiveSession key={s.chargeSerialNo + s.devaddress + s.devport} session={s} />
            ))}
          </div>
        </section>
      )}

      <section className="card">
        <div className="card-title">扫码或输入设备号</div>
        <button className="btn primary block" onClick={() => setScanning(true)}>
          扫码充电
        </button>
        <form className="row" style={{ marginTop: 10 }} onSubmit={submitAddress}>
          <input
            className="input mono"
            value={address}
            onChange={(e) => setAddress(e.target.value)}
            placeholder="设备号"
            inputMode="numeric"
          />
          <button className="btn" disabled={!address.trim()}>
            查询
          </button>
        </form>
      </section>

      <section className="tiles">
        <Link className="tile" to="/orders">
          <span className="glyph">🧾</span>
          订单
        </Link>
        <Link className="tile" to="/wallet">
          <span className="glyph">💰</span>
          充值
        </Link>
        <Link className="tile" to="/wallet/cards">
          <span className="glyph">💳</span>
          电子卡
        </Link>
        <Link className="tile" to="/nearby">
          <span className="glyph">📍</span>
          附近
        </Link>
        <Link className="tile" to="/invoices">
          <span className="glyph">📄</span>
          发票
        </Link>
        <Link className="tile" to="/messages">
          <span className="glyph">🔔</span>
          消息{unread > 0 ? ` (${unread})` : ''}
        </Link>
        <Link className="tile" to="/reservations">
          <span className="glyph">⏰</span>
          预约
        </Link>
        <Link className="tile" to="/faults">
          <span className="glyph">🛠️</span>
          报障
        </Link>
        <Link className="tile" to="/help">
          <span className="glyph">❓</span>
          帮助
        </Link>
      </section>

      <section className="card">
        <div className="row between">
          <div className="card-title" style={{ margin: 0 }}>
            最近订单
          </div>
          <Link className="small" to="/orders">
            全部
          </Link>
        </div>
        <div className="list">
          {orders.loading && <Loading />}
          {!orders.loading && recent.length === 0 && <Empty>暂无订单</Empty>}
          {recent.map((o) => (
            <Link
              key={`${o.devaddress}-${o.devport}-${o.begindt}`}
              className="list-item"
              to={`/orders/${encodeURIComponent(String(o.begindt))}?devAddress=${o.devaddress}&port=${o.devport}&dealMark=${o.dealmark}&order=${encodeURIComponent(JSON.stringify(o))}`}
            >
              <div className="grow">
                <div style={{ fontWeight: 600 }}>{o.name || `设备 ${o.devaddress}`}</div>
                <div className="small muted">
                  {formatBegin(String(o.begindt))} · {durationText(Number(o.chargetime))}
                </div>
              </div>
              <div className="mono">¥{money(Number(o.consumemoney))}</div>
            </Link>
          ))}
        </div>
      </section>

      {scanning && <ScanModal onClose={() => setScanning(false)} />}
    </>
  )
}

function ActiveSession({ session }: { session: ChargingSession }) {
  return (
    <Link
      className="list-item"
      to={`/charging/${encodeURIComponent(session.begindt)}?devAddress=${session.devaddress}&port=${session.devport}`}
    >
      <div className="grow">
        <div style={{ fontWeight: 600 }}>
          设备 {session.devaddress} · 插口 {session.devport}
        </div>
        <div className="small muted">开始于 {formatBegin(session.begindt)}</div>
      </div>
      <Badge kind="ok">充电中</Badge>
    </Link>
  )
}

// useSnapshotRefresh is kept for callers that need the latest snapshot value.
export function useSnapshotRefresh() {
  const { snapshot } = useApp()
  return useMemo(() => snapshot, [snapshot])
}
