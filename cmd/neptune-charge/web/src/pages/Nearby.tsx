import { useEffect, useState } from 'react'
import { api, yuan } from '../api'
import { useApp } from '../state'
import { Badge, Empty, Loading, Segmented } from '../components/ui'
import { useApi } from '../hooks'
import type { Result, ServiceStation, Station } from '../types'

export function Nearby() {
  const [position, setPosition] = useState<{ lat: number; lng: number } | null>(null)
  const [geoError, setGeoError] = useState<string | null>(null)
  const [tab, setTab] = useState<'stations' | 'services'>('stations')
  const [devType, setDevType] = useState(0)
  const [openService, setOpenService] = useState<ServiceStation | null>(null)

  const [manual, setManual] = useState('')
  const locate = () => {
    setGeoError(null)
    if (!navigator.geolocation) {
      setGeoError('当前浏览器不支持定位，请手动输入坐标')
      return
    }
    navigator.geolocation.getCurrentPosition(
      (pos) => setPosition({ lat: pos.coords.latitude, lng: pos.coords.longitude }),
      (err) => {
        const map: Record<number, string> = {
          1: '定位权限被拒绝，请在浏览器设置中允许定位，或手动输入坐标',
          2: '暂时无法获取位置，请稍后重试',
          3: '定位超时，请重试',
        }
        setGeoError(map[err.code] ?? '定位失败，请手动输入坐标')
      },
      { enableHighAccuracy: true, timeout: 15_000, maximumAge: 60_000 },
    )
  }

  useEffect(() => {
    locate()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const applyManual = () => {
    const parts = manual.split(/[,，\s]+/).map((p) => Number(p.trim())).filter((n) => !Number.isNaN(n))
    if (parts.length !== 2) {
      setGeoError('请输入 "纬度,经度"，例如 30.2637,120.1215')
      return
    }
    setGeoError(null)
    setPosition({ lat: parts[0], lng: parts[1] })
  }

  const stations = useApi<Result<Station[]>>(
    position && tab === 'stations'
      ? `/api/nearby/stations?lat=${position.lat}&lng=${position.lng}&devType=${devType}`
      : null,
  )
  const services = useApi<Result<ServiceStation[]>>(
    position && tab === 'services' ? `/api/nearby/services?lat=${position.lat}&lng=${position.lng}` : null,
  )

  return (
    <>
      <section className="card">
        <div className="row between">
          <span className="muted">定位</span>
          <span className="mono small">
            {position ? `${position.lat.toFixed(5)}, ${position.lng.toFixed(5)}` : geoError ? '未定位' : '定位中…'}
          </span>
        </div>
        <div style={{ marginTop: 12 }}>
          <Segmented
            value={tab}
            options={[
              { value: 'stations', label: '充电站' },
              { value: 'services', label: '服务网点' },
            ]}
            onChange={setTab}
          />
        </div>
        {tab === 'stations' && (
          <div className="seg" style={{ marginTop: 10, flexWrap: 'wrap' }}>
            {[
              { v: 0, l: '全部' },
              { v: 1, l: '充电站' },
              { v: 2, l: '充电柜' },
              { v: 3, l: '新能源' },
            ].map((o) => (
              <button key={o.v} type="button" className={devType === o.v ? 'active' : ''} onClick={() => setDevType(o.v)}>
                {o.l}
              </button>
            ))}
          </div>
        )}
      </section>

      {geoError && (
        <section className="card">
          <div className="stack">
            <div className="small" style={{ color: 'var(--danger)' }}>{geoError}</div>
            <div className="row">
              <input
                className="input mono"
                placeholder="纬度,经度"
                value={manual}
                onChange={(e) => setManual(e.target.value)}
              />
              <button className="btn" onClick={applyManual}>
                使用
              </button>
              <button className="btn soft" onClick={locate}>
                重试
              </button>
            </div>
          </div>
        </section>
      )}

      {tab === 'stations' && position && (
        <section className="card">
          <div className="list">
            {stations.loading && <Loading />}
            {!stations.loading && (stations.data?.data ?? []).length === 0 && <Empty>附近没有充电桩</Empty>}
            {(stations.data?.data ?? []).map((s) => (
              <a
                key={`${s.devid}-${s.devaddress}`}
                className="list-item"
                href={`https://uri.amap.com/marker?position=${s.longitude},${s.latitude}&name=${encodeURIComponent(s.devname)}`}
                target="_blank"
                rel="noreferrer"
              >
                <div className="grow">
                  <div className="row" style={{ gap: 6 }}>
                    <span style={{ fontWeight: 600 }}>{s.devname || '充电站'}</span>
                    <Badge kind={s.devstatus === 1 ? 'ok' : undefined}>{s.devstatus === 1 ? '在线' : '离线'}</Badge>
                  </div>
                  <div className="small muted ellipsis">{s.devdescript || s.simDevaddress}</div>
                  <div className="small muted">
                    {s.distance ? `${Math.round(s.distance)} 米` : ''} · 空闲 {s.portstatus.split('').filter((c) => c === '0' || c === '6').length} 口
                  </div>
                </div>
                <span className="muted">›</span>
              </a>
            ))}
          </div>
        </section>
      )}

      {tab === 'services' && position && (
        <section className="card">
          <div className="list">
            {services.loading && <Loading />}
            {!services.loading && (services.data?.data ?? []).length === 0 && <Empty>附近没有服务网点</Empty>}
            {(services.data?.data ?? []).map((s) => (
              <div key={s.id} className="list-item" style={{ flexDirection: 'column', alignItems: 'stretch' }}>
                <div className="row between">
                  <div className="grow">
                    <div style={{ fontWeight: 600 }}>{s.name || '服务网点'}</div>
                    <div className="small muted">{s.address}</div>
                  </div>
                  <button className="btn sm" onClick={() => setOpenService(openService?.id === s.id ? null : s)}>
                    详情
                  </button>
                </div>
                {openService?.id === s.id && (
                  <div className="stack small" style={{ marginTop: 10 }}>
                    <div className="row between">
                      <span className="muted">联系电话</span>
                      <span className="mono">{s.telephone || '--'}</span>
                    </div>
                    <div className="row between">
                      <span className="muted">坐标</span>
                      <span className="mono">
                        {s.latitude ? `${s.latitude.toFixed(5)}, ${s.longitude.toFixed(5)}` : '--'}
                      </span>
                    </div>
                    <div className="row">
                      {s.telephone && (
                        <a className="btn block" href={`tel:${s.telephone}`}>
                          拨打电话
                        </a>
                      )}
                      {s.latitude && s.longitude ? (
                        <a
                          className="btn block"
                          href={`https://uri.amap.com/marker?position=${s.longitude},${s.latitude}&name=${encodeURIComponent(s.name)}`}
                          target="_blank"
                          rel="noreferrer"
                        >
                          导航
                        </a>
                      ) : null}
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>
        </section>
      )}

      <section className="card">
        <div className="small muted">
          距离由服务端根据经纬度计算，单位为米。点击充电站可在高德地图中查看位置。
        </div>
      </section>
    </>
  )
}

export { yuan }
