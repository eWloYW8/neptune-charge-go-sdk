import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, currentTerm, formatDate, money, rechargeWayLabel, yuan } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Field, Loading, Segmented } from '../components/ui'
import { useApi } from '../hooks'
import type { AreaInfo, CardPayLog, EcuserPayRow, PayLog, Result } from '../types'

type Tab = 'balance' | 'card' | 'ecuser'

export function Wallet() {
  const { snapshot, refreshSnapshot, toast } = useApp()
  const [tab, setTab] = useState<Tab>('balance')
  const [term, setTerm] = useState(currentTerm())
  const [amount, setAmount] = useState<number | null>(null)
  const [busy, setBusy] = useState(false)

  const area = useApi<Result<AreaInfo>>('/api/areas?type=1')
  const pays = useApi<Result<PayLog[]>>(`/api/paylog?term=${term}`)
  const cardPays = useApi<Result<CardPayLog[]>>(`/api/paylog/card?term=${term}`)
  const ecuserPays = useApi<Result<{ rows: EcuserPayRow[]; total: number }>>(`/api/paylog/ecuser?term=${term}`)

  const amounts = useMemo(() => {
    const a = area.data?.data
    if (!a) return []
    return [
      { value: a.recharge1, give: a.give1 },
      { value: a.recharge2, give: a.give2 },
      { value: a.recharge3, give: a.give3 },
      { value: a.recharge4, give: a.give4 },
      { value: a.recharge5, give: a.give5 },
    ].filter((x) => x.value > 0)
  }, [area.data])

  const recharge = async () => {
    if (!amount) {
      toast('请选择充值金额', 'error')
      return
    }
    setBusy(true)
    try {
      const give = amounts.find((a) => a.value === amount)?.give ?? 0
      const res = await api.post<{ success: boolean; msg: string; pay: unknown }>('/api/recharge', {
        totalFee: amount,
        givenFee: give,
      })
      if (!res.success) {
        toast(res.msg || '下单失败', 'error')
        return
      }
      toast('充值订单已创建；微信支付需在微信内置浏览器中完成', 'info')
      await refreshSnapshot()
      pays.reload()
    } catch (err) {
      toast(err instanceof Error ? err.message : '下单失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  const user = snapshot?.user

  return (
    <>
      <section className="card">
        <div className="row between">
          <div>
            <div className="small muted">可用余额</div>
            <div className="big mono">¥{money(user?.readyaccountmoney)}</div>
            <div className="small muted">赠送 ¥{money(user?.givenaccountmoney)}</div>
          </div>
          <div className="stack" style={{ alignItems: 'flex-end' }}>
            <Link className="btn sm" to="/wallet/refund">
              退款
            </Link>
            <Link className="btn sm" to="/wallet/cards">
              卡包
            </Link>
          </div>
        </div>
      </section>

      <section className="card">
        <div className="card-title">快捷充值</div>
        {area.loading && <Loading />}
        <div className="row" style={{ flexWrap: 'wrap' }}>
          {amounts.map((a) => (
            <button
              key={a.value}
              className={`btn ${amount === a.value ? 'primary' : ''}`}
              onClick={() => setAmount(a.value)}
            >
              ¥{a.value}
              {a.give > 0 && <span className="small"> 送 ¥{a.give}</span>}
            </button>
          ))}
        </div>
        <button className="btn primary block" style={{ marginTop: 12 }} disabled={busy || !amount} onClick={recharge}>
          {busy ? '下单中…' : amount ? `充值 ¥${amount}` : '选择金额'}
        </button>
        {area.data?.data?.refundOnOff === 1 && (
          <Link className="btn block" style={{ marginTop: 8 }} to="/wallet/refund">
            申请余额退款
          </Link>
        )}
      </section>

      <section className="card">
        <div className="row between" style={{ marginBottom: 12 }}>
          <Segmented
            value={tab}
            options={[
              { value: 'balance', label: '余额流水' },
              { value: 'card', label: '实体卡流水' },
              { value: 'ecuser', label: '电子卡流水' },
            ]}
            onChange={setTab}
          />
          <input className="input mono" style={{ width: 110 }} value={term} onChange={(e) => setTerm(e.target.value)} />
        </div>

        <div className="list">
          {tab === 'balance' && (
            <>
              {pays.loading && <Loading />}
              {!pays.loading && (pays.data?.data ?? []).length === 0 && <Empty>暂无流水</Empty>}
              {(pays.data?.data ?? []).map((p) => (
                <div key={p.orderid} className="list-item">
                  <div className="grow">
                    <div>{rechargeWayLabel(Number(p.body))}</div>
                    <div className="small muted">{formatDate(Number(p.gmtpayment))} · {p.tradeno?.slice(-8) || '--'}</div>
                  </div>
                  <div style={{ textAlign: 'right' }}>
                    <div className="mono">+¥{money(Number(p.totalfee))}</div>
                    {Number(p.givenfee) > 0 && <div className="small muted">含赠送 ¥{money(Number(p.givenfee))}</div>}
                  </div>
                </div>
              ))}
            </>
          )}
          {tab === 'card' && (
            <>
              {cardPays.loading && <Loading />}
              {!cardPays.loading && (cardPays.data?.data ?? []).length === 0 && <Empty>暂无流水</Empty>}
              {(cardPays.data?.data ?? []).map((p, i) => (
                <div key={`${p.orderNo}-${i}`} className="list-item">
                  <div className="grow">
                    <div>{p.cardNo || '实体卡'}</div>
                    <div className="small muted">{formatDate(Number(p.createDate))}</div>
                  </div>
                  <div className="mono">¥{money(Number(p.amount))}</div>
                </div>
              ))}
            </>
          )}
          {tab === 'ecuser' && (
            <>
              {ecuserPays.loading && <Loading />}
              {!ecuserPays.loading && (ecuserPays.data?.data?.rows ?? []).length === 0 && <Empty>暂无流水</Empty>}
              {(ecuserPays.data?.data?.rows ?? []).map((p, i) => (
                <div key={`${p.userId}-${i}`} className="list-item">
                  <div className="grow">
                    <div>电子卡 {p.userId}</div>
                    <div className="small muted">{formatDate(Number(p.createDate))}</div>
                  </div>
                  <div className="mono">¥{money(Number(p.amount))}</div>
                </div>
              ))}
            </>
          )}
        </div>
      </section>
    </>
  )
}

export function Refund() {
  const { refreshSnapshot, toast } = useApp()
  const info = useApi<Result<number>>('/api/refund')
  const [amount, setAmount] = useState('')
  const [busy, setBusy] = useState(false)
  const maxCents = info.data?.data ?? 0

  const submit = async () => {
    const cents = Math.round(Number(amount) * 100)
    if (!cents || cents <= 0) {
      toast('请输入有效金额', 'error')
      return
    }
    if (cents > maxCents) {
      toast('超过可退款金额', 'error')
      return
    }
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string; data: unknown }>('/api/refund', { amountCents: cents })
      if (!res.success) {
        // The platform reports code 4 when a phone number must be bound first.
        if (String(res.data) === '4') {
          toast('请先绑定手机号后再申请退款', 'error')
        } else {
          toast(res.msg || '退款失败', 'error')
        }
        return
      }
      toast('退款申请已提交')
      await refreshSnapshot()
      info.reload()
    } catch (err) {
      toast(err instanceof Error ? err.message : '退款失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <section className="card">
        <div className="small muted">可退款余额</div>
        <div className="big mono">¥{money(maxCents)}</div>
      </section>
      <section className="card">
        <Field label="退款金额（元）">
          <input className="input mono" value={amount} onChange={(e) => setAmount(e.target.value)} inputMode="decimal" />
        </Field>
        <button className="btn primary block" style={{ marginTop: 12 }} disabled={busy} onClick={submit}>
          {busy ? '提交中…' : '申请退款'}
        </button>
        <p className="small muted" style={{ marginTop: 10 }}>
          退款将按运营方规则原路退回。
        </p>
      </section>
    </>
  )
}

export { yuan }
