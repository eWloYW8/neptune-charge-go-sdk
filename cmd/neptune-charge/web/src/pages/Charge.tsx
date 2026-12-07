import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api, fen, money, yuan } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Field, Loading } from '../components/ui'
import { useApi } from '../hooks'
import type { CardView, ChargingOptions, DeviceInfo } from '../types'
import { PortGrid } from '../components/ui'
import { ScheduleReservation } from './Reservations'

interface ChecksResponse {
  success: boolean
  msg: string
  device: DeviceInfo
  options: ChargingOptions
  cards: CardView[]
  balance: number
  givenMoney: number
}

interface PortsResponse {
  success: boolean
  msg: string
  device: DeviceInfo
  ports: Parameters<typeof PortGrid>[0]['ports']
}

// waitForSession polls isChargeing until the given socket appears as an active
// session, mirroring the H5 beginCharge retry loop.
async function waitForSession(devAddress: string, port: string, timeoutMs = 90_000) {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    await new Promise((r) => window.setTimeout(r, 6000))
    try {
      const res = await api.get<{ sessions: { devaddress: string; devport: string; begindt: string; chargeSerialNo: string }[] }>(
        '/api/charging/status',
      )
      const hit = (res.sessions ?? []).find(
        (s) => s.devaddress === devAddress && s.devport === port,
      )
      if (hit) return hit
    } catch {
      // keep polling until the deadline
    }
  }
  return null
}

const MODE_LABEL: Record<string, string> = {
  hourlyRate: '按小时',
  dollarCharge: '按金额',
  meterage: '按电量',
  mergeMeterage: '计时计费',
  discount: '优惠充电',
}

export function Charge() {
  const [search] = useSearchParams()
  const navigate = useNavigate()
  const { toast, refreshSnapshot } = useApp()
  const devAddress = search.get('devAddress') ?? ''
  const initialPort = search.get('port') ?? ''

  const [port, setPort] = useState(initialPort)
  const [mode, setMode] = useState<string>('')
  const [amount, setAmount] = useState<number | null>(null)
  const [hours, setHours] = useState<number | null>(null)
  const [fullStop, setFullStop] = useState(false)
  const [payType, setPayType] = useState(1)
  const [cardId, setCardId] = useState('')
  const [safeOpen, setSafeOpen] = useState(0)
  const [busy, setBusy] = useState(false)
  const [showPorts, setShowPorts] = useState(false)
  const [showSchedule, setShowSchedule] = useState(false)

  const checks = useApi<ChecksResponse>(
    devAddress ? `/api/charging/checks?devAddress=${encodeURIComponent(devAddress)}` : null,
  )
  const ports = useApi<PortsResponse>(
    devAddress ? `/api/devices/ports?devAddress=${encodeURIComponent(devAddress)}` : null,
  )

  const device = checks.data?.device
  const options = checks.data?.options
  const cards = checks.data?.cards ?? []

  useEffect(() => {
    if (!options) return
    if (!mode && options.Modes && options.Modes.length > 0) setMode(options.Modes[0])
  }, [options, mode])

  useEffect(() => {
    if (!options) return
    if (mode === 'dollarCharge' || mode === 'meterage' || mode === 'mergeMeterage') {
      if (amount === null && options.Amounts && options.Amounts.length > 0) setAmount(options.Amounts[0])
    }
    if (mode === 'hourlyRate' || mode === 'mergeMeterage') {
      if (hours === null && options.Hours && options.Hours.length > 0) setHours(options.Hours[0])
    }
  }, [options, mode, amount, hours])

  useEffect(() => {
    if (!device) return
    if (device.ecuserPay === 1 && payType === 1) {
      // keep wallet as default
    }
  }, [device, payType])

  // payable is the amount shown as charged money; minutes-based modes price
  // the session by the selected preset, not by a fixed yuan amount.
  const payable = useMemo(() => {
    if (!device) return 0
    if (fullStop) return 5
    if (mode === 'dollarCharge') return amount ?? 0
    if (mode === 'meterage' || mode === 'mergeMeterage') {
      if (amount) return amount
      return 7
    }
    if (mode === 'hourlyRate') {
      // Time presets are billed per configured minute rate; the preset itself
      // is the cap, so show the selected duration instead of a fixed amount.
      return 0
    }
    if (mode === 'discount') return 10
    return 0
  }, [device, mode, amount, hours, fullStop])

  const estimateLabel = useMemo(() => {
    if (fullStop) return `¥${fen(payable)} 起扣`
    if (mode === 'hourlyRate' && hours) return `${hours} 小时`
    if (mode === 'discount') return `¥${fen(payable)}`
    return `¥${fen(payable)}`
  }, [mode, hours, payable, fullStop])

  const start = async () => {
    if (!device || !port) return
    if (payType === 3) {
      toast('微信支付需在微信内置浏览器中打开本应用完成', 'error')
      return
    }
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string; handle: string }>('/api/charging/start', {
        devAddress: device.devaddress,
        port,
        mode,
        money: amount ?? 0,
        hours: hours ?? 0,
        fullStop,
        payType,
        cardUserId: payType === 2 ? cardId : '',
        safeOpen,
        safeCharge: device.safeCharge,
      })
      if (!res.success) {
        toast(res.msg || '启动失败', 'error')
        return
      }
      toast('启动指令已下发，正在等待充电桩响应…')
      // Poll the active sessions until the device reports the real order so the
      // detail page uses the server-issued begindt rather than a local guess.
      const started = await waitForSession(device.devaddress, port)
      await refreshSnapshot()
      if (started) {
        navigate(
          `/charging/${encodeURIComponent(started.begindt)}?devAddress=${encodeURIComponent(started.devaddress)}&port=${started.devport}`,
        )
      } else {
        toast('充电桩响应超时，请在首页查看订单状态', 'error')
        navigate('/')
      }
    } catch (err) {
      toast(err instanceof Error ? err.message : '启动失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  if (!devAddress) {
    return <Empty>缺少设备地址</Empty>
  }

  if (checks.loading) return <Loading />

  if (checks.error) {
    return <div className="card" style={{ color: 'var(--danger)' }}>{checks.error}</div>
  }

  if (!device || !options) return <Empty>设备信息不可用</Empty>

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
        <div className="row between">
          <span className="muted">已选插口</span>
          <button className="btn sm soft" onClick={() => setShowPorts(true)}>
            {port || '选择插口'} ▾
          </button>
        </div>
        {showPorts && ports.data && (
          <div style={{ marginTop: 12 }}>
            <PortGrid ports={ports.data.ports} selected={port} onSelect={(p) => {
              setPort(p)
              setShowPorts(false)
            }} />
          </div>
        )}
      </section>

      <section className="card">
        <div className="card-title">充电方式</div>
        <div className="seg" style={{ flexWrap: 'wrap' }}>
          {options.Modes?.map((m) => (
            <button key={m} type="button" className={mode === m ? 'active' : ''} onClick={() => setMode(m)}>
              {MODE_LABEL[m] ?? m}
            </button>
          ))}
        </div>

        {(mode === 'dollarCharge' || mode === 'meterage' || mode === 'mergeMeterage') &&
          options.Amounts &&
          options.Amounts.length > 0 && (
            <div className="stack" style={{ marginTop: 12 }}>
              <div className="small muted">选择金额</div>
              <div className="row" style={{ flexWrap: 'wrap' }}>
                {options.Amounts.map((a) => (
                  <button
                    key={a}
                    type="button"
                    className={`btn sm ${amount === a ? 'primary' : ''}`}
                    onClick={() => {
                      setAmount(a)
                      setFullStop(false)
                    }}
                  >
                    ¥{a}
                  </button>
                ))}
                {options.FullStop && (
                  <button
                    type="button"
                    className={`btn sm ${fullStop ? 'primary' : ''}`}
                    onClick={() => setFullStop(true)}
                  >
                    充满自停
                  </button>
                )}
              </div>
            </div>
          )}

        {(mode === 'hourlyRate' || mode === 'mergeMeterage') && options.Hours && options.Hours.length > 0 && (
          <div className="stack" style={{ marginTop: 12 }}>
            <div className="small muted">选择时长</div>
            <div className="row" style={{ flexWrap: 'wrap' }}>
              {options.Hours.map((h) => (
                <button
                  key={h}
                  type="button"
                  className={`btn sm ${hours === h && !fullStop ? 'primary' : ''}`}
                  onClick={() => {
                    setHours(h)
                    setFullStop(false)
                  }}
                >
                  {h} 小时
                </button>
              ))}
              {options.FullStop && (
                <button type="button" className={`btn sm ${fullStop ? 'primary' : ''}`} onClick={() => setFullStop(true)}>
                  充满自停
                </button>
              )}
            </div>
          </div>
        )}

        {mode === 'hourlyRate' || mode === 'meterage' || mode === 'mergeMeterage' ? (
          <div className="small muted" style={{ marginTop: 12 }}>
            计费：电费 {yuan(device.eCharge / 100)} 元/度 · 服务费 {yuan(device.serviceCharge / 100)} 元/度
            {device.workTime ? ` · 营业时间 ${device.workTime}` : ''}
          </div>
        ) : null}
      </section>

      <section className="card">
        <div className="card-title">支付方式</div>
        <div className="seg">
          <button type="button" className={payType === 1 ? 'active' : ''} onClick={() => setPayType(1)}>
            余额 ¥{money(checks.data?.balance)}
          </button>
          {device.ecuserPay === 1 && cards.length > 0 && (
            <button type="button" className={payType === 2 ? 'active' : ''} onClick={() => setPayType(2)}>
              电子卡
            </button>
          )}
          {device.wxPay === 1 && (
            <button type="button" className={payType === 3 ? 'active' : ''} onClick={() => setPayType(3)}>
              微信支付
            </button>
          )}
        </div>
        {payType === 2 && cards.length > 0 && (
          <Field label="选择电子卡">
            <select className="input" value={cardId} onChange={(e) => setCardId(e.target.value)}>
              {cards.map((c) => (
                <option key={c.userId} value={c.userId}>
                  {c.carNo || c.userId} · ¥{c.balanceYuan.toFixed(2)}
                </option>
              ))}
            </select>
          </Field>
        )}
        {device.safeOpen > 0 && (
          <label className="row" style={{ marginTop: 12, gap: 8 }}>
            <input
              type="checkbox"
              checked={safeOpen === 1}
              onChange={(e) => setSafeOpen(e.target.checked ? 1 : 0)}
            />
            <span className="small">安心充电（充满自动结束，多扣 {yuan(device.safeCharge / 100)} 元）</span>
          </label>
        )}
      </section>

      <section className="card">
        <div className="row between">
          <span className="muted">预计扣款</span>
          <span className="big mono">{estimateLabel}</span>
        </div>
      </section>

      <button
        className={`btn ${payType === 3 ? '' : 'primary'} block`}
        disabled={busy || !port || payable <= 0}
        onClick={start}
      >
        {busy ? '启动中…' : payType === 3 ? '微信支付并启动' : '开始充电'}
      </button>
      <button
        className="btn block"
        disabled={!port || payable <= 0}
        onClick={() => setShowSchedule(true)}
      >
        预约充电
      </button>

      <p className="small muted" style={{ textAlign: 'center' }}>
        当前页面仅支持余额与电子卡支付；微信支付需在微信内完成。
      </p>

      {showSchedule && device && (
        <ScheduleReservation
          devAddress={device.devaddress}
          port={port}
          mode={mode}
          money={amount ?? 0}
          hours={hours ?? 0}
          fullStop={fullStop}
          payType={payType}
          cardUserId={payType === 2 ? cardId : ''}
          safeOpen={safeOpen}
          onClose={() => setShowSchedule(false)}
        />
      )}
    </>
  )
}
