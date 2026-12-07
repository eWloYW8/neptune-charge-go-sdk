import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api, currentTerm, currentYear, formatDate, money, yuan } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Field, Loading, Segmented } from '../components/ui'
import { useApi } from '../hooks'
import type { ChargeLog, InvoiceDetail, InvoiceLog, InvoiceTitle, Result } from '../types'

type Tab = 'history' | 'apply'

export function Invoices() {
  const navigate = useNavigate()
  const [search] = useSearchParams()
  const [tab, setTab] = useState<Tab>(search.get('tab') === 'apply' ? 'apply' : 'history')
  const info = useApi<Result<{ invoiceOnOff: number; invoiceType: number }>>('/api/invoices/info')
  const enabled = Boolean(info.data?.success && info.data?.data?.invoiceOnOff === 1)

  return (
    <>
      <section className="card">
        <div className="seg">
          <button className={tab === 'history' ? 'active' : ''} type="button" onClick={() => setTab('history')}>
            开票记录
          </button>
          <button className={tab === 'apply' ? 'active' : ''} type="button" onClick={() => setTab('apply')}>
            申请开票
          </button>
        </div>
      </section>
      {!info.loading && !enabled && (
        <section className="card">
          <div className="small muted">当前账户或运营区域未开通电子发票。</div>
        </section>
      )}
      {enabled && (tab === 'history' ? <History /> : <Apply />)}
      <button className="btn block" onClick={() => navigate('/invoices/titles')}>
        管理发票抬头
      </button>
      <section className="card">
        <div className="card-title">开票说明</div>
        <div className="stack small muted">
          <div>· 发票申请按自然月汇总，开票内容为充电服务费。</div>
          <div>· 电子普票开具后发送至抬头预留邮箱，可在记录中重发。</div>
          <div>· 增值税专用发票需填写完整的注册地址、电话与开户信息。</div>
          <div>· 已开票订单不可重复申请，如需换开请联系运营方。</div>
        </div>
      </section>
    </>
  )
}

function History() {
  const [year, setYear] = useState<string>(currentYear())
  const [detail, setDetail] = useState<InvoiceLog | null>(null)
  const { toast } = useApp()
  const list = useApi<Result<InvoiceLog[]>>(`/api/invoices?year=${year}`)

  const resend = async (id: number) => {
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/invoices/resend', { invoiceId: String(id) })
      toast(res.success ? res.msg || '邮件已重新发送' : res.msg || '发送失败', res.success ? 'success' : 'error')
    } catch (err) {
      toast(err instanceof Error ? err.message : '发送失败', 'error')
    }
  }

  const years = useMemo(() => {
    const y = new Date().getFullYear()
    return [String(y), String(y - 1), String(y - 2)]
  }, [])

  return (
    <section className="card">
      <div className="row between" style={{ marginBottom: 10 }}>
        <span className="muted">开票年度</span>
        <select className="input" style={{ width: 'auto' }} value={year} onChange={(e) => setYear(e.target.value)}>
          {years.map((y) => (
            <option key={y} value={y}>
              {y} 年
            </option>
          ))}
        </select>
      </div>
      <div className="list">
        {list.loading && <Loading />}
        {!list.loading && (list.data?.data ?? []).length === 0 && <Empty>暂无开票记录</Empty>}
        {(list.data?.data ?? []).map((inv) => (
          <div key={inv.invoiceid} className="list-item" style={{ cursor: 'pointer' }} onClick={() => setDetail(inv)}>
            <div className="grow">
              <div style={{ fontWeight: 600 }}>{inv.titleName || '发票'}</div>
              <div className="small muted">
                {formatDate(Number(inv.createDate))} · {inv.invoiceContent || '充电费用'}
              </div>
            </div>
            <div className="stack" style={{ alignItems: 'flex-end' }}>
              <span className="mono">¥{money(Number(inv.invoiceAmount))}</span>
              <button
                className="btn sm"
                onClick={(e) => {
                  e.stopPropagation()
                  resend(inv.invoiceid)
                }}
              >
                重发邮件
              </button>
            </div>
          </div>
        ))}
      </div>
      {detail && (
        <section className="card">
          <div className="row between">
            <div className="card-title" style={{ margin: 0 }}>发票明细</div>
            <button className="btn sm" onClick={() => setDetail(null)}>关闭</button>
          </div>
          <InvoiceLines invoiceId={detail.invoiceid} />
        </section>
      )}
    </section>
  )
}

function InvoiceLines({ invoiceId }: { invoiceId: number }) {
  const lines = useApi<Result<InvoiceDetail[]>>(`/api/invoices/details?invoiceId=${invoiceId}`)
  if (lines.loading) return <Loading />
  const rows = lines.data?.data ?? []
  if (rows.length === 0) return <Empty>暂无明细</Empty>
  return (
    <div className="list">
      {rows.map((l, i) => (
        <div key={`${l.rechargeId}-${i}`} className="list-item">
          <div className="grow">
            <div>{l.rechargeId || '订单'}</div>
            <div className="small muted">类型 {l.payType} · 渠道 {l.rechargeway}</div>
          </div>
          <span className="mono">¥{money(Number(l.amount))}</span>
        </div>
      ))}
    </div>
  )
}

function Apply() {
  const { toast } = useApp()
  const [payType, setPayType] = useState('1')
  const [term, setTerm] = useState(currentTerm())
  const [titles, setTitles] = useState<InvoiceTitle[]>([])
  const [titleId, setTitleId] = useState<number | null>(null)
  const [selected, setSelected] = useState<Record<string, boolean>>({})
  const [busy, setBusy] = useState(false)

  const eligible = useApi<Result<ChargeLog[] | { rows: unknown[] }>>(
    `/api/invoices/eligible?payType=${payType}&term=${term}`,
  )
  const titleList = useApi<Result<InvoiceTitle[]>>('/api/invoices/titles')

  useEffect(() => {
    if (titleList.data?.data) {
      setTitles(titleList.data.data)
      if (titleList.data.data.length > 0 && titleId === null) setTitleId(titleList.data.data[0].titleid)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [titleList.data])

  const rows = useMemo(() => {
    const d = eligible.data?.data
    if (!d) return []
    if (Array.isArray(d)) return d as ChargeLog[]
    return []
  }, [eligible.data])

  const chosen = rows.filter((r) => selected[`${r.devaddress}-${r.devport}-${r.begindt}`])
  const total = chosen.reduce((sum, r) => sum + Number(r.consumemoney ?? 0), 0)

  const submit = async () => {
    const title = titles.find((t) => t.titleid === titleId)
    if (!title) {
      toast('请选择发票抬头', 'error')
      return
    }
    if (chosen.length === 0) {
      toast('请选择要开票的订单', 'error')
      return
    }
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/invoices', {
        invoiceType: 1,
        invoiceContent: '充电费用',
        invoiceAmount: total / 100,
        titleType: title.titleType,
        titleName: title.titleName,
        titleNo: title.titleNo,
        email: title.email,
        regAddress: title.regAddress,
        regPhone: title.regPhone,
        bankName: title.bankName,
        bankAccount: title.bankAccount,
        remark: '',
        payType: Number(payType),
        term,
      })
      toast(res.success ? res.msg || '开票申请已提交' : res.msg || '提交失败', res.success ? 'success' : 'error')
      if (res.success) {
        setSelected({})
        eligible.reload()
      }
    } catch (err) {
      toast(err instanceof Error ? err.message : '提交失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <section className="card">
        <div className="stack">
          <Segmented
            value={payType}
            options={[
              { value: '1', label: '余额消费' },
              { value: '4', label: '实体卡' },
              { value: '2', label: '电子卡' },
            ]}
            onChange={setPayType}
          />
          <input className="input mono" value={term} onChange={(e) => setTerm(e.target.value)} placeholder="YYYYMM" />
        </div>
      </section>

      <section className="card">
        <div className="card-title">发票抬头</div>
        {titleList.loading && <Loading />}
        {!titleList.loading && titles.length === 0 && <Empty>请先添加发票抬头</Empty>}
        <div className="stack">
          {titles.map((t) => (
            <label key={t.titleid} className="row" style={{ gap: 8 }}>
              <input
                type="radio"
                name="title"
                checked={titleId === t.titleid}
                onChange={() => setTitleId(t.titleid)}
              />
              <span>{t.titleName}</span>
              {t.titleType === 2 && <Badge>专票</Badge>}
            </label>
          ))}
        </div>
      </section>

      <section className="card">
        <div className="card-title">可开票订单</div>
        {eligible.loading && <Loading />}
        {!eligible.loading && rows.length === 0 && <Empty>本月暂无可开票订单</Empty>}
        <div className="list">
          {rows.map((r) => {
            const key = `${r.devaddress}-${r.devport}-${r.begindt}`
            return (
              <label key={key} className="list-item" style={{ cursor: 'pointer' }}>
                <input
                  type="checkbox"
                  checked={Boolean(selected[key])}
                  onChange={(e) => setSelected((s) => ({ ...s, [key]: e.target.checked }))}
                />
                <div className="grow">
                  <div>设备 {r.devaddress} · {r.devport}</div>
                  <div className="small muted">{formatDate(Number(r.enddt))}</div>
                </div>
                <span className="mono">¥{money(Number(r.consumemoney))}</span>
              </label>
            )
          })}
        </div>
      </section>

      <section className="card">
        <div className="row between">
          <span className="muted">合计 {chosen.length} 笔</span>
          <span className="mono" style={{ fontWeight: 700 }}>
            ¥{money(total)}
          </span>
        </div>
        <button className="btn primary block" style={{ marginTop: 12 }} disabled={busy} onClick={submit}>
          {busy ? '提交中…' : '提交开票申请'}
        </button>
      </section>
    </>
  )
}

export function InvoiceTitles() {
  const { toast } = useApp()
  const list = useApi<Result<InvoiceTitle[]>>('/api/invoices/titles')
  const [editing, setEditing] = useState<Partial<InvoiceTitle> | null>(null)
  const [busy, setBusy] = useState(false)

  const save = async () => {
    if (!editing?.titleName) {
      toast('请输入抬头名称', 'error')
      return
    }
    setBusy(true)
    try {
      const payload = {
        titleId: editing.titleid ?? 0,
        titleType: editing.titleType ?? 1,
        titleName: editing.titleName,
        titleNo: editing.titleNo ?? '',
        email: editing.email ?? '',
        regAddress: editing.regAddress ?? '',
        regPhone: editing.regPhone ?? '',
        bankName: editing.bankName ?? '',
        bankAccount: editing.bankAccount ?? '',
        sort: editing.sort ?? 0,
        isUse: 1,
      }
      const res = editing.titleid
        ? await api.put<{ success: boolean; msg: string }>('/api/invoices/titles', payload)
        : await api.post<{ success: boolean; msg: string }>('/api/invoices/titles', payload)
      toast(res.success ? res.msg || '已保存' : res.msg || '保存失败', res.success ? 'success' : 'error')
      if (res.success) {
        setEditing(null)
        list.reload()
      }
    } catch (err) {
      toast(err instanceof Error ? err.message : '保存失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <section className="card">
        <div className="list">
          {list.loading && <Loading />}
          {!list.loading && (list.data?.data ?? []).length === 0 && <Empty>暂无发票抬头</Empty>}
          {(list.data?.data ?? []).map((t) => (
            <div key={t.titleid} className="list-item">
              <div className="grow">
                <div>{t.titleName}</div>
                <div className="small muted">{t.titleNo || '个人'} {t.email ? `· ${t.email}` : ''}</div>
              </div>
              <button className="btn sm" onClick={() => setEditing(t)}>
                编辑
              </button>
            </div>
          ))}
        </div>
        <button className="btn primary block" style={{ marginTop: 12 }} onClick={() => setEditing({ titleType: 1 })}>
          新增抬头
        </button>
      </section>

      {editing && (
        <section className="card">
          <div className="card-title">{editing.titleid ? '编辑抬头' : '新增抬头'}</div>
          <div className="stack">
            <Field label="类型">
              <select
                className="input"
                value={editing.titleType ?? 1}
                onChange={(e) => setEditing({ ...editing, titleType: Number(e.target.value) })}
              >
                <option value={1}>个人/普票</option>
                <option value={2}>企业专票</option>
              </select>
            </Field>
            <Field label="抬头名称">
              <input
                className="input"
                value={editing.titleName ?? ''}
                onChange={(e) => setEditing({ ...editing, titleName: e.target.value })}
              />
            </Field>
            <Field label="税号">
              <input
                className="input"
                value={editing.titleNo ?? ''}
                onChange={(e) => setEditing({ ...editing, titleNo: e.target.value })}
              />
            </Field>
            <Field label="邮箱">
              <input
                className="input"
                value={editing.email ?? ''}
                onChange={(e) => setEditing({ ...editing, email: e.target.value })}
              />
            </Field>
            {editing.titleType === 2 && (
              <>
                <Field label="注册地址">
                  <input
                    className="input"
                    value={editing.regAddress ?? ''}
                    onChange={(e) => setEditing({ ...editing, regAddress: e.target.value })}
                  />
                </Field>
                <Field label="注册电话">
                  <input
                    className="input"
                    value={editing.regPhone ?? ''}
                    onChange={(e) => setEditing({ ...editing, regPhone: e.target.value })}
                  />
                </Field>
                <Field label="开户行">
                  <input
                    className="input"
                    value={editing.bankName ?? ''}
                    onChange={(e) => setEditing({ ...editing, bankName: e.target.value })}
                  />
                </Field>
                <Field label="开户账号">
                  <input
                    className="input"
                    value={editing.bankAccount ?? ''}
                    onChange={(e) => setEditing({ ...editing, bankAccount: e.target.value })}
                  />
                </Field>
              </>
            )}
          </div>
          <div className="row" style={{ marginTop: 12 }}>
            <button className="btn block" onClick={() => setEditing(null)}>
              取消
            </button>
            <button className="btn primary block" disabled={busy} onClick={save}>
              {busy ? '保存中…' : '保存'}
            </button>
          </div>
        </section>
      )}
    </>
  )
}

export { yuan }
