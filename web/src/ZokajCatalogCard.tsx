import { useState } from 'react'
import { LoaderCircle, Plus, Shield } from 'lucide-react'
import type { ZokajTitle } from './library'

export default function ZokajCatalogCard({ title, index, adding, disabled, onAdd }: {
  title: ZokajTitle
  index: number
  adding: boolean
  disabled: boolean
  onAdd: () => void
}) {
  const [failedCover, setFailedCover] = useState('')
  const hasCover = !!title.coverUrl && failedCover !== title.coverUrl

  return <article className="collection-card source-card" data-catalog-url={title.url}>
    <div className={`collection-art color-${index % 4}${hasCover ? ' has-cover' : ''}`}>
      {hasCover
        ? <img className="collection-cover" src={title.coverUrl} alt="" loading="lazy" decoding="async" referrerPolicy="no-referrer" onError={() => setFailedCover(title.coverUrl)} />
        : <Shield size={76} strokeWidth={1} aria-hidden="true" />}
      <span className="collection-badge">ZOKAJ</span>
    </div>
    <div className="collection-detail source-card-detail">
      <h3 title={title.title}>{title.title}</h3>
      <button type="button" className="secondary" disabled={disabled} aria-busy={adding} onClick={onAdd}>{adding ? <LoaderCircle size={16} className="animate-spin" /> : <Plus size={16} />}{adding ? 'Adding…' : 'Add to library'}</button>
    </div>
  </article>
}
