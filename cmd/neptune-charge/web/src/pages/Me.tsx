import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Link } from 'react-router-dom'
import { api, formatDate, money } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Field, Loading, Modal } from '../components/ui'
import { useApi } from '../hooks'
import type { FaultReport, MessageFlags, Result, SystemMessage, UserInfo } from '../types'

export function Me() {
  const { snapshot, refreshSnapshot, logout, toast } = useApp()
  const user = snapshot?.user
  const system = useApi<Result<SystemMessage[]>>('/api/messages/system')
  const faults = useApi<Result<FaultReport[]>>('/api/messages/faults')
  const unread = (system.data?.data ?? []).filter((m) => Number(m.dealmark) === 0).length
  const openFaults = (faults.data?.data ?? []).filter((f) => Number(f.dealmark) !== 1).length
  const [showName, setShowName] = useState(false)
  const [name, setName] = useState(user?.nickname || '')
  const [busy, setBusy] = useState(false)

  const saveName = async () => {
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/user/nickname', { nickname: name })
      toast(res.success ? '昵称已更新' : res.msg || '更新失败', res.success ? 'success' : 'error')
      if (res.success) {
        setShowName(false)
        await refreshSnapshot()
      }
    } catch (err) {
      toast(err instanceof Error ? err.message : '更新失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <section className="card">
        <div className="row between">
          <div className="row">
            <div
              style={{
                width: 44,
                height: 44,
                borderRadius: '50%',
                background: 'var(--brand-soft)',
                display: 'grid',
                placeItems: 'center',
                fontSize: 20,
              }}
            >
              👤
            </div>
            <div>
              <div style={{ fontWeight: 650 }}>{user?.nickname || user?.employeename || '用户'}</div>
              <div className="small muted">{maskPhone(user?.telphone)}</div>
            </div>
          </div>
          <button className="btn sm" onClick={() => setShowName(true)}>
            改名
          </button>
        </div>
        <div className="divider" />
        <div className="grid grid-3">
          <Stat label="余额" value={`¥${money(user?.readyaccountmoney)}`} />
          <Stat label="赠送" value={`¥${money(user?.givenaccountmoney)}`} />
          <Stat label="电子卡" value={String(snapshot?.cards?.length ?? 0)} />
        </div>
      </section>

      <section className="card">
        <div className="card-title">设置</div>
        <div className="list">
          <Link className="list-item" to="/messages/telephone">
            <div className="grow">手机号</div>
            <span className="small muted">{maskPhone(user?.telphone)}</span>
          </Link>
          <Link className="list-item" to="/messages">
            <div className="grow">消息</div>
            {unread > 0 ? <Badge kind="warn">{unread} 条未读</Badge> : <span className="small muted">无未读</span>}
          </Link>
          <Link className="list-item" to="/faults">
            <div className="grow">我的报障</div>
            {openFaults > 0 ? <Badge kind="warn">{openFaults} 条处理中</Badge> : <span className="small muted">无</span>}
          </Link>
          <Link className="list-item" to="/messages/notice">
            <div className="grow">充电通知</div>
            <span className="small muted">设置</span>
          </Link>
          <Link className="list-item" to="/settings/language">
            <div className="grow">语言</div>
            <span className="small muted">{user?.language === 2 ? 'English' : '中文'}</span>
          </Link>
          <Link className="list-item" to="/reservations">
            <div className="grow">我的预约</div>
            <span className="small muted">管理</span>
          </Link>
          <Link className="list-item" to="/wallet/cards">
            <div className="grow">卡包</div>
            <span className="small muted">{snapshot?.cards?.length ?? 0} 张</span>
          </Link>
          <Link className="list-item" to="/invoices">
            <div className="grow">发票</div>
            <Badge kind={snapshot?.invoiceEnabled ? 'ok' : undefined}>
              {snapshot?.invoiceEnabled ? '可用' : '不可用'}
            </Badge>
          </Link>
          <Link className="list-item" to="/help">
            <div className="grow">帮助与反馈</div>
          </Link>
        </div>
      </section>

      <section className="card">
        <div className="card-title">账户信息</div>
        <dl className="kv">
          <dt>openId</dt>
          <dd className="ellipsis" style={{ maxWidth: 220 }}>
            {user?.wxid}
          </dd>
          <dt>员工号</dt>
          <dd>{user?.employeeid}</dd>
          <dt>区域</dt>
          <dd>{user?.areaid}</dd>
        </dl>
      </section>

      <button
        className="btn danger block"
        onClick={async () => {
          await logout()
          toast('已退出登录')
        }}
      >
        退出登录
      </button>

      {showName && (
        <Modal
          title="修改昵称"
          onClose={() => setShowName(false)}
          footer={
            <button className="btn primary block" disabled={busy} onClick={saveName}>
              {busy ? '保存中…' : '保存'}
            </button>
          }
        >
          <Field label="昵称">
            <input className="input" value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
        </Modal>
      )}
    </>
  )
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <div className="small muted">{label}</div>
      <div className="mono" style={{ fontWeight: 650 }}>
        {value}
      </div>
    </div>
  )
}

export function maskPhone(tel?: string): string {
  if (!tel || tel.length < 7) return tel || '未绑定'
  return `${tel.slice(0, 3)}****${tel.slice(-4)}`
}

export function Messages() {
  const list = useApi<Result<SystemMessage[]>>('/api/messages/system')
  const { toast } = useApp()
  const [open, setOpen] = useState<SystemMessage | null>(null)

  const markRead = async (m: SystemMessage) => {
    setOpen(m)
    if (m.dealmark === 0) {
      try {
        await api.post('/api/messages/read', { msgType: 2, msgId: m.messageid })
        list.reload()
      } catch {
        // ignored
      }
    }
  }

  return (
    <>
      <section className="card">
        <div className="list">
          {list.loading && <Loading />}
          {!list.loading && (list.data?.data ?? []).length === 0 && <Empty>暂无消息</Empty>}
          {(list.data?.data ?? []).map((m) => (
            <button key={m.messageid} className="list-item" onClick={() => markRead(m)} style={{ textAlign: 'left' }}>
              <div className="grow">
                <div className="row" style={{ gap: 6 }}>
                  <span style={{ fontWeight: 600 }}>{m.messageTitel || '系统消息'}</span>
                  {m.dealmark === 0 && <Badge kind="warn">未读</Badge>}
                </div>
                <div className="small muted ellipsis">{m.message}</div>
                <div className="small muted">{formatDate(m.releaseDate)}</div>
              </div>
            </button>
          ))}
        </div>
      </section>

      {open && (
        <Modal title={open.messageTitel || '系统消息'} onClose={() => setOpen(null)}>
          <div className="small muted">{formatDate(open.releaseDate)}</div>
          {open.messageType === '2' && open.messageurl ? (
            <img src={open.messageurl} alt={open.messageTitel} style={{ width: '100%', borderRadius: 12 }} />
          ) : (
            <>
              <div style={{ whiteSpace: 'pre-wrap' }}>{open.message}</div>
              {open.messageurl && (
                <a className="btn block" href={open.messageurl} target="_blank" rel="noreferrer">
                  查看详情
                </a>
              )}
            </>
          )}
        </Modal>
      )}
    </>
  )
}

export function NoticeSettings() {
  const { snapshot, toast } = useApp()
  const flags = snapshot?.messageFlags
  const [accept, setAccept] = useState(1)
  const [start, setStart] = useState('0')
  const [stop, setStop] = useState('24')
  const [busy, setBusy] = useState(false)

  const save = async () => {
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/user/messages', {
        accept,
        startTime: start,
        stopTime: stop,
      })
      toast(res.success ? res.msg || '已保存' : res.msg || '保存失败', res.success ? 'success' : 'error')
    } catch (err) {
      toast(err instanceof Error ? err.message : '保存失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="card">
      <div className="stack">
        <label className="row" style={{ gap: 8 }}>
          <input type="checkbox" checked={accept === 1} onChange={(e) => setAccept(e.target.checked ? 1 : 0)} />
          <span>接收充电通知</span>
        </label>
        <Field label="开始时间（小时）">
          <input className="input mono" value={start} onChange={(e) => setStart(e.target.value)} />
        </Field>
        <Field label="结束时间（小时）">
          <input className="input mono" value={stop} onChange={(e) => setStop(e.target.value)} />
        </Field>
        <div className="small muted">
          当前绑定手机号 {maskPhone(flags?.telphone)}；默认 {flags?.registrationCz === '1' ? '开启' : '关闭'} 充电提醒。
        </div>
        <button className="btn primary block" disabled={busy} onClick={save}>
          {busy ? '保存中…' : '保存'}
        </button>
      </div>
    </section>
  )
}

export function LanguageSettings() {
  const { snapshot, refreshSnapshot, toast } = useApp()
  const user = snapshot?.user as UserInfo | undefined
  const [busy, setBusy] = useState(false)

  const set = async (lang: number) => {
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/user/language', { language: lang })
      toast(res.success ? res.msg || '已切换' : res.msg || '切换失败', res.success ? 'success' : 'error')
      if (res.success) await refreshSnapshot()
    } catch (err) {
      toast(err instanceof Error ? err.message : '切换失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="card">
      <div className="seg">
        <button className={(user?.language ?? 1) !== 2 ? 'active' : ''} disabled={busy} onClick={() => set(1)}>
          中文
        </button>
        <button className={(user?.language ?? 1) === 2 ? 'active' : ''} disabled={busy} onClick={() => set(2)}>
          English
        </button>
      </div>
      <p className="small muted" style={{ marginTop: 10 }}>
        语言设置同步到账户，影响充电通知文案。
      </p>
    </section>
  )
}

export function TelephoneSettings() {
  const { toast, refreshSnapshot } = useApp()
  const [show, setShow] = useState(false)
  const [tel, setTel] = useState('')
  const [code, setCode] = useState('')
  const [vali, setVali] = useState('')
  const [busy, setBusy] = useState(false)
  const [captcha, setCaptcha] = useState(0)

  const sendSMS = async () => {
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/phone/sms', { telephone: tel, valiCode: vali })
      toast(res.success ? res.msg || '验证码已发送' : res.msg || '发送失败', res.success ? 'success' : 'error')
      setCaptcha((n) => n + 1)
    } catch (err) {
      toast(err instanceof Error ? err.message : '发送失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  const bind = async () => {
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/phone/bind', { telephone: tel, code })
      toast(res.success ? res.msg || '绑定成功' : res.msg || '绑定失败', res.success ? 'success' : 'error')
      if (res.success) {
        setShow(false)
        await refreshSnapshot()
      }
    } catch (err) {
      toast(err instanceof Error ? err.message : '绑定失败', 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="card">
      <div className="stack">
        <Field label="手机号">
          <input className="input mono" value={tel} onChange={(e) => setTel(e.target.value)} inputMode="numeric" />
        </Field>
        {!show && (
          <button className="btn primary block" onClick={() => setShow(true)}>
            绑定/更换手机号
          </button>
        )}
        {show && (
          <>
            <Field label="图形验证码">
              <div className="row">
                <input className="input mono" value={vali} onChange={(e) => setVali(e.target.value)} maxLength={6} />
                <img
                  src={`/api/captcha?t=${captcha}`}
                  alt="验证码"
                  style={{ height: 42, borderRadius: 8, cursor: 'pointer' }}
                  onClick={() => setCaptcha((n) => n + 1)}
                />
              </div>
            </Field>
            <button className="btn block" disabled={busy} onClick={sendSMS}>
              发送短信验证码
            </button>
            <Field label="短信验证码">
              <input className="input mono" value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} />
            </Field>
            <button className="btn primary block" disabled={busy} onClick={bind}>
              确认绑定
            </button>
          </>
        )}
        <p className="small muted">
          验证码由运营平台下发；图形验证码与短信验证码一一对应。
        </p>
      </div>
    </section>
  )
}

export function Help() {
  const list = useApi<Result<{ helpid: number; ask: string; answer: string; answerType: string; answerurl: string }[]>>('/api/help')
  const [open, setOpen] = useState<number | null>(null)

  return (
    <section className="card">
      <div className="list">
        {list.loading && <Loading />}
        {!list.loading && (list.data?.data ?? []).length === 0 && <Empty>暂无帮助内容</Empty>}
        {(list.data?.data ?? []).map((h) => (
          <div key={h.helpid} className="list-item" style={{ flexDirection: 'column', alignItems: 'stretch' }}>
            <button
              className="row between"
              style={{ background: 'none', border: 'none', padding: 0, textAlign: 'left' }}
              onClick={() => setOpen(open === h.helpid ? null : h.helpid)}
            >
              <span>{h.ask}</span>
              <span className="muted">{open === h.helpid ? '−' : '+'}</span>
            </button>
            {open === h.helpid && (
              <div style={{ marginTop: 8 }}>
                {h.answer && <div className="small" style={{ whiteSpace: 'pre-wrap' }}>{h.answer}</div>}
                {h.answerurl && (
                  <img src={h.answerurl} alt={h.ask} style={{ width: '100%', borderRadius: 10, marginTop: 8 }} />
                )}
              </div>
            )}
          </div>
        ))}
      </div>
    </section>
  )
}

export function FaultReports() {
  const { toast } = useApp()
  const [searchParams] = useSearchParams()
  const types = useApi<Result<Record<string, string>>>('/api/faults/types')
  const reports = useApi<Result<{ id: number; devaddress: string; reportType: string; description: string; createDate: number; dealmark: number }[]>>('/api/messages/faults')
  const [devAddress, setDevAddress] = useState(searchParams.get('devAddress') ?? '')
  const [type, setType] = useState('')
  const [phone, setPhone] = useState('')
  const [description, setDescription] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async () => {
    if (!devAddress || !type) {
      toast('请填写设备与问题类型', 'error')
      return
    }
    setBusy(true)
    try {
      const res = await api.post<{ success: boolean; msg: string }>('/api/faults', {
        devAddress,
        reportType: type,
        reportingPhone: phone,
        description,
        imgUrl: '',
      })
      toast(res.success ? res.msg || '已提交' : res.msg || '提交失败', res.success ? 'success' : 'error')
      if (res.success) {
        setDescription('')
        reports.reload()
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
        <div className="card-title">提交报障</div>
        <div className="stack">
          <Field label="设备地址">
            <input className="input mono" value={devAddress} onChange={(e) => setDevAddress(e.target.value)} />
          </Field>
          <Field label="问题类型">
            <select className="input" value={type} onChange={(e) => setType(e.target.value)}>
              <option value="">请选择</option>
              {Object.entries(types.data?.data ?? {}).map(([id, label]) => (
                <option key={id} value={id}>
                  {label}
                </option>
              ))}
            </select>
          </Field>
          <Field label="联系手机号">
            <input className="input mono" value={phone} onChange={(e) => setPhone(e.target.value)} />
          </Field>
          <Field label="问题描述">
            <textarea
              className="input"
              rows={3}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </Field>
          <button className="btn primary block" disabled={busy} onClick={submit}>
            {busy ? '提交中…' : '提交'}
          </button>
        </div>
      </section>

      <section className="card">
        <div className="card-title">我的报障</div>
        <div className="list">
          {reports.loading && <Loading />}
          {!reports.loading && (reports.data?.data ?? []).length === 0 && <Empty>暂无报障记录</Empty>}
          {(reports.data?.data ?? []).map((r) => (
            <div key={r.id} className="list-item">
              <div className="grow">
                <div>{r.description || '报障'}</div>
                <div className="small muted">
                  设备 {r.devaddress} · {formatDate(Number(r.createDate))}
                </div>
              </div>
              <Badge kind={r.dealmark === 1 ? 'ok' : 'warn'}>{r.dealmark === 1 ? '已处理' : '处理中'}</Badge>
            </div>
          ))}
        </div>
      </section>
    </>
  )
}
