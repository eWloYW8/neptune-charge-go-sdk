import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Loading } from '../components/ui'
import type { PortsResponse } from '../types'
import type { PortView } from '../components/ui'

interface ResolveResponse {
  success: boolean
  msg: string
  data: { devaddress: string; port: string }
}

// DevicePage resolves a scanned code or address, shows the socket grid, and
// routes into either e-bike or new energy charging.
export function DevicePage() {
  const [search] = useSearchParams()
  const navigate = useNavigate()
  const { toast } = useApp()
  const raw = search.get('devAddress') ?? ''
  const [data, setData] = useState<PortsResponse | null>(null)
  const [resolvedPort, setResolvedPort] = useState('')
  const [selected, setSelected] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    const load = async () => {
      setLoading(true)
      setError(null)
      try {
        const resolved = await api.get<ResolveResponse>(`/api/devices/resolve?devAddress=${encodeURIComponent(raw)}`)
        if (!resolved.success) throw new Error(resolved.msg || '设备不存在')
        const addr = resolved.data.devaddress
        const ports = await api.get<PortsResponse>(`/api/devices/ports?devAddress=${encodeURIComponent(addr)}`)
        if (cancelled) return
        setData(ports)
        setResolvedPort(resolved.data.port)
        setSelected(resolved.data.port !== '00' ? resolved.data.port : ports.ports.find((p) => p.idle)?.number ?? null)
      } catch (err) {
        if (!cancelled) setError(err instanceof Error ? err.message : '加载设备失败')
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    if (raw) load()
    else {
      setError('缺少设备地址')
      setLoading(false)
    }
    return () => {
      cancelled = true
    }
  }, [raw])

  const free = useMemo(() => (data?.ports ?? []).filter((p) => p.idle).length, [data])
  const inUse = useMemo(() => (data?.ports ?? []).filter((p) => p.inUse).length, [data])

  if (loading) return <Loading />
  if (error) {
    return (
      <>
        <Empty>{error}</Empty>
        <button className="btn block" onClick={() => navigate('/')}>
          返回首页
        </button>
      </>
    )
  }
  if (!data) return <Empty>设备信息不可用</Empty>

  const device = data.device
  const isCarPile = device.devtypeid === 30 || device.devtypeid === 31 || device.devtypeid === 32

  return (
    <>
      <section className="card">
        <div className="row between">
          <div>
            <div style={{ fontWeight: 650, fontSize: 16 }}>{device.devname || '充电站'}</div>
            <div className="small muted">{device.devdescript || device.areaName}</div>
          </div>
          <Badge kind={device.isuse === 1 ? 'ok' : 'danger'}>{device.isuse === 1 ? '可用' : '停用'}</Badge>
        </div>
        <div className="divider" />
        <div className="grid grid-3 small">
          <div>
            <div className="muted">空闲</div>
            <div className="mono" style={{ fontWeight: 650 }}>{free}</div>
          </div>
          <div>
            <div className="muted">使用中</div>
            <div className="mono" style={{ fontWeight: 650 }}>{inUse}</div>
          </div>
          <div>
            <div className="muted">营业时间</div>
            <div className="mono">{device.workTime || '全天'}</div>
          </div>
        </div>
        {device.help && (
          <>
            <div className="divider" />
            <div className="small muted" style={{ whiteSpace: 'pre-wrap' }}>{device.help.replace(/\|/g, '\n')}</div>
          </>
        )}
      </section>

      <section className="card">
        <div className="card-title">选择插座</div>
        <div className="ports">
          {(data.ports ?? []).map((p) => (
            <PortButton key={p.number} port={p} selected={selected === p.number} onSelect={() => p.idle && setSelected(p.number)} />
          ))}
        </div>
        {resolvedPort && resolvedPort !== '00' && (
          <p className="small muted" style={{ marginTop: 10 }}>
            二维码指定插口 {resolvedPort}
          </p>
        )}
      </section>

      <div className="grid grid-2">
        <button
          className="btn primary block"
          disabled={!selected}
          onClick={() => navigate(`/charge?devAddress=${encodeURIComponent(device.devaddress)}&port=${selected}`)}
        >
          电瓶车充电
        </button>
        <button
          className="btn block"
          disabled={!selected}
          onClick={() => navigate(`/car?devAddress=${encodeURIComponent(device.devaddress)}&port=${selected}`)}
        >
          新能源汽车充电
        </button>
      </div>
      {isCarPile && (
        <p className="small muted" style={{ textAlign: 'center' }}>
          该设备为新能源汽车充电桩。
        </p>
      )}
      <button
        className="btn soft block"
        onClick={() =>
          api
            .get<{ success: boolean; msg: string; data: string }>(`/api/devices/service-tel?devAddress=${encodeURIComponent(device.devaddress)}`)
            .then((r) => {
              if (r.success && r.data) toast(`客服电话 ${r.data}`)
              else toast(r.msg || '暂无客服电话', 'error')
            })
            .catch(() => toast('获取客服电话失败', 'error'))
        }
      >
        联系客服
      </button>
    </>
  )
}

function PortButton({ port, selected, onSelect }: { port: PortView; selected: boolean; onSelect: () => void }) {
  const cls = port.idle ? 'idle' : port.inUse ? 'inuse' : port.fault ? 'fault' : ''
  const label = port.idle
    ? '空闲'
    : port.stored
      ? '已充满'
      : port.inUse
        ? '充电中'
        : port.fault
          ? '故障'
          : '不可用'
  return (
    <button type="button" disabled={!port.idle} onClick={onSelect} className={`port ${cls}${selected ? ' selected' : ''}`}>
      <strong>{port.number}</strong>
      {label}
    </button>
  )
}
