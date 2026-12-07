import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import {
  api,
  carEndReason,
  durationText,
  endReason,
  formatBegin,
  formatDate,
  mealTypeLabel,
  money,
  payTypeLabel,
  yuan,
} from '../api'
import { useApp } from '../state'
import { Badge, Empty, Field, LineChart, Loading, Modal } from '../components/ui'
import { useApi } from '../hooks'
import type { BillInfo, ChargeLog, DeviceInfo, PowerLogResponse } from '../types'

interface OrderDetailResponse {
  device: DeviceInfo | null
  bill: BillInfo | ChargeLog | null
  isCabinet: boolean
}

interface OrderContext {
  devAddress: string
  port: string
  beginDate: string
  dealMark: string
  snapshot: ChargeLog | null
}

// OrderDetail renders one completed or running order with the same cost
// breakdown the H5 order screen shows.
export function OrderDetail() {
  const { beginDate } = useParams<{ beginDate: string }>()
  const [search] = useSearchParams()
  const navigate = useNavigate()
  const { toast, refreshSnapshot } = useApp()

  const ctx: OrderContext = {
    devAddress: search.get('devAddress') ?? '',
    port: search.get('port') ?? '',
    beginDate: beginDate ?? '',
    dealMark: search.get('dealMark') ?? '0',
    snapshot: parseSnapshot(search.get('order')),
  }

  const [startedAt] = useState(() => Date.now())
  const [showPassword, setShowPassword] = useState(false)
  const [password, setPassword] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const session = useApi<OrderDetailResponse>(
    ctx.devAddress && ctx.port && ctx.beginDate
      ? `/api/charging/session?devAddress=${encodeURIComponent(ctx.devAddress)}&port=${encodeURIComponent(ctx.port)}&beginDate=${encodeURIComponent(ctx.beginDate)}`
      : null,
  )
  const power = useApi<PowerLogResponse>(
    ctx.devAddress && ctx.port && ctx.beginDate
      ? `/api/charging/power?devAddress=${encodeURIComponent(ctx.devAddress)}&port=${encodeURIComponent(ctx.port)}&beginDate=${encodeURIComponent(ctx.beginDate)}&dealMark=${ctx.dealMark}`
      : null,
  )

  const order = useMemo<ChargeLog | null>(() => {
    const fromSnapshot = ctx.snapshot
    const fromSession = (session.data?.bill as ChargeLog | undefined) ?? null
    if (!fromSession && !fromSnapshot) return null
    return { ...(fromSnapshot ?? {}), ...(fromSession ?? {}) } as ChargeLog
  }, [ctx.snapshot, session.data])

  useEffect(() => {
    if (order && !order.enddt) {
      const t = window.setInterval(() => {
        session.reload()
        power.reload()
      }, 15_000)
      return () => window.clearInterval(t)
    }
    return undefined
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [order?.enddt])

  const running = Boolean(order && !order.enddt)
  const isCabinet = Boolean(
    session.data?.isCabinet || order?.storageFee || order?.storageTime || order?.doorOpenTime,
  )

  const stop = async () => {
    if (!order) return
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/charging/stop', {
        devAddress: ctx.devAddress,
        port: ctx.port,
        isCabinet,
      })
      toast(res.success ? '已发送停止指令' : res.msg || '停止失败', res.success ? 'success' : 'error')
      if (res.success) {
        await refreshSnapshot()
        session.reload()
      }
    } catch (err) {
      toast(err instanceof Error ? err.message : '停止失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  const openDoor = async () => {
    try {
      const res = await api.get<{ success: boolean; msg: string; data: string }>(
        `/api/charging/door?devAddress=${encodeURIComponent(ctx.devAddress)}&port=${encodeURIComponent(ctx.port)}&beginDate=${encodeURIComponent(ctx.beginDate)}`,
      )
      if (!res.success) {
        toast(res.msg || '获取开门密码失败', 'error')
        return
      }
      setPassword(res.data)
      setShowPassword(true)
    } catch (err) {
      toast(err instanceof Error ? err.message : '获取开门密码失败', 'error')
    }
  }

  const again = async () => {
    const active = await api.get<{ sessions: unknown[] }>('/api/charging/status')
    if ((active.sessions ?? []).length > 0) {
      toast('当前有正在充电中订单，无法再开一单', 'error')
      return
    }
    navigate(`/charge?devAddress=${encodeURIComponent(ctx.devAddress)}&port=${ctx.port}`)
  }

  if (!ctx.devAddress || !ctx.port || !ctx.beginDate) {
    return <Empty>缺少订单参数</Empty>
  }

  if (session.loading) return <Loading />

  if (!order) {
    return (
      <>
        <Empty>未找到该订单</Empty>
        <Link className="btn block" to="/orders">
          返回订单列表
        </Link>
      </>
    )
  }

  const duration = running ? Math.floor((Date.now() - startedAt) / 1000) + (Number(order.chargetime) || 0) : Number(order.chargetime) || 0
  const priceTable = priceRows(order)

  return (
    <>
      <section className="card">
        <div className="row between">
          <div>
            <div className="small muted">{mealTypeLabel(Number(order.mealType), Number(order.eCharge))}</div>
            <div style={{ fontSize: 26, fontWeight: 700 }} className="mono">
              ¥{money(Number(order.consumemoney))}
            </div>
          </div>
          <Badge kind={running ? 'ok' : 'warn'}>{running ? '充电中' : '已结束'}</Badge>
        </div>
        <div className="divider" />
        <dl className="kv">
          <dt>设备</dt>
          <dd>{session.data?.device?.devname || `设备 ${order.devaddress ?? ctx.devAddress}`}</dd>
          <dt>设备地址</dt>
          <dd className="mono">{order.devaddress ?? ctx.devAddress}</dd>
          <dt>插口</dt>
          <dd className="mono">{order.devport ?? ctx.port}</dd>
          <dt>开始时间</dt>
          <dd>{formatBegin(String(order.begindt ?? ctx.beginDate))}</dd>
          {!running && order.enddt ? (
            <>
              <dt>结束时间</dt>
              <dd>{formatDate(Number(order.enddt))}</dd>
            </>
          ) : null}
          <dt>充电时长</dt>
          <dd>{durationText(duration)}</dd>
          <dt>支付方式</dt>
          <dd>{payTypeLabel(Number(order.payType))}</dd>
          {running ? null : (
            <>
              <dt>结束原因</dt>
              <dd>{(order.chargeSerialNo ? carEndReason : endReason)(Number(order.endtype))}</dd>
            </>
          )}
        </dl>
      </section>

      <section className="card">
        <div className="card-title">费用明细</div>
        <dl className="kv">
          {Number(order.yfMoney) > Number(order.consumemoney) && (
            <>
              <dt>原价</dt>
              <dd className="mono" style={{ textDecoration: 'line-through', color: 'var(--muted)' }}>
                ¥{money(Number(order.yfMoney))}
              </dd>
              <dt>优惠</dt>
              <dd className="mono" style={{ color: 'var(--brand-dark)' }}>
                -¥{money(Number(order.yfMoney) - Number(order.consumemoney))}
              </dd>
            </>
          )}
          <dt>用电量</dt>
          <dd>{yuan(Number(order.eleconsum) / 100)} 度</dd>
          <dt>电费</dt>
          <dd className="mono">¥{yuan(Number(order.eChargeEfee) / 1000)}</dd>
          <dt>服务费</dt>
          <dd className="mono">¥{yuan(Number(order.serviceChargeEfee) / 1000)}</dd>
          {Number(order.storageFee) > 0 && (
            <>
              <dt>保管费</dt>
              <dd className="mono">¥{money(Number(order.storageFee))}</dd>
            </>
          )}
          <dt>扣款前余额</dt>
          <dd className="mono">¥{money(Number(order.beforemoney))}</dd>
          <dt>扣款后余额</dt>
          <dd className="mono">¥{money(Number(order.aftermoney))}</dd>
          {Number(order.givenmoney) > 0 && (
            <>
              <dt>赠送金额</dt>
              <dd className="mono">¥{money(Number(order.givenmoney))}</dd>
            </>
          )}
        </dl>
        {priceTable.length > 0 && (
          <>
            <div className="divider" />
            <div className="small muted">计费标准</div>
            <div className="stack small" style={{ marginTop: 6 }}>
              {priceTable.map((row) => (
                <div key={row.label} className="row between">
                  <span className="muted">{row.label}</span>
                  <span className="mono">{row.value}</span>
                </div>
              ))}
            </div>
          </>
        )}
      </section>

      {isCabinet && (
        <section className="card">
          <div className="card-title">柜门信息</div>
          <dl className="kv">
            <dt>开门方式</dt>
            <dd>{openWayLabel(order.doorWay)}</dd>
            {Number(order.doorOpenTime) > 0 && (
              <>
                <dt>开门时间</dt>
                <dd>{formatDate(Number(order.doorOpenTime))}</dd>
              </>
            )}
            {Number(order.storageTime) > 0 && (
              <>
                <dt>保管时长</dt>
                <dd>{durationText(Number(order.storageTime))}</dd>
              </>
            )}
          </dl>
          <button className="btn block" style={{ marginTop: 12 }} onClick={openDoor}>
            查看开门密码
          </button>
        </section>
      )}

      <section className="card">
        <div className="card-title">充电曲线</div>
        {power.loading && <Loading />}
        {!power.loading && (!power.data || power.data.power.length === 0) && <Empty>暂无曲线数据</Empty>}
        {power.data && power.data.power.length > 0 && (
          <div className="stack">
            <div>
              <div className="small muted">功率 (W)</div>
              <LineChart points={power.data.power} color="#0f9d58" unit="W" />
            </div>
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
        {running ? (
          <button className="btn danger block" disabled={busy} onClick={stop}>
            {busy ? '停止中…' : '停止充电'}
          </button>
        ) : (
          <button className="btn primary block" onClick={again}>
            再次充电
          </button>
        )}
        <Link className="btn block" to="/orders">
          返回订单
        </Link>
      </div>
      <div className="grid grid-2">
        <button
          className="btn block"
          onClick={async () => {
            try {
              const res = await api.get<{ success: boolean; msg: string; data: string }>(
                `/api/devices/service-tel?devAddress=${encodeURIComponent(ctx.devAddress)}`,
              )
              if (res.success && res.data) toast(`客服电话 ${res.data}`)
              else toast(res.msg || '暂无客服电话', 'error')
            } catch {
              toast('获取客服电话失败', 'error')
            }
          }}
        >
          联系客服
        </button>
        <Link className="btn block" to={`/faults?devAddress=${encodeURIComponent(ctx.devAddress)}`}>
          问题反馈
        </Link>
      </div>

      {showPassword && (
        <Modal title="开门密码" onClose={() => setShowPassword(false)}>
          <div className="big mono" style={{ textAlign: 'center', letterSpacing: 4 }}>
            {password || '--'}
          </div>
          <p className="small muted" style={{ textAlign: 'center' }}>
            请输入该密码打开柜门取回物品。
          </p>
        </Modal>
      )}
    </>
  )
}

function parseSnapshot(raw: string | null): ChargeLog | null {
  if (!raw) return null
  try {
    return JSON.parse(decodeURIComponent(raw)) as ChargeLog
  } catch {
    return null
  }
}

function openWayLabel(way: unknown): string {
  const n = Number(way)
  switch (n) {
    case 1:
      return '扫码开门'
    case 2:
      return '密码开门'
    case 3:
      return '蓝牙开门'
    case 4:
      return '远程开门'
    case 30:
      return '按键开门'
    case 31:
      return '刷卡开门'
    case 32:
      return '指纹开门'
    case 33:
      return '人脸开门'
    default:
      return '未记录'
  }
}

// priceRows reproduces the order screen's per-unit breakdown: electricity and
// service prices are expressed per kWh with the mill rates converted back.
function priceRows(order: ChargeLog): { label: string; value: string }[] {
  const rows: { label: string; value: string }[] = []
  const eCharge = Number(order.eCharge) || 0
  const eChargeL = Number(order.eCharge_l) || 0
  const service = Number(order.serviceCharge) || 0
  const serviceL = Number(order.serviceCharge_l) || 0
  if (eCharge > 0) {
    const per = eChargeL > 0 ? eCharge / 100 + eChargeL / 10000 : eCharge / 100
    rows.push({ label: '电费单价', value: `¥${per.toFixed(4)} / 度` })
  }
  if (service > 0) {
    const per = serviceL > 0 ? service / 100 + serviceL / 10000 : service / 100
    rows.push({ label: '服务费单价', value: `¥${per.toFixed(4)} / 度` })
  }
  if (Number(order.minConSume) > 0) {
    rows.push({ label: '起步价', value: `¥${money(Number(order.minConSume))}` })
  }
  if (Number(order.timeunit) > 0) {
    rows.push({ label: '计费周期', value: `${order.timeunit} 分钟` })
  }
  if (Number(order.ycTime) > 0) {
    rows.push({ label: '预扣时长', value: `${order.ycTime} 分钟` })
  }
  if (Number(order.safeCharge) > 0) {
    rows.push({ label: '安心充电', value: `¥${money(Number(order.safeCharge))}` })
  }
  if (Number(order.storagerate) > 0) {
    rows.push({ label: '保管费率', value: `¥${money(Number(order.storagerate))} / 次` })
  }
  return rows
}
