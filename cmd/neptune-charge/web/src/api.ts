export class ApiError extends Error {
  status: number
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const init: RequestInit = {
    method,
    credentials: 'same-origin',
    headers: { Accept: 'application/json' },
  }
  if (body !== undefined) {
    init.headers = { ...init.headers, 'Content-Type': 'application/json' }
    init.body = JSON.stringify(body)
  }
  const res = await fetch(path, init)
  const text = await res.text()
  let payload: unknown = null
  if (text) {
    try {
      payload = JSON.parse(text)
    } catch {
      payload = null
    }
  }
  if (!res.ok) {
    const obj = payload as { message?: string; error?: string } | null
    throw new ApiError(obj?.message || obj?.error || res.statusText, res.status)
  }
  return payload as T
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
}

export function qs(params: Record<string, string | number | undefined | null>): string {
  const search = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === '') continue
    search.set(k, String(v))
  }
  const s = search.toString()
  return s ? `?${s}` : ''
}

export function currentTerm(): string {
  const d = new Date()
  return `${d.getFullYear()}${String(d.getMonth() + 1).padStart(2, '0')}`
}

export function currentYear(): string {
  return String(new Date().getFullYear())
}

// money renders a cent amount as yuan.
export function money(cents: number | null | undefined): string {
  if (cents === undefined || cents === null) return '0.00'
  return (cents / 100).toFixed(2)
}

// fen renders an already-yuan amount with two decimals.
export function fen(v: number | null | undefined): string {
  if (v === undefined || v === null) return '0.00'
  return v.toFixed(2)
}

export function yuan(amount: number | null | undefined): string {
  if (amount === undefined || amount === null) return '0.00'
  return amount.toFixed(2)
}

export function formatDate(ms: number | null | undefined): string {
  if (!ms) return '--'
  const d = new Date(ms)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

export function formatBegin(begin: string): string {
  if (!begin || begin.length !== 14) return begin || '--'
  const p = (s: number, e: number) => begin.slice(s, e)
  return `${p(0, 4)}-${p(4, 6)}-${p(6, 8)} ${p(8, 10)}:${p(10, 12)}`
}

export function durationText(seconds: number | null | undefined): string {
  if (!seconds || seconds <= 0) return '0 分钟'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (h > 0) return `${h} 小时 ${m} 分钟`
  return `${m} 分钟`
}

// endReason renders the socket order end reason. It follows the H5 socket
// order screen, whose code table is ordered differently from the car screen:
// 26 is waterlogging, 39 is business hours, 41 is bluetooth and 30/31 are
// timeout/anomaly.
export function endReason(code: number): string {
  switch (code) {
    case 0:
      return '充满结束'
    case 1:
      return '拔掉充电器或功率过低'
    case 2:
      return '过载(功率过大)'
    case 3:
      return '充电异常结束'
    case 4:
      return '计量异常结束'
    case 5:
      return '主动停止结束'
    case 6:
      return '无效订单(网络差)'
    case 7:
      return '时间用完结束'
    case 8:
      return '后台结束'
    case 9:
      return '无效订单(未插插座)'
    case 10:
      return '高温预警结束'
    case 11:
      return '烟雾预警结束'
    case 12:
      return '端口被占用'
    case 13:
      return '电量用完'
    case 14:
      return '保险丝故障'
    case 15:
      return '继电器故障'
    case 16:
      return '账号余额用完'
    case 17:
      return '预付金额用完'
    case 19:
      return '开门失败'
    case 20:
      return '未关门'
    case 21:
      return '密码开门关电'
    case 22:
      return '蓝牙开门关电'
    case 23:
      return '后台开门关电'
    case 24:
      return '未知开门关电'
    case 25:
      return '灭火器告警'
    case 26:
      return '水浸告警'
    case 30:
      return '充电超时'
    case 31:
      return '时间异常'
    case 39:
      return '营业时间已到'
    case 41:
      return '蓝牙充电'
    default:
      return `原因 ${code}`
  }
}

// carEndReason renders the new energy order end reason, which uses a
// different code table from socket orders.
export function carEndReason(code: number): string {
  switch (code) {
    case 0:
      return '未知原因'
    case 1:
      return '设备号不一致'
    case 2:
      return '枪已开始充电'
    case 3:
      return '设备故障'
    case 4:
    case 50:
      return '设备离线'
    case 5:
      return '未插枪'
    case 10:
      return '平台关机'
    case 11:
      return '无效订单-桩启动无响应'
    case 41:
      return '蓝牙充电'
    case 48:
      return '停止充电桩无响应'
    case 64:
      return '主动停止结束'
    case 65:
      return '充满结束'
    case 66:
      return '电量耗尽'
    case 67:
      return '余额不足'
    case 68:
      return '时间用尽'
    case 69:
      return '刷卡停止'
    case 107:
      return '跳枪/拔枪'
    case 109:
      return '电表通讯中断'
    case 110:
      return '余额不足'
    case 114:
      return '急停'
    case 116:
      return '温度异常'
    case 119:
      return '枪未插好'
    case 121:
      return '电压异常'
    case 122:
      return '电流异常'
    case 131:
    case -125:
      return '充电桩停电'
    case 144:
      return '未知原因'
    case 160:
      return '烟雾报警'
    case 161:
      return '设备漏电'
    case -126:
      return '车辆禁止充电'
    default:
      return `原因 ${code}`
  }
}

export function payTypeLabel(payType: number): string {
  switch (payType) {
    case 1:
      return '余额'
    case 2:
      return '电子卡'
    case 3:
      return '微信'
    default:
      return '其他'
  }
}

export function mealTypeLabel(mealType: number, eCharge: number): string {
  if (mealType !== 7 && eCharge > 0) {
    switch (mealType) {
      case 5:
        return '智能充电'
      case 1:
      case 2:
      case 3:
      case 4:
      case 6:
      case 8:
        return '按金额充电'
      case 11:
        return '按时间充电'
    }
  }
  switch (mealType) {
    case 5:
      return '智能充电'
    case 1:
    case 2:
    case 3:
    case 4:
    case 6:
    case 8:
      return '按金额充电'
    case 10:
      return '优惠充电'
    case 7:
      return '按电量充电'
    case 11:
      return '按时间充电'
  }
  return '充电'
}

export function cardKindLabel(kind: number): string {
  switch (kind) {
    case 5:
      return '计时卡'
    case 6:
      return '月卡'
    case 7:
      return '计次卡'
    case 8:
      return '计数卡'
    default:
      return '电子卡'
  }
}

export function rechargeWayLabel(way: number): string {
  switch (way) {
    case 1:
      return '微信充值'
    case 2:
      return '余额支付'
    case 3:
      return '卡充值'
    case 4:
      return '设备退款'
    default:
      return '充值'
  }
}
