import { useState } from 'react'
import { Play, Shield } from 'lucide-react'
import { clock } from './library'
import type { Video } from './library'

export default function ContinueWatchingCard({ video, collectionCover, onPlay }: {
  video: Video
  collectionCover: string
  onPlay: () => void
}) {
  const [failedImages, setFailedImages] = useState<string[]>([])
  const image = [video.thumbnailUrl, video.coverUrl, collectionCover].find(url => url && !failedImages.includes(url))
  const online = video.source === 'zokaj'

  return <section className="continue-card">
    <button type="button" className={`continue-art${image ? ' has-thumbnail' : ''}`} aria-label={`Continue ${video.title}`} onClick={onPlay}>
      {image ? <>
        <img className="continue-thumbnail" src={image} alt="" decoding="async" referrerPolicy="no-referrer" onError={() => setFailedImages(previous => [...previous, image])} />
        <span className="continue-play" aria-hidden="true"><Play size={23} fill="currentColor" /></span>
      </> : <><Shield size={90} strokeWidth={1} aria-hidden="true" /><span className="continue-caption">つづく</span></>}
    </button>
    <div className="continue-info">
      <p className="eyebrow">CONTINUE WATCHING</p>
      <p className="collection-name">{video.series}</p>
      <h2>{video.title}</h2>
      <p className="muted">{online ? 'Zokaj · Last opened episode' : `${clock(video.position)} / ${clock(video.duration)}`}</p>
      {!online && <div className="progress-track"><span style={{ width: `${video.duration > 0 ? Math.min(100, video.position / video.duration * 100) : 0}%` }} /></div>}
      <button className="primary" onClick={onPlay}><Play size={16} fill="currentColor" />{online ? 'Continue episode' : 'Resume episode'}</button>
    </div>
  </section>
}
