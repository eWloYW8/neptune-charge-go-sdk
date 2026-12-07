import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api, cardKindLabel, formatDate, money } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Field, Loading, Modal } from '../components/ui'
import { useApi } from '../hooks'
import type { CardView, PhysicalCardInfo, Result } from '../types'

export function Cards() {
  const [search] = useSearchParams()
  const navigate = useNavigate()
  const { toast, refreshSnapshot } = useApp()
  const devAddress = search.get('devAddress') ?? ''
  const [tab, setTab] = useState<'mine' | 'buy'>('mine')
  const [buying, setBuying] = useState<CardView | null>(null)
  const [busy, setBusy] = useState(false)

  const mine = useApi<{ success: boolean; msg: string; cards: CardView[] }>(`/api/cards?carState=1`)
  const buyList = useApi<{ success: boolean; msg: string; cards: CardView[] }>(
    devAddress ? `/api/cards/buy?devAddress=${encodeURIComponent(devAddress)}` : null,
  )

  useEffect(() => {
    if (tab === 'buy') buyList.reload()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tab])

  const purchase = async () => {
    if (!buying || !devAddress) return
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/recharge/ecuser', {
        devAddress,
        userId: buying.kind === 6 ? buying.userId : '',
        type: 1,
      })
      if (!res.success) {
        toast(res.msg || '购买失败', 'error')
        return
      }
      toast('已创建电子卡订单，请在微信内支付')
      await refreshSnapshot()
      mine.reload()
      setBuying(null)
    } catch (err) {
      toast(err instanceof Error ? err.message : '购买失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  const renew = async (card: CardView) => {
    if (!devAddress) {
      toast('续费需要从设备页面进入', 'error')
      return
    }
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/recharge/ecuser', {
        devAddress,
        userId: card.userId,
        type: 2,
      })
      if (!res.success) {
        toast(res.msg || '续费失败', 'error')
        return
      }
      toast('已创建续费订单，请在微信内支付')
    } catch (err) {
      toast(err instanceof Error ? err.message : '续费失败', 'error')
    }
  }

  return (
    <>
      <section className="card">
        <div className="seg">
          <button className={tab === 'mine' ? 'active' : ''} type="button" onClick={() => setTab('mine')}>
            我的卡包
          </button>
          <button className={tab === 'buy' ? 'active' : ''} type="button" onClick={() => setTab('buy')}>
            购卡
          </button>
        </div>
      </section>

      {tab === 'mine' && (
        <section className="card">
          {mine.loading && <Loading />}
          {!mine.loading && (mine.data?.cards ?? []).length === 0 && <Empty>暂无电子卡</Empty>}
          <div className="stack">
            {(mine.data?.cards ?? []).map((c) => (
              <div key={c.userId} className="card tight">
                <div className="row between">
                  <div>
                    <div style={{ fontWeight: 600 }}>
                      {cardKindLabel(c.kind)} · {c.carNo || c.userId}
                    </div>
                    <div className="small muted">
                      {c.serialNumber} 号卡 · 余额 ¥{c.balanceYuan.toFixed(2)}
                      {c.discount && c.discount !== 100 ? ` · ${c.discount / 10} 折` : ''}
                    </div>
                  </div>
                  <div className="stack" style={{ alignItems: 'flex-end' }}>
                    {c.isCharging && <Badge kind="ok">使用中</Badge>}
                    <button className="btn sm" onClick={() => renew(c)}>
                      续费
                    </button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </section>
      )}

      {tab === 'buy' && (
        <section className="card">
          {!devAddress && <Empty>请从充电设备页面进入购卡</Empty>}
          {devAddress && buyList.loading && <Loading />}
          {devAddress && !buyList.loading && (buyList.data?.cards ?? []).length === 0 && <Empty>该设备暂无在售卡</Empty>}
          <div className="stack">
            {(buyList.data?.cards ?? []).map((c) => (
              <button key={c.userId} className="card tight" style={{ textAlign: 'left' }} onClick={() => setBuying(c)}>
                <div className="row between">
                  <div>
                    <div style={{ fontWeight: 600 }}>
                      {cardKindLabel(c.kind)} {c.carNo || ''}
                    </div>
                    <div className="small muted">
                      {c.kind === 6 ? `${c.carFee} 个月` : `面值 ¥${c.balanceYuan.toFixed(2)}`}
                    </div>
                  </div>
                  <div className="mono" style={{ fontWeight: 700 }}>
                    ¥{c.priceYuan.toFixed(2)}
                  </div>
                </div>
              </button>
            ))}
          </div>
        </section>
      )}

      <PhysicalCardCard />
      <CZJReader />

      {buying && (
        <Modal
          title="确认购买"
          onClose={() => setBuying(null)}
          footer={
            <div className="row">
              <button className="btn block" onClick={() => setBuying(null)}>
                取消
              </button>
              <button className="btn primary block" disabled={busy} onClick={purchase}>
                {busy ? '下单中…' : '确认'}
              </button>
            </div>
          }
        >
          <div className="row between">
            <span>{cardKindLabel(buying.kind)}</span>
            <span className="mono">¥{buying.priceYuan.toFixed(2)}</span>
          </div>
        </Modal>
      )}
    </>
  )
}

function PhysicalCardCard() {
  const { toast } = useApp()
  const [cardNo, setCardNo] = useState('')
  const info = useApi<Result<PhysicalCardInfo>>('/api/cards/physical')
  const [showBind, setShowBind] = useState(false)
  const [bindNo, setBindNo] = useState('')
  const navigate = useNavigate()

  useEffect(() => {
    if (info.error) setShowBind(true)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [info.error])

  const bind = async () => {
    if (!bindNo.trim()) return
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/cards/physical/bind', { cardNo: bindNo.trim() })
      if (!res.success) {
        toast(res.msg || '绑定失败', 'error')
        return
      }
      toast('绑定成功')
      setShowBind(false)
      info.reload()
    } catch (err) {
      toast(err instanceof Error ? err.message : '绑定失败', 'error')
    }
  }

  const unbind = async () => {
    if (!info.data?.data) return
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/cards/physical/unbind', {
        cardNo: info.data.data.cardNo || info.data.data.carNo,
      })
      if (!res.success) {
        toast(res.msg || '解绑失败', 'error')
        return
      }
      toast('已解绑')
      info.reload()
    } catch (err) {
      toast(err instanceof Error ? err.message : '解绑失败', 'error')
    }
  }

  return (
    <section className="card">
      <div className="card-title">实体 IC 卡</div>
      {info.loading && <Loading />}
      {!info.loading && !info.error && info.data && (
        <>
          <div className="row between">
            <div>
              <div style={{ fontWeight: 600 }}>卡号 {info.data.data.carNo || info.data.data.cardNo}</div>
              <div className="small muted">余额 ¥{money(Number(info.data.data.balance))}</div>
            </div>
            <button className="btn sm danger" onClick={unbind}>
              解绑
            </button>
          </div>
        </>
      )}
      {!info.loading && info.error && !showBind && <Empty>{info.error}</Empty>}
      {(showBind || info.error) && (
        <div className="stack" style={{ marginTop: 10 }}>
          <Field label="绑定实体卡卡号">
            <input className="input mono" value={bindNo} onChange={(e) => setBindNo(e.target.value)} />
          </Field>
          <div className="row">
            <button className="btn primary block" onClick={bind}>
              绑定
            </button>
            <button className="btn block" onClick={() => navigate('/wallet')}>
              返回钱包
            </button>
          </div>
        </div>
      )}
      {info.data && (
        <button
          className="btn block"
          style={{ marginTop: 10 }}
          onClick={() => navigate(`/wallet/cards/recharge?cardNo=${encodeURIComponent(info.data?.data?.carNo ?? cardNo)}`)}
        >
          实体卡充值
        </button>
      )}
    </section>
  )
}

export function CZJReader() {
  const { toast } = useApp()
  const [address, setAddress] = useState('')
  const [result, setResult] = useState<{ success: boolean; msg: string; cardNo: string; balance: number; decoded: boolean; raw: string } | null>(null)
  const [busy, setBusy] = useState(false)

  const read = async () => {
    if (!address.trim()) return
    setBusy(true)
    try {
      const res = await api.get<typeof result>(`/api/devices/card-czj?devAddress=${encodeURIComponent(address.trim())}`)
      setResult(res)
      if (!res?.success) toast(res?.msg || '读卡失败', 'error')
    } catch (err) {
      toast(err instanceof Error ? err.message : '读卡失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="card">
      <div className="card-title">充值机读卡</div>
      <div className="row">
        <input className="input mono" value={address} onChange={(e) => setAddress(e.target.value)} placeholder="充值机设备号" />
        <button className="btn primary" disabled={busy} onClick={read}>
          {busy ? '读卡中' : '读卡'}
        </button>
      </div>
      {result && (
        <dl className="kv" style={{ marginTop: 12 }}>
          <dt>卡号</dt>
          <dd className="mono">{result.decoded ? result.cardNo : result.raw || '--'}</dd>
          {result.decoded && (
            <>
              <dt>余额</dt>
              <dd className="mono">¥{money(result.balance)}</dd>
            </>
          )}
        </dl>
      )}
    </section>
  )
}

export function CardRecharge() {
  const [search] = useSearchParams()
  const cardNo = search.get('cardNo') ?? ''
  const area = useApi<Result<{ recharge1: number; recharge2: number; recharge3: number; recharge4: number; recharge5: number; give1: number; give2: number; give3: number; give4: number; give5: number }>>('/api/areas?type=2')
  const { toast } = useApp()
  const [amount, setAmount] = useState<number | null>(null)
  const [busy, setBusy] = useState(false)

  const options = area.data?.data
  const amounts = options
    ? [
        { value: options.recharge1, give: options.give1 },
        { value: options.recharge2, give: options.give2 },
        { value: options.recharge3, give: options.give3 },
        { value: options.recharge4, give: options.give4 },
        { value: options.recharge5, give: options.give5 },
      ].filter((x) => x.value > 0)
    : []

  const submit = async () => {
    if (!amount) return
    setBusy(true)
    try {
      const give = amounts.find((a) => a.value === amount)?.give ?? 0
      const res = await api.post<{ success: boolean; msg: string }>('/api/recharge/card', {
        totalFee: amount,
        givenFee: give,
        cardNo,
        devAddress: '',
      })
      if (!res.success) {
        toast(res.msg || '充值失败', 'error')
        return
      }
      toast('已创建实体卡充值订单')
    } catch (err) {
      toast(err instanceof Error ? err.message : '充值失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <section className="card">
        <div className="small muted">实体卡</div>
        <div style={{ fontWeight: 600 }}>{cardNo || '未指定卡号'}</div>
      </section>
      <section className="card">
        <div className="row" style={{ flexWrap: 'wrap' }}>
          {amounts.map((a) => (
            <button key={a.value} className={`btn ${amount === a.value ? 'primary' : ''}`} onClick={() => setAmount(a.value)}>
              ¥{a.value}
            </button>
          ))}
        </div>
        <button className="btn primary block" style={{ marginTop: 12 }} disabled={busy || !amount} onClick={submit}>
          {busy ? '下单中…' : '充值'}
        </button>
      </section>
    </>
  )
}
