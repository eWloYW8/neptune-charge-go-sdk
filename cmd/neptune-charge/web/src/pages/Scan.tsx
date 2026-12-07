import { useEffect, useRef, useState } from 'react'
import type { ChangeEvent } from 'react'
import type QrScanner from 'qr-scanner'
import { useNavigate } from 'react-router-dom'
import { Badge, Field, Modal } from '../components/ui'
import { useApp } from '../state'

type ScanSource = 'camera' | File | null

export function ScanModal({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate()
  const { toast } = useApp()
  const videoRef = useRef<HTMLVideoElement>(null)
  const captureRef = useRef<HTMLInputElement>(null)
  const albumRef = useRef<HTMLInputElement>(null)
  const [source, setSource] = useState<ScanSource>('camera')
  const [error, setError] = useState('')
  const [manual, setManual] = useState('')

  useEffect(() => {
    if (!source) return
    let active = true
    let scanner: QrScanner | undefined

    const finish = ({ data }: QrScanner.ScanResult) => {
      if (!active) return
      active = false
      setSource(null)
      handleScanValue(data, navigate, toast)
    }

    const scan = async () => {
      const { default: QrScanner } = await import('qr-scanner')
      if (!active) return
      if (source !== 'camera') {
        finish(await scanPhoto(source, QrScanner))
        return
      }

      if (!navigator.mediaDevices?.getUserMedia) {
        setError(window.isSecureContext ? '当前浏览器无法访问摄像头。' : '实时扫码需要通过 HTTPS 访问。')
        setSource(null)
        return
      }
      if (!videoRef.current) return
      scanner = new QrScanner(videoRef.current, finish, {
        preferredCamera: 'environment',
        maxScansPerSecond: 5,
        calculateScanRegion: (video) => scaledFrame(video.videoWidth, video.videoHeight, 960),
      })
      await scanner.start()
    }

    scan().catch(() => {
      if (!active) return
      if (source === 'camera') {
        setError('无法打开摄像头，请检查相机权限，或选择二维码照片。')
      } else {
        setError('未能识别图片中的二维码，请重拍或选择清晰的 JPG、PNG 图片。')
      }
      setSource(null)
    })
    return () => {
      active = false
      if (scanner) {
        void scanner.pause(true)
        scanner.destroy()
      }
    }
  }, [source, navigate, toast])

  const selectSource = (next: ScanSource) => {
    setError('')
    setSource(next)
  }

  const choosePhoto = (input: HTMLInputElement | null) => {
    selectSource(null)
    input?.click()
  }

  const readPhoto = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.currentTarget.files?.[0]
    event.currentTarget.value = ''
    if (file) selectSource(file)
  }

  return (
    <Modal title="扫码充电" onClose={onClose}>
      {source === 'camera' ? (
        <div style={{ position: 'relative' }}>
          <video
            ref={videoRef}
            muted
            playsInline
            style={{ width: '100%', borderRadius: 12, background: '#000', aspectRatio: '4/3', objectFit: 'cover' }}
          />
          <div style={{ position: 'absolute', left: 10, top: 10 }}>
            <Badge kind="ok">对准设备二维码</Badge>
          </div>
        </div>
      ) : (
        <button className="btn" onClick={() => selectSource('camera')}>开启实时扫码</button>
      )}
      <div className="grid grid-2">
        <button className="btn" onClick={() => choosePhoto(captureRef.current)}>拍照识别</button>
        <button className="btn" onClick={() => choosePhoto(albumRef.current)}>从相册选择</button>
        <input ref={captureRef} type="file" accept="image/*" capture="environment" hidden onChange={readPhoto} />
        <input ref={albumRef} type="file" accept="image/*" hidden onChange={readPhoto} />
      </div>
      {source && source !== 'camera' && <div role="status" className="small muted">正在识别图片…</div>}
      {error && <div role="alert" className="small" style={{ color: 'var(--danger)' }}>{error}</div>}
      <Field label="设备号 / 二维码内容">
        <input className="input mono" value={manual} onChange={(e) => setManual(e.target.value)} placeholder="扫码或粘贴二维码链接" />
      </Field>
      <button className="btn primary block" onClick={() => handleScanValue(manual, navigate, toast)} disabled={!manual.trim()}>
        打开设备
      </button>
    </Modal>
  )
}

async function scanPhoto(file: File, scanner: typeof QrScanner) {
  const url = URL.createObjectURL(file)
  try {
    const image = new Image()
    image.src = url
    await image.decode()
    return await scanner.scanImage(image, {
      scanRegion: scaledFrame(image.naturalWidth, image.naturalHeight, 2048),
      returnDetailedScanResult: true,
    })
  } finally {
    URL.revokeObjectURL(url)
  }
}

// Scan the whole frame while bounding the decoder's canvas on phones.
function scaledFrame(width: number, height: number, maxEdge: number): QrScanner.ScanRegion {
  const scale = Math.min(1, maxEdge / Math.max(width, height, 1))
  return {
    width,
    height,
    downScaledWidth: Math.max(1, Math.round(width * scale)),
    downScaledHeight: Math.max(1, Math.round(height * scale)),
  }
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
