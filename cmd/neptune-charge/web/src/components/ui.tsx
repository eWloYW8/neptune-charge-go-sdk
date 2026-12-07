import { useState } from 'react'
import type { ReactNode } from 'react'

interface ModalProps {
  title: string
  onClose: () => void
  children: ReactNode
  footer?: ReactNode
}

export function Modal({ title, onClose, children, footer }: ModalProps) {
  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <div className="row between" style={{ marginBottom: 12 }}>
          <h3 style={{ margin: 0 }}>{title}</h3>
          <button className="btn sm" onClick={onClose} aria-label="关闭">
            ✕
          </button>
        </div>
        <div className="stack">{children}</div>
        {footer && <div style={{ marginTop: 16 }}>{footer}</div>}
      </div>
    </div>
  )
}

export function useModal<T>() {
  const [state, setState] = useState<T | null>(null)
  return { state, open: (v: T) => setState(v), close: () => setState(null) }
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="field">
      <label>{label}</label>
      {children}
    </div>
  )
}

export function Empty({ children }: { children: ReactNode }) {
  return <div className="empty">{children}</div>
}

export function Badge({ kind, children }: { kind?: 'ok' | 'warn' | 'danger'; children: ReactNode }) {
  return <span className={`badge${kind ? ' ' + kind : ''}`}>{children}</span>
}

export function Segmented<T extends string>({
  value,
  options,
  onChange,
}: {
  value: T
  options: { value: T; label: string }[]
  onChange: (v: T) => void
}) {
  return (
    <div className="seg">
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          className={o.value === value ? 'active' : ''}
          onClick={() => onChange(o.value)}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}

export function Loading({ label = '加载中' }: { label?: string }) {
  return <div className="empty">{label}…</div>
}

export function ErrorBox({ message }: { message: string }) {
  return (
    <div className="card" style={{ borderColor: 'var(--danger)', background: 'var(--danger-soft)', color: 'var(--danger)' }}>
      {message}
    </div>
  )
}

export function LineChart({
  points,
  color = '#0f9d58',
  unit = '',
}: {
  points: { t: number; v: number }[]
  color?: string
  unit?: string
}) {
  if (!points.length) return <Empty>暂无数据</Empty>
  const width = 600
  const height = 140
  const pad = 8
  const values = points.map((p) => p.v)
  const min = Math.min(...values)
  const max = Math.max(...values)
  const span = max - min || 1
  const stepX = points.length > 1 ? (width - pad * 2) / (points.length - 1) : 0
  const coords = points.map((p, i) => {
    const x = pad + i * stepX
    const y = height - pad - ((p.v - min) / span) * (height - pad * 2)
    return `${x.toFixed(1)},${y.toFixed(1)}`
  })
  const area = [`${pad},${height - pad}`, ...coords, `${(pad + (points.length - 1) * stepX).toFixed(1)},${height - pad}`]
  return (
    <div>
      <svg className="chart" viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none">
        <polygon points={area.join(' ')} fill={color} opacity="0.12" />
        <polyline points={coords.join(' ')} fill="none" stroke={color} strokeWidth="2" strokeLinejoin="round" />
      </svg>
      <div className="row between small muted">
        <span>
          {min.toFixed(1)}
          {unit}
        </span>
        <span>
          {max.toFixed(1)}
          {unit}
        </span>
      </div>
    </div>
  )
}

export interface PortView {
  number: string
  state: number
  idle: boolean
  inUse: boolean
  fault: boolean
  faultMetering: boolean
  faultFuse: boolean
  faultRelay: boolean
  stored: boolean
}

export function PortGrid({
  ports,
  selected,
  onSelect,
}: {
  ports: PortView[]
  selected: string | null
  onSelect: (p: string) => void
}) {
  return (
    <div className="ports">
      {ports.map((p) => {
        const cls = p.idle ? 'idle' : p.inUse ? 'inuse' : p.fault ? 'fault' : ''
        const label = p.idle
          ? '空闲'
          : p.stored
            ? '已充满'
            : p.inUse
              ? '充电中'
              : p.fault
                ? '故障'
                : '不可用'
        return (
          <button
            key={p.number}
            type="button"
            disabled={!p.idle}
            onClick={() => onSelect(p.number)}
            className={`port ${cls}${selected === p.number ? ' selected' : ''}`}
          >
            <strong>{p.number}</strong>
            {label}
          </button>
        )
      })}
    </div>
  )
}
