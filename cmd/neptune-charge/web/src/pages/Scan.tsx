import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Badge, Field, Modal } from '../components/ui'
import { useApp } from '../state'

// ScanModal opens the device camera and decodes the charging pile QR code with
// the browser BarcodeDetector API, falling back to manual entry when the
// browser or permission does not support it.
export function ScanModal({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate()
  const { toast } = useApp()
  const videoRef = useRef<HTMLVideoElement | null>(null)
  const streamRef = useRef<MediaStream | null>(null)
  const [supported, setSupported] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [manual, setManual] = useState('')
  const [scanning, setScanning] = useState(false)

  useEffect(() => {
    let cancelled = false
    let timer: number | undefined

    const stop = () => {
      streamRef.current?.getTracks().forEach((t) => t.stop())
      streamRef.current = null
    }

    const run = async () => {
      const Detector = (window as unknown as { BarcodeDetector?: new (o?: { formats?: string[] }) => { detect: (s: CanvasImageSource) => Promise<{ rawValue: string }[]> } }).BarcodeDetector
      if (!Detector || !navigator.mediaDevices?.getUserMedia) {
        setSupported(false)
        return
      }
      let detector: InstanceType<typeof Detector>
      try {
        detector = new Detector({ formats: ['qr_code'] })
      } catch {
        setSupported(false)
        return
      }
      try {
        const stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } })
        if (cancelled) {
          stream.getTracks().forEach((t) => t.stop())
          return
        }
        streamRef.current = stream
        if (videoRef.current) {
          videoRef.current.srcObject = stream
          await videoRef.current.play()
          setScanning(true)
        }
        const tick = async () => {
          if (cancelled || !videoRef.current) return
          try {
            const codes = await detector.detect(videoRef.current)
            const hit = codes.find((c) => c.rawValue)
            if (hit) {
              cancelled = true
              stop()
              handleScanValue(hit.rawValue, navigate, toast)
              return
            }
          } catch {
            // ignore decode errors and retry
          }
          timer = window.setTimeout(tick, 300)
        }
        tick()
      } catch (err) {
        setError(err instanceof Error ? err.message : '无法打开摄像头')
        setSupported(false)
      }
    }
    run()
    return () => {
      cancelled = true
      if (timer) window.clearTimeout(timer)
      stop()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const submitManual = () => {
    if (!manual.trim()) return
    handleScanValue(manual.trim(), navigate, toast)
  }

  return (
    <Modal title="扫码充电" onClose={onClose}>
      {supported && (
        <div style={{ position: 'relative' }}>
          <video
            ref={videoRef}
            muted
            playsInline
            style={{ width: '100%', borderRadius: 12, background: '#000', aspectRatio: '4/3', objectFit: 'cover' }}
          />
          {scanning && (
            <div style={{ position: 'absolute', left: 10, top: 10 }}>
              <Badge kind="ok">对准二维码</Badge>
            </div>
          )}
        </div>
      )}
      {error && <div className="small" style={{ color: 'var(--danger)' }}>{error}</div>}
      {!supported && (
        <div className="small muted">当前浏览器不支持摄像头扫码，请手动输入设备号。</div>
      )}
      <Field label="设备号 / 二维码内容">
        <input className="input mono" value={manual} onChange={(e) => setManual(e.target.value)} placeholder="扫码或粘贴二维码链接" />
      </Field>
      <button className="btn primary block" onClick={submitManual} disabled={!manual.trim()}>
        打开设备
      </button>
    </Modal>
  )
}

// handleScanValue extracts a device address from a QR payload and navigates to
// the device resolution page.
export function handleScanValue(
  raw: string,
  navigate: (path: string) => void,
  toast: (msg: string, kind?: 'info' | 'error' | 'success') => void,
) {
  const address = extractDevAddress(raw)
  if (!address) {
    toast('无法识别设备地址', 'error')
    return
  }
  navigate(`/device?devAddress=${encodeURIComponent(address)}`)
}

// extractDevAddress accepts a raw address or a URL carrying a devaddress,
// devAddress, deviceNo or a WeChat scan path segment.
export function extractDevAddress(raw: string): string | null {
  const text = raw.trim()
  if (!text) return null
  if (/^\d{8,16}$/.test(text)) return text
  try {
    const url = new URL(text)
    for (const key of ['devaddress', 'devAddress', 'deviceNo', 'devno']) {
      const v = url.searchParams.get(key)
      if (v && /^\d{8,16}$/.test(v.trim())) return v.trim()
    }
    const seg = url.pathname.match(/\/wechat\/wxscan\/(\d{8,16})/)
    if (seg) return seg[1]
  } catch {
    // not a URL
  }
  const m = text.match(/(\d{8,16})/)
  return m ? m[1] : null
}
