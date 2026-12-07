import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api, fen, formatDate, money, yuan } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Field, Loading } from '../components/ui'
import { useApi } from '../hooks'
import type { CardView, CarPrice, DeviceInfo, Result } from '../types'

interface CarSession {
  deviceNo: string
  portNo: string
  payType: number
  userId: string
  chargeSerialNo: string
}

interface CarBill {
  deviceNo: string
  devicePort: string
  chargeSerialNo: string
  totalConsumeAmount: number
  consumeAmount: number
  eleconsum: number
  chargetime: number
  begindt: number
  enddt: number
}

interface CarPower {
  deviceNo: string
  devicePort: string
  chargeSerialNo: string
  consumeAmount: number
  eleconsum: number
  power: number
  chargetime: number
}

// waitForCarStart polls car/start_result until the pile confirms the session.
async function waitForCarStart(serial: string, timeoutMs = 90_000): Promise<boolean> {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    await new Promise((r) => window.setTimeout(r, 5000))
    try {
      const res = await api.get<{ success: boolean; data: unknown }>(
        `/api/car/result?chargeSerialNo=${encodeURIComponent(serial)}`,
      )
      if (res.success) return true
    } catch {
      // keep polling
    }
  }
  return false
}

const PERIODS = [
  { key: 'jian', label: '尖', color: '#dc2626' },
  { key: 'feng', label: '峰', color: '#ea580c' },
  { key: 'ping', label: '平', color: '#0f9d58' },
  { key: 'gu', label: '谷', color: '#2563eb' },
] as const

export function CarCharging() {
  const [search] = useSearchParams()
  const navigate = useNavigate()
  const { toast, snapshot, refreshSnapshot } = useApp()
  const devAddress = search.get('devAddress') ?? ''
  const [port, setPort] = useState(search.get('port') ?? '01')
  const [payType, setPayType] = useState(1)
  const [cardId, setCardId] = useState('')
  const [busy, setBusy] = useState(false)
  const [session, setSession] = useState<CarSession | null>(null)

  const device = useApi<Result<DeviceInfo>>(
    devAddress ? `/api/devices/info?devAddress=${encodeURIComponent(devAddress)}` : null,
  )
  const price = useApi<Result<CarPrice>>(
    devAddress ? `/api/car/price?deviceNo=${encodeURIComponent(device.data?.data?.deviceNo || devAddress)}` : null,
  )
  const cards = useApi<{ success: boolean; cards: CardView[] }>('/api/cards?carState=1')

  useEffect(() => {
    if (cards.data?.cards && cards.data.cards.length > 0 && !cardId) setCardId(cards.data.cards[0].userId)
  }, [cards.data, cardId])

  const start = async () => {
    if (payType === 3) {
      toast('微信支付需在微信内置浏览器中打开本应用完成', 'error')
      return
    }
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string; data: string }>('/api/car/start', {
        deviceNo: device.data?.data?.deviceNo || devAddress,
        portNo: port,
        payType,
        userId: payType === 2 ? cardId : '',
      })
      if (!res.success || !res.data) {
        toast(res.msg || '启动失败', 'error')
        return
      }
      const started = await waitForCarStart(res.data)
      if (!started) {
        toast('充电桩未响应启动指令，请稍后在订单页查看', 'error')
        return
      }
      setSession({
        deviceNo: device.data?.data?.deviceNo || devAddress,
        portNo: port,
        payType,
        userId: cardId,
        chargeSerialNo: res.data,
      })
      toast('充电已启动')
    } catch (err) {
      toast(err instanceof Error ? err.message : '启动失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  if (!devAddress) return <Empty>缺少设备地址</Empty>
  if (device.loading) return <Loading />

  if (session) {
    return <CarSessionView session={session} onDone={() => { setSession(null); refreshSnapshot(); navigate('/orders') }} />
  }

  return (
    <>
      <section className="card">
        <div className="row between">
          <div>
            <div style={{ fontWeight: 650 }}>{device.data?.data?.devname || '充电桩'}</div>
            <div className="small muted">{device.data?.data?.devdescript || devAddress}</div>
          </div>
          <Badge kind={device.data?.data?.isuse === 1 ? 'ok' : 'danger'}>
            {device.data?.data?.isuse === 1 ? '可用' : '停用'}
          </Badge>
        </div>
        <div className="divider" />
        <Field label="充电枪">
          <div className="seg">
            {(device.data?.data?.portstatur?.length ?? 2) > 1
              ? ['01', '02'].map((p) => (
                  <button key={p} type="button" className={port === p ? 'active' : ''} onClick={() => setPort(p)}>
                    {p} 号枪
                  </button>
                ))
              : null}
          </div>
        </Field>
      </section>

      <section className="card">
        <div className="card-title">分时电价</div>
        {price.loading && <Loading />}
        {!price.loading && !price.data?.data && <Empty>该桩未配置电价</Empty>}
        {price.data?.data && <PriceTable price={price.data.data} />}
      </section>

      <section className="card">
        <div className="card-title">支付方式</div>
        <div className="seg">
          <button type="button" className={payType === 1 ? 'active' : ''} onClick={() => setPayType(1)}>
            余额 ¥{money(snapshot?.user.readyaccountmoney)}
          </button>
          {(cards.data?.cards.length ?? 0) > 0 && (
            <button type="button" className={payType === 2 ? 'active' : ''} onClick={() => setPayType(2)}>
              电子卡
            </button>
          )}
        </div>
        {payType === 2 && (
          <Field label="选择电子卡">
            <select className="input" value={cardId} onChange={(e) => setCardId(e.target.value)}>
              {(cards.data?.cards ?? []).map((c) => (
                <option key={c.userId} value={c.userId}>
                  {c.carNo || c.userId} · ¥{c.balanceYuan.toFixed(2)}
                </option>
              ))}
            </select>
          </Field>
        )}
      </section>

      <button className="btn primary block" disabled={busy} onClick={start}>
        {busy ? '启动中…' : '开始充电'}
      </button>
      <p className="small muted" style={{ textAlign: 'center' }}>
        新能源汽车充电按实际电量计费，结束后结算。
      </p>
    </>
  )
}

function PriceTable({ price }: { price: CarPrice }) {
  return (
    <div className="stack small">
      {PERIODS.map((p) => {
        const period = price[`${p.key}TimePeriod` as keyof CarPrice] as string
        const ele = Number(price[`${p.key}ElePrice` as keyof CarPrice] ?? 0)
        const svc = Number(price[`${p.key}ServicePrice` as keyof CarPrice] ?? 0)
        const active = price.currentPeriod === PERIODS.indexOf(p)
        return (
          <div key={p.key} className="row between" style={{ opacity: period ? 1 : 0.4 }}>
            <span className="row" style={{ gap: 6 }}>
              <span style={{ width: 8, height: 8, borderRadius: 4, background: p.color }} />
              {p.label}
              {active && <Badge kind="ok">当前</Badge>}
            </span>
            <span className="mono">
              {period || '--'} · 电 {yuan(ele)} + 服 {yuan(svc)} 元/度
            </span>
          </div>
        )
      })}
    </div>
  )
}

function CarSessionView({ session, onDone }: { session: CarSession; onDone: () => void }) {
  const { toast } = useApp()
  const serial = session.chargeSerialNo
  const [bill, setBill] = useState<CarBill | null>(null)
  const [power, setPower] = useState<CarPower | null>(null)
  const [busy, setBusy] = useState(false)
  const [elapsed, setElapsed] = useState(0)

  useEffect(() => {
    let stopped = false
    const poll = async () => {
      if (stopped) return
      try {
        const snapshot = await api.get<Result<CarPower>>(`/api/car/power?chargeSerialNo=${encodeURIComponent(serial)}`)
        if (snapshot.data) setPower(snapshot.data)
        const billRes = await api.get<Result<CarBill>>(`/api/car/bill?chargeSerialNo=${encodeURIComponent(serial)}`)
        if (billRes.data?.enddt) {
          setBill(billRes.data)
          stopped = true
          return
        }
      } catch {
        // keep polling
      }
      window.setTimeout(poll, 5000)
    }
    poll()
    return () => {
      stopped = true
    }
  }, [serial])

  useEffect(() => {
    const t = window.setInterval(() => setElapsed((e) => e + 1), 1000)
    return () => window.clearInterval(t)
  }, [])

  const stop = async () => {
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/car/stop', {
        deviceNo: session.deviceNo,
        portNo: session.portNo,
        chargeSerialNo: serial,
      })
      if (!res.success) {
        toast(res.msg || '停止失败', 'error')
        return
      }
      toast('已发送停止指令')
      const billRes = await api.get<Result<CarBill>>(`/api/car/bill?chargeSerialNo=${encodeURIComponent(serial)}`)
      if (billRes.data) setBill(billRes.data)
    } catch (err) {
      toast(err instanceof Error ? err.message : '停止失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  const live = power ?? null
  return (
    <>
      <section className="card">
        <div className="row between">
          <div>
            <div className="small muted">车辆充电</div>
            <div style={{ fontSize: 20, fontWeight: 700 }}>{bill?.enddt ? '已结束' : '充电中'}</div>
          </div>
          <Badge kind={bill?.enddt ? 'warn' : 'ok'}>{bill?.enddt ? '订单完成' : '进行中'}</Badge>
        </div>
        <div className="divider" />
        <dl className="kv">
          <dt>订单号</dt>
          <dd className="ellipsis" style={{ maxWidth: 200 }}>{serial}</dd>
          <dt>枪号</dt>
          <dd>{session.portNo}</dd>
          <dt>充电时长</dt>
          <dd>{Math.floor(elapsed / 60)} 分 {elapsed % 60} 秒</dd>
          <dt>已用电量</dt>
          <dd>{yuan(Number(live?.eleconsum ?? bill?.eleconsum))} 度</dd>
          <dt>当前金额</dt>
          <dd className="mono">¥{fen(live ? Number(live.consumeAmount) / 100 : (bill?.consumeAmount ?? 0) / 100)}</dd>
          {live?.power ? (
            <>
              <dt>当前功率</dt>
              <dd>{yuan(Number(live.power))} kW</dd>
            </>
          ) : null}
        </dl>
      </section>

      {!bill?.enddt && (
        <button className="btn danger block" disabled={busy} onClick={stop}>
          {busy ? '停止中…' : '停止充电'}
        </button>
      )}
      {bill?.enddt && (
        <section className="card">
          <div className="card-title">结算</div>
          <dl className="kv">
            <dt>总金额</dt>
            <dd className="mono">¥{fen(bill.totalConsumeAmount / 100)}</dd>
            <dt>结束时间</dt>
            <dd>{formatDate(bill.enddt)}</dd>
            <dt>总电量</dt>
            <dd>{yuan(bill.eleconsum)} 度</dd>
          </dl>
          <button className="btn primary block" style={{ marginTop: 12 }} onClick={onDone}>
            完成
          </button>
        </section>
      )}
    </>
  )
}
