import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { api, durationText, formatBegin, money } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Loading, Modal } from '../components/ui'
import { useApi } from '../hooks'
import type {
  ChargeLog,
  ChargingSession,
  PortView,
  PortsResponse,
  SessionSnapshot,
} from '../types'

interface ResolveResponse {
  success: boolean
  msg: string
  data: { devaddress: string; port: string }
}

export function Home() {
  const { snapshot, refreshSnapshot, toast } = useApp()
  const navigate = useNavigate()
  const [address, setAddress] = useState('')
  const [resolving, setResolving] = useState(false)
  const [picked, setPicked] = useState<PortsResponse | null>(null)
  const [selectedPort, setSelectedPort] = useState<string | null>(null)

  const active = snapshot?.activeCharges ?? []
  const user = snapshot?.user
  const orders = useApi<{ term: string; orders: ChargeLog[] }>('/api/orders?kind=wallet')

  useEffect(() => {
    refreshSnapshot()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const recent = (orders.data?.orders ?? []).slice(0, 3)

  const openDevice = async (addr: string) => {
    setResolving(true)
    try {
      const resolved = await api.get<ResolveResponse>(
        `/api/devices/resolve?devAddress=${encodeURIComponent(addr)}`,
      )
      if (!resolved.success) {
        toast(resolved.msg || '设备不存在', 'error')
        return
      }
      const deviceAddr = resolved.data.devaddress
      const ports = await api.get<PortsResponse>(`/api/devices/ports?devAddress=${encodeURIComponent(deviceAddr)}`)
      setPicked(ports)
      const preferred = resolved.data.port !== '00' ? resolved.data.port : ports.ports.find((p) => p.idle)?.number
      setSelectedPort(preferred ?? null)
    } catch (err) {
      toast(err instanceof Error ? err.message : '加载设备失败', 'error')
    } finally {
      setResolving(false)
    }
  }

  const submitAddress = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!address.trim()) return
    await openDevice(address.trim())
  }

  const startCharging = () => {
    if (!picked || !selectedPort) return
    navigate(`/charge?devAddress=${encodeURIComponent(picked.device.devaddress)}&port=${selectedPort}`)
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
        <div className="card-title">扫码 / 输入设备号</div>
        <form className="row" onSubmit={submitAddress}>
          <input
            className="input mono"
            value={address}
            onChange={(e) => setAddress(e.target.value)}
            placeholder="设备地址或 14/16 位设备号"
            inputMode="numeric"
          />
          <button className="btn primary" disabled={resolving || !address.trim()}>
            {resolving ? '查询中' : '查询'}
          </button>
        </form>
        <p className="small muted" style={{ margin: '10px 0 0' }}>
          可用手机相机扫描充电桩二维码获得设备地址。
        </p>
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
          消息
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
            <Link key={`${o.devaddress}-${o.devport}-${o.begindt}`} className="list-item" to={`/orders/${encodeURIComponent(o.begindt)}?devAddress=${o.devaddress}&port=${o.devport}&dealMark=${o.dealmark}`}>
              <div className="grow">
                <div style={{ fontWeight: 600 }}>{o.name || `设备 ${o.devaddress}`}</div>
                <div className="small muted">
                  {formatBegin(o.begindt)} · {durationText(o.chargetime)}
                </div>
              </div>
              <div className="mono">¥{money(o.consumemoney)}</div>
            </Link>
          ))}
        </div>
      </section>

      {picked && (
        <Modal
          title={picked.device.devname || '选择插座'}
          onClose={() => setPicked(null)}
          footer={
            <div className="stack">
              <div className="row">
                <button className="btn block" onClick={() => setPicked(null)}>
                  取消
                </button>
                <button className="btn primary block" disabled={!selectedPort} onClick={startCharging}>
                  下一步
                </button>
              </div>
              <button
                className="btn soft block"
                onClick={() =>
                  navigate(
                    `/car?devAddress=${encodeURIComponent(picked.device.devaddress)}&port=${selectedPort ?? '01'}`,
                  )
                }
              >
                新能源汽车充电
              </button>
            </div>
          }
        >
          <div className="small muted">
            {picked.device.devdescript} · {picked.device.workTime || '全天'}
          </div>
          <PortGrid ports={picked.ports} selected={selectedPort} onSelect={setSelectedPort} />
        </Modal>
      )}
    </>
  )
}

function ActiveSession({ session }: { session: ChargingSession }) {
  return (
    <Link
      className="list-item"
      to={`/charging/${encodeURIComponent(session.begindt)}?devAddress=${session.devaddress}&port=${session.devport}&serial=${encodeURIComponent(session.chargeSerialNo ?? '')}`}
    >
      <div className="grow">
        <div style={{ fontWeight: 600 }}>
          设备 {session.devaddress} · 插口 {session.devport}
        </div>
        <div className="small muted">
          开始于 {formatBegin(session.begindt)}
          {session.chargeSerialNo ? ` · 订单 ${session.chargeSerialNo}` : ''}
        </div>
      </div>
      <Badge kind="ok">充电中</Badge>
    </Link>
  )
}

export function PortGrid({
  ports,
  selected,
  onSelect,
}: {
  ports: PortView[]
  selected: string | null
  onSelect: (p: string) => void
}) {
  const sorted = useMemo(() => ports, [ports])
  return (
    <div className="ports">
      {sorted.map((p) => {
        const cls = p.idle ? 'idle' : p.inUse ? 'inuse' : p.fault ? 'fault' : ''
        const disabled = !p.idle
        return (
          <button
            key={p.number}
            type="button"
            disabled={disabled}
            onClick={() => onSelect(p.number)}
            className={`port ${cls}${selected === p.number ? ' selected' : ''}`}
          >
            <strong>{p.number}</strong>
            {p.idle ? '空闲' : p.stored ? '已充满' : p.inUse ? '充电中' : p.fault ? '故障' : '不可用'}
          </button>
        )
      })}
    </div>
  )
}

export function useSnapshotRefresh(): SessionSnapshot | null {
  const { snapshot } = useApp()
  return snapshot
}
