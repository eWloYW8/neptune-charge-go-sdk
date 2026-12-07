import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { api, formatDate } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Field, Loading, Modal } from '../components/ui'
import { useApi } from '../hooks'
import type { Reservation, ReservationState } from '../types'

const STATE_LABEL: Record<ReservationState, string> = {
  pending: '等待中',
  running: '已启动',
  done: '已完成',
  cancelled: '已取消',
  failed: '失败',
}

function stateKind(s: ReservationState): 'ok' | 'warn' | 'danger' | undefined {
  switch (s) {
    case 'pending':
      return 'warn'
    case 'running':
      return 'ok'
    case 'failed':
      return 'danger'
    default:
      return undefined
  }
}

// defaultSchedule returns a datetime-local value one hour from now.
export function defaultSchedule(): string {
  const d = new Date(Date.now() + 60 * 60 * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// ScheduleReservation is the dialog used from the charge screen. It receives
// the already-selected billing options so a reservation behaves like pressing
// start at the scheduled time.
export function ScheduleReservation({
  devAddress,
  port,
  mode,
  money,
  hours,
  fullStop,
  payType,
  cardUserId,
  safeOpen,
  onClose,
}: {
  devAddress: string
  port: string
  mode: string
  money: number
  hours: number
  fullStop: boolean
  payType: number
  cardUserId: string
  safeOpen: number
  onClose: () => void
}) {
  const { toast } = useApp()
  const [when, setWhen] = useState(defaultSchedule())
  const [busy, setBusy] = useState(false)

  const submit = async () => {
    const at = new Date(when)
    if (Number.isNaN(at.getTime())) {
      toast('请选择有效的日期时间', 'error')
      return
    }
    if (at.getTime() < Date.now() + 60_000) {
      toast('预约时间需晚于当前时间至少一分钟', 'error')
      return
    }
    setBusy(true)
    try {
      const res = await api.post<Reservation>('/api/reservations', {
        devAddress,
        port,
        mode,
        money,
        hours,
        fullStop,
        payType,
        cardUserId,
        safeOpen,
        scheduledAt: at.toISOString(),
      })
      toast(`已预约 ${formatDate(at.getTime())}`)
      if (res?.id) onClose()
    } catch (err) {
      toast(err instanceof Error ? err.message : '预约失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="预约充电"
      onClose={onClose}
      footer={
        <button className="btn primary block" disabled={busy} onClick={submit}>
          {busy ? '提交中…' : '确认预约'}
        </button>
      }
    >
      <div className="small muted">
        设备 {devAddress} · 插口 {port}
      </div>
      <Field label="预约时间">
        <input className="input" type="datetime-local" value={when} onChange={(e) => setWhen(e.target.value)} />
      </Field>
      <p className="small muted">
        到达预约时间后，如果插口空闲将自动启动充电；若插口被占用则本次预约失败。
      </p>
    </Modal>
  )
}

// Reservations lists and manages the account's scheduled jobs.
export function Reservations() {
  const { toast } = useApp()
  const navigate = useNavigate()
  const list = useApi<{ reservations: Reservation[] }>('/api/reservations')

  useEffect(() => {
    const t = window.setInterval(() => list.reload(), 20_000)
    return () => window.clearInterval(t)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const items = useMemo(() => {
    const all = list.data?.reservations ?? []
    return [...all].sort((a, b) => new Date(a.scheduledAt).getTime() - new Date(b.scheduledAt).getTime())
  }, [list.data])

  const cancel = async (r: Reservation) => {
    try {
      await api.post('/api/reservations/cancel', { id: r.id })
      toast('已取消预约')
      list.reload()
    } catch (err) {
      toast(err instanceof Error ? err.message : '取消失败', 'error')
    }
  }

  const remove = async (r: Reservation) => {
    try {
      await api.post('/api/reservations/delete', { id: r.id })
      list.reload()
    } catch (err) {
      toast(err instanceof Error ? err.message : '删除失败', 'error')
    }
  }

  return (
    <>
      <section className="card">
        <div className="card-title">我的预约</div>
        <div className="list">
          {list.loading && <Loading />}
          {!list.loading && items.length === 0 && <Empty>暂无预约</Empty>}
          {items.map((r) => (
            <div key={r.id} className="list-item" style={{ flexDirection: 'column', alignItems: 'stretch' }}>
              <div className="row between">
                <div className="grow">
                  <div className="row" style={{ gap: 6 }}>
                    <span style={{ fontWeight: 600 }}>{formatDate(new Date(r.scheduledAt).getTime())}</span>
                    <Badge kind={stateKind(r.state)}>{STATE_LABEL[r.state] ?? r.state}</Badge>
                  </div>
                  <div className="small muted">
                    {r.devName || '充电站'} · 插口 {r.port} · {r.devAddress}
                  </div>
                  {r.message && <div className="small muted">{r.message}</div>}
                </div>
              </div>
              <div className="row" style={{ marginTop: 8 }}>
                {r.state === 'pending' && (
                  <button className="btn sm danger" onClick={() => cancel(r)}>
                    取消
                  </button>
                )}
                {r.state === 'running' && r.sessionBegin && (
                  <button
                    className="btn sm primary"
                    onClick={() =>
                      navigate(
                        `/charging/${encodeURIComponent(r.sessionBegin)}?devAddress=${r.devAddress}&port=${r.port}`,
                      )
                    }
                  >
                    查看充电
                  </button>
                )}
                {r.state !== 'pending' && (
                  <button className="btn sm" onClick={() => remove(r)}>
                    删除记录
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      </section>
      <Link className="btn block" to="/">
        返回首页
      </Link>
    </>
  )
}
