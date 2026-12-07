import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { api, durationText, endReason, formatBegin, money } from '../api'
import { useApp } from '../state'
import { Badge, Empty, LineChart, Loading } from '../components/ui'
import { useApi } from '../hooks'
import type { BillInfo, ChargingSession, DeviceInfo, PowerLogResponse } from '../types'

interface SessionMeta {
  device: DeviceInfo
  bill: BillInfo
  isCabinet: boolean
}

export function ChargingDetail() {
  const { beginDate } = useParams<{ beginDate: string }>()
  const [search] = useSearchParams()
  const navigate = useNavigate()
  const { toast, refreshSnapshot } = useApp()
  const devAddress = search.get('devAddress') ?? ''
  const port = search.get('port') ?? ''
  const [busy, setBusy] = useState(false)
  const [startedAt] = useState(() => Date.now())

  const meta = useApi<SessionMeta>(
    devAddress && port && beginDate
      ? `/api/charging/session?devAddress=${encodeURIComponent(devAddress)}&port=${encodeURIComponent(port)}&beginDate=${encodeURIComponent(beginDate)}`
      : null,
  )
  const bill = useApi<{ success: boolean; msg: string; data: BillInfo }>(
    devAddress && port && beginDate
      ? `/api/charging/bill?devAddress=${encodeURIComponent(devAddress)}&port=${encodeURIComponent(port)}&beginDate=${encodeURIComponent(beginDate)}`
      : null,
  )
  const power = useApi<PowerLogResponse>(
    devAddress && port && beginDate
      ? `/api/charging/power?devAddress=${encodeURIComponent(devAddress)}&port=${encodeURIComponent(port)}&beginDate=${encodeURIComponent(beginDate)}&dealMark=${meta.data?.bill?.dealmark ?? 0}`
      : null,
  )
  const active = useApi<{ success: boolean; sessions: ChargingSession[] }>(`/api/charging/status`)

  useEffect(() => {
    const timer = window.setInterval(() => {
      bill.reload()
      power.reload()
      active.reload()
    }, 15_000)
    return () => window.clearInterval(timer)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [devAddress, port, beginDate])

  const stopped = Boolean(bill.data?.data?.enddt)
  const elapsed = useMemo(() => Math.floor((Date.now() - startedAt) / 1000) + (bill.data?.data?.chargetime ?? 0), [bill.data, startedAt])

  const stop = async () => {
    if (!meta.data) return
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/charging/stop', {
        devAddress,
        port,
        isCabinet: meta.data.isCabinet,
      })
      if (res.success) {
        toast('已发送停止指令')
        await refreshSnapshot()
        bill.reload()
      } else {
        toast(res.msg || '停止失败', 'error')
      }
    } catch (err) {
      toast(err instanceof Error ? err.message : '停止失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  const door = async () => {
    try {
      const res = await api.get<{ success: boolean; msg: string; data: string }>(
        `/api/charging/door?devAddress=${encodeURIComponent(devAddress)}&port=${encodeURIComponent(port)}&beginDate=${encodeURIComponent(beginDate ?? '')}`,
      )
      if (!res.success) {
        toast(res.msg || '获取开门密码失败', 'error')
        return
      }
      toast(`开门密码 ${res.data}`)
    } catch (err) {
      toast(err instanceof Error ? err.message : '获取开门密码失败', 'error')
    }
  }

  if (meta.loading) return <Loading />

  return (
    <>
      <section className="card">
        <div className="row between">
          <div>
            <div className="small muted">充电状态</div>
            <div style={{ fontSize: 20, fontWeight: 700 }}>{stopped ? '已结束' : '充电中'}</div>
          </div>
          <Badge kind={stopped ? 'warn' : 'ok'}>{stopped ? '订单完成' : '进行中'}</Badge>
        </div>
        <div className="divider" />
        <dl className="kv">
          <dt>设备</dt>
          <dd>{meta.data?.device?.devname || devAddress}</dd>
          <dt>插口</dt>
          <dd>{port}</dd>
          <dt>开始时间</dt>
          <dd>{formatBegin(beginDate ?? '')}</dd>
          <dt>充电时长</dt>
          <dd>{durationText(elapsed)}</dd>
          <dt>已消费</dt>
          <dd className="mono">¥{money(bill.data?.data?.consumemoney)}</dd>
          {bill.data?.data?.enddt ? (
            <>
              <dt>结束时间</dt>
              <dd>{new Date(bill.data.data.enddt).toLocaleString()}</dd>
              <dt>结束原因</dt>
              <dd>{bill.data.data.endtype === undefined ? '--' : endReason(Number(bill.data.data.endtype))}</dd>
            </>
          ) : null}
        </dl>
      </section>

      <section className="card">
        <div className="card-title">实时功率</div>
        {power.loading && <Loading />}
        {!power.loading && power.data && <LineChart points={power.data.power} color="#0f9d58" unit="W" />}
      </section>

      <section className="card">
        <div className="card-title">充电曲线</div>
        {power.data && (
          <div className="stack">
            <div>
              <div className="small muted">电流 (A)</div>
              <LineChart points={power.data.current} color="#2563eb" unit="A" />
            </div>
            <div>
              <div className="small muted">电压 (V)</div>
              <LineChart points={power.data.voltage} color="#7c3aed" unit="V" />
            </div>
          </div>
        )}
      </section>

      <div className="grid grid-2">
        {!stopped && (
          <button className="btn danger block" disabled={busy} onClick={stop}>
            {busy ? '停止中…' : '停止充电'}
          </button>
        )}
        {meta.data?.isCabinet && (
          <button className="btn block" onClick={door}>
            开门密码
          </button>
        )}
        <button className="btn block" onClick={() => navigate('/')}>
          返回首页
        </button>
      </div>

      {stopped && (
        <button className="btn primary block" onClick={() => navigate('/orders')}>
          查看订单记录
        </button>
      )}
    </>
  )
}
