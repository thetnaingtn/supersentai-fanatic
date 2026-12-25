import { useEffect, useState } from 'react'
import { Shield, Trash2 } from 'lucide-react'
import { backend, collectionYear } from './library'
import type { Video } from './library'

// Share pending requests so React Strict Mode and repeated views don't fetch
// the same collection's metadata twice. Successful lookups are also saved in Go.
const artworkRequests = new Map<string, Promise<string>>()
function loadArtwork(series: string): Promise<string> {
  const pending = artworkRequests.get(series)
  if (pending) return pending
  if (!backend) return Promise.resolve('')
  const request = backend.CollectionArtwork(series).catch(() => {
    artworkRequests.delete(series)
    return ''
  })
  artworkRequests.set(series, request)
  return request
}

export default function CollectionCard({ name, videos, index, onOpen, onDelete }: {
  name: string
  videos: Video[]
  index: number
  onOpen: () => void
  onDelete: () => void
}) {
  const online = videos.some(v => v.source === 'zokaj')
  const savedCover = videos.find(v => v.coverUrl)?.coverUrl || ''
  const [fetchedCover, setFetchedCover] = useState('')
  const [failedCover, setFailedCover] = useState('')
  const cover = savedCover || fetchedCover
  const hasCover = !!cover && cover !== failedCover
  const year = collectionYear(videos)
  const watched = videos.filter(v => v.watched).length

  useEffect(() => {
    if (savedCover || !online) return
    let cancelled = false
    loadArtwork(name).then(url => { if (!cancelled) setFetchedCover(url) })
    return () => { cancelled = true }
  }, [name, savedCover, online])

  return <article className="collection-card">
    <button type="button" className="collection-open" aria-label={`Open ${name}`} onClick={onOpen}>
    <div className={`collection-art color-${index % 4}${hasCover ? ' has-cover' : ''}`}>
      {hasCover
        ? <img className="collection-cover" src={cover} alt="" loading="lazy" decoding="async" referrerPolicy="no-referrer" onError={() => setFailedCover(cover)} />
        : <Shield size={76} strokeWidth={1} />}
      {year > 0 && <span className="collection-year">{year}</span>}
      <span className="collection-badge">{online ? 'ZOKAJ COLLECTION' : 'LOCAL COLLECTION'}</span>
      {!hasCover && <span className="art-number">{String(index + 1).padStart(2, '0')}</span>}
    </div>
    <div className="collection-detail">
      <h3 title={name}>{name}</h3>
      <p>{videos.length} {videos.length === 1 ? 'video' : 'videos'} <span>·</span> {watched} watched</p>
      <div className="progress-track"><span style={{ width: `${watched / videos.length * 100}%` }} /></div>
    </div>
    </button>
    <button type="button" className="collection-delete" aria-label={`Delete ${name} collection`} title="Delete collection" onClick={onDelete} disabled={!backend}><Trash2 size={16} /></button>
  </article>
}
