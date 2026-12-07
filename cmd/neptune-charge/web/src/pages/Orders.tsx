import { useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { currentTerm, durationText, endReason, formatBegin, mealTypeLabel, money, payTypeLabel } from '../api'
import { Empty, Loading, Segmented } from '../components/ui'
import { useApi } from '../hooks'
import type { ChargeLog } from '../types'

type Filter = 'all' | 'ebike' | 'car' | 'cabinet'

const FILTERS: { value: Filter; label: string }[] = [
  { value: 'all', label: '全部' },
  { value: 'ebike', label: '电瓶车' },
  { value: 'car', label: '汽车' },
  { value: 'cabinet', label: '柜机' },
]

export function Orders() {
  const [search, setSearch] = useSearchParams()
  const kind = search.get('kind') ?? 'wallet'
  const term = search.get('term') ?? currentTerm()
  const [filter, setFilter] = useState<Filter>('all')

  const res = useApi<{ term: string; orders: ChargeLog[] }>(`/api/orders?kind=${kind}&term=${term}`)

  const orders = useMemo(() => {
    const list = res.data?.orders ?? []
    return list.filter((o) => {
      switch (filter) {
        case 'car':
          return Boolean(o.chargeSerialNo)
        case 'cabinet':
          return o.storageState > 0
        case 'ebike':
          return !o.chargeSerialNo && !o.storageState
        default:
          return true
      }
    })
  }, [res.data, filter])

  const total = useMemo(
    () => orders.reduce((sum, o) => sum + (o.storageFee ? o.consumemoney + o.storageFee : o.consumemoney), 0),
    [orders],
  )

  const months = useMemo(() => {
    const now = new Date()
    const list: string[] = []
    for (let i = 0; i < 12; i += 1) {
      const d = new Date(now.getFullYear(), now.getMonth() - i, 1)
      list.push(`${d.getFullYear()}${String(d.getMonth() + 1).padStart(2, '0')}`)
    }
    return list
  }, [])

  return (
    <>
      <section className="card">
        <div className="row between">
          <div className="seg">
            <button
              type="button"
              className={kind === 'wallet' ? 'active' : ''}
              onClick={() => setSearch({ kind: 'wallet', term })}
            >
              余额充电
            </button>
            <button
              type="button"
              className={kind === 'card' ? 'active' : ''}
              onClick={() => setSearch({ kind: 'card', term })}
            >
              实体卡
            </button>
          </div>
          <select
            className="input"
            style={{ width: 'auto' }}
            value={term}
            onChange={(e) => setSearch({ kind, term: e.target.value })}
          >
            {months.map((m) => (
              <option key={m} value={m}>
                {m.slice(0, 4)} 年 {m.slice(4)} 月
              </option>
            ))}
          </select>
        </div>
        <div style={{ marginTop: 12 }}>
          <Segmented value={filter} options={FILTERS} onChange={setFilter} />
        </div>
        <div className="divider" />
        <div className="row between">
          <span className="muted">本月合计</span>
          <span className="mono" style={{ fontWeight: 700 }}>
            ¥{money(total)}
          </span>
        </div>
      </section>

      <section className="card">
        <div className="list">
          {res.loading && <Loading />}
          {!res.loading && orders.length === 0 && <Empty>暂无订单</Empty>}
          {orders.map((o) => (
            <Link
              key={`${o.devaddress}-${o.devport}-${o.begindt}`}
              className="list-item"
              to={`/orders/${encodeURIComponent(o.begindt)}?devAddress=${o.devaddress}&port=${o.devport}&dealMark=${o.dealmark}`}
            >
              <div className="grow">
                <div className="row between">
                  <span style={{ fontWeight: 600 }}>{o.name || `设备 ${o.devaddress}`}</span>
                  <span className="mono">¥{money(o.consumemoney)}</span>
                </div>
                <div className="small muted">
                  {formatBegin(String(o.begindt))} · {durationText(o.chargetime)} · {payTypeLabel(o.payType)}
                </div>
                <div className="small muted">{mealTypeLabel(o.mealType, o.eCharge)}</div>
              </div>
            </Link>
          ))}
        </div>
      </section>
    </>
  )
}

export function OrderDetail() {
  const [search] = useSearchParams()
  const devAddress = search.get('devAddress') ?? ''
  const port = search.get('port') ?? ''
  const [beginDate] = window.location.pathname.split('/').slice(-1)

  const power = useApi<{ power: { t: number; v: number }[] }>(
    `/api/charging/power?devAddress=${encodeURIComponent(devAddress)}&port=${encodeURIComponent(port)}&beginDate=${encodeURIComponent(beginDate)}&dealMark=${search.get('dealMark') ?? 0}`,
  )

  return (
    <>
      <section className="card">
        <dl className="kv">
          <dt>设备</dt>
          <dd>{devAddress}</dd>
          <dt>插口</dt>
          <dd>{port}</dd>
          <dt>开始时间</dt>
          <dd>{formatBegin(beginDate)}</dd>
        </dl>
      </section>
      <section className="card">
        <div className="card-title">功率曲线</div>
        {power.loading && <Loading />}
        {!power.loading && (!power.data || power.data.power.length === 0) && <Empty>暂无曲线数据</Empty>}
      </section>
    </>
  )
}

export { endReason }
