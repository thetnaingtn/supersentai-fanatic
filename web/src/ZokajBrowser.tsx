import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { ArrowLeft, ExternalLink, Globe, LoaderCircle, Plus, RefreshCw, Search, X } from 'lucide-react'
import Modal from './Modal'
import ZokajCatalogCard from './ZokajCatalogCard'
import { backend } from './library'
import type { Video, ZokajCatalog } from './library'

interface CatalogRequest {
  query: string
  refresh: boolean
}

function collectionKey(address: string) {
  try {
    const url = new URL(address)
    return `${url.hostname.replace(/^www\./, '')}${url.pathname.replace(/\/$/, '')}`
  } catch { return address }
}

function reduceMotion() {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

interface CardPosition { left: number; top: number }

function animateCard(card: HTMLElement, frames: Keyframe[], options: KeyframeAnimationOptions) {
  try { return card.animate(frames, options) }
  catch { return null }
}

export default function ZokajBrowser({ videos, onClose, onImported }: {
  videos: Video[]
  onClose: () => void
  onImported: (videos: Video[], metadataWarning: string) => void
}) {
  const [catalog, setCatalog] = useState<ZokajCatalog>({ titles: [], nextUrl: '' })
  const [request, setRequest] = useState<CatalogRequest>({ query: '', refresh: false })
  const [search, setSearch] = useState('')
  const [loading, setLoading] = useState(!!backend)
  const [loadingMore, setLoadingMore] = useState(false)
  const [moreError, setMoreError] = useState('')
  const [importing, setImporting] = useState('')
  const [addingLink, setAddingLink] = useState(false)
  const [error, setError] = useState('')
  const [importError, setImportError] = useState('')
  const [url, setURL] = useState('')
  const [addedNotice, setAddedNotice] = useState('')
  const [metadataWarning, setMetadataWarning] = useState('')
  const grid = useRef<HTMLDivElement>(null)
  const previousPositions = useRef<Map<string, CardPosition> | null>(null)
  const nextFocus = useRef<string | null>(null)
  const importInFlight = useRef(false)
  const sentinel = useRef<HTMLDivElement>(null)
  const generation = useRef(0)
  const moreInFlight = useRef(false)
  const loadedPages = useRef(new Set<string>())
  const activeRequest = useRef(request)
  const { query } = request
  const owned = useMemo(() => new Set(videos.filter(video => video.source === 'zokaj').map(video => collectionKey(video.sourceUrl))), [videos])
  const visibleTitles = useMemo(() => catalog.titles.filter(title => !owned.has(collectionKey(title.url))), [catalog.titles, owned])

  useLayoutEffect(() => {
    const positions = previousPositions.current
    previousPositions.current = null
    if (!positions || !grid.current) return
    const bounds = grid.current.getBoundingClientRect()
    for (const card of grid.current.querySelectorAll<HTMLElement>('[data-catalog-url]')) {
      const key = card.dataset.catalogUrl || ''
      const before = positions.get(key)
      if (before && !reduceMotion() && typeof card.animate === 'function') {
        const after = card.getBoundingClientRect()
        const x = before.left - (after.left - bounds.left)
        const y = before.top - (after.top - bounds.top)
        if (Math.abs(x) > 1 || Math.abs(y) > 1) {
          const base = getComputedStyle(card).transform
          animateCard(card, [
            { transform: `translate(${x}px, ${y}px)${base === 'none' ? '' : ` ${base}`}` },
            { transform: base },
          ], { duration: 320, easing: 'cubic-bezier(.2,.8,.2,1)' })
        }
      }
      if (key === nextFocus.current) card.querySelector<HTMLButtonElement>('button')?.focus({ preventScroll: true })
    }
    nextFocus.current = null
  }, [visibleTitles])

  useEffect(() => {
    if (!backend) return
    const current = ++generation.current
    const result = request.query
      ? backend.SearchZokaj(request.query, request.refresh)
      : backend.BrowseZokaj('')
    result.then(result => {
      if (generation.current === current) setCatalog(result)
    }).catch(e => { if (generation.current === current) setError(String(e)) })
      .finally(() => { if (generation.current === current) setLoading(false) })
    return () => { generation.current = current + 1 }
  }, [request])

  const loadMore = useCallback(async () => {
    const api = backend
    const page = catalog.nextUrl
    if (!api || !page || request.query || loading || importing || moreInFlight.current || activeRequest.current !== request || loadedPages.current.has(page)) return
    const current = generation.current
    moreInFlight.current = true
    setLoadingMore(true)
    setMoreError('')
    try {
      const result = await api.BrowseZokaj(page)
      if (generation.current !== current) return
      loadedPages.current.add(page)
      setCatalog(previous => {
        if (generation.current !== current) return previous
        const seen = new Set(previous.titles.map(title => title.url))
        const titles = [...previous.titles]
        for (const title of result.titles) {
          if (!seen.has(title.url)) { seen.add(title.url); titles.push(title) }
        }
        return { titles, nextUrl: loadedPages.current.has(result.nextUrl) ? '' : result.nextUrl }
      })
    } catch (e) {
      if (generation.current === current) setMoreError(String(e))
    } finally {
      if (generation.current === current) { moreInFlight.current = false; setLoadingMore(false) }
    }
  }, [catalog.nextUrl, request, loading, importing])

  useEffect(() => {
    const target = sentinel.current
    if (!target || loading || loadingMore || importing || moreError || query || !catalog.nextUrl || typeof IntersectionObserver === 'undefined') return
    const observer = new IntersectionObserver(entries => {
      if (entries.some(entry => entry.isIntersecting)) void loadMore()
    }, { root: target.closest('[role="dialog"]'), rootMargin: '0px 0px 240px 0px' })
    observer.observe(target)
    return () => observer.disconnect()
  }, [catalog.nextUrl, importing, loading, loadingMore, moreError, query, loadMore])

  function load(next: CatalogRequest) {
    // Invalidate an append immediately, before the new request's effect runs.
    generation.current++
    activeRequest.current = next
    moreInFlight.current = false
    loadedPages.current.clear()
    setLoading(true)
    setLoadingMore(false)
    setMoreError('')
    setError('')
    setImportError('')
    setAddedNotice('')
    setMetadataWarning('')
    setCatalog({ titles: [], nextUrl: '' })
    setRequest(next)
  }

  function clearSearch() {
    setSearch('')
    load({ query: '', refresh: false })
  }

  async function add(address: string, fromLink = false) {
    const link = address.trim()
    if (!backend || importInFlight.current || !link) return
    importInFlight.current = true
    setImporting(link)
    setAddingLink(fromLink)
    setImportError('')
    setAddedNotice('')
    setMetadataWarning('')
    try {
      const result = await backend.ImportZokaj(link)
      const key = collectionKey(link)
      const cards = Array.from(grid.current?.querySelectorAll<HTMLElement>('[data-catalog-url]') || [])
      const index = cards.findIndex(card => collectionKey(card.dataset.catalogUrl || '') === key)
      const selected = cards[index]
      if (selected?.contains(document.activeElement)) {
        nextFocus.current = cards[index + 1]?.dataset.catalogUrl || cards[index - 1]?.dataset.catalogUrl || null
      }
      if (selected && !reduceMotion() && typeof selected.animate === 'function') {
        const base = getComputedStyle(selected).transform
        const exit = animateCard(selected, [
          { opacity: 1, transform: base },
          { opacity: 0, transform: `${base === 'none' ? '' : `${base} `}scale(.94)` },
        ], { duration: 160, easing: 'ease-in', fill: 'forwards' })
        if (exit) await exit.finished.catch(() => undefined)
      }
      if (grid.current) {
        const bounds = grid.current.getBoundingClientRect()
        previousPositions.current = new Map(cards.map(card => {
          const rect = card.getBoundingClientRect()
          return [card.dataset.catalogUrl || '', { left: rect.left - bounds.left, top: rect.top - bounds.top }]
        }))
      }
      onImported(result.videos, result.metadataWarning)
      setAddedNotice(`Added ${catalog.titles.find(title => collectionKey(title.url) === key)?.title || 'collection'} to your library.`)
      setMetadataWarning(result.metadataWarning)
      if (fromLink) setURL('')
    }
    catch (e) { setImportError(String(e)) }
    finally { importInFlight.current = false; setImporting(''); setAddingLink(false) }
  }

  return <Modal label="Browse Zokaj" wide onClose={() => { if (!importing) onClose() }}>
    <header className="source-heading"><div><p className="eyebrow">ONLINE SOURCE</p><h2><Globe size={23} />Discover on Zokaj</h2></div><button className="icon-button" aria-label="Close Zokaj browser" disabled={!!importing} onClick={onClose}><X size={22} /></button></header>
    <p className="muted">Find your next Super Sentai series and add it to your library.</p>
    <form className="source-search-form" role="search" aria-label="Search Zokaj" onSubmit={e => { e.preventDefault(); load({ query: search.trim(), refresh: false }) }}>
      <label htmlFor="zokaj-search">Search Super Sentai</label>
      <div className="source-search-controls"><div className="source-search-input"><Search size={18} /><input id="zokaj-search" type="search" value={search} onChange={e => setSearch(e.target.value)} placeholder="Search a title, e.g. Gokaiger…" maxLength={200} disabled={!!importing} /></div><button className="primary" disabled={!backend || loading || !!importing || !search.trim()}><Search size={16} />Search</button>{(search || query) && <button type="button" className="text-button" disabled={!!importing} onClick={clearSearch}>Clear</button>}</div>
    </form>
    <form className="source-url-form" onSubmit={e => { e.preventDefault(); void add(url, true) }}><label htmlFor="zokaj-url">Have a series or movie link?</label><div><input id="zokaj-url" type="url" value={url} onChange={e => setURL(e.target.value)} placeholder="https://zokaj.com/series-name.html" required disabled={!!importing} /><button type="submit" className="primary" aria-busy={addingLink} disabled={!backend || !!importing || !url.trim()}>{addingLink ? <LoaderCircle size={17} className="animate-spin" /> : <Plus size={17} />}{addingLink ? 'Adding…' : 'Add'}</button></div></form>
    <div className="section-heading"><h2>{query ? `Results for “${query}”` : 'Super Sentai catalog'}</h2><button className="text-button" disabled={loading || !!importing} onClick={() => load({ ...request, refresh: true })}><RefreshCw size={14} />Refresh</button></div>
    {error && <div role="alert" className="error-banner">{error}</div>}
    {importError && <div role="alert" className="error-banner">{importError}</div>}
    <div aria-live="polite" aria-busy={loading || loadingMore}>
      {loading ? <div className="source-loading">{query ? 'Searching the Super Sentai catalog…' : 'Loading Zokaj…'}</div> : !error && !visibleTitles.length ? <div className="source-loading"><h3>{catalog.titles.length ? 'These titles are already in your collection.' : `No titles found${query ? ` for “${query}”` : ''}.`}</h3><p className="muted">{catalog.titles.length ? catalog.nextUrl ? 'Scroll down to discover more titles.' : 'Try another search to discover something new.' : 'Try another name or a shorter part of the title.'}</p></div> : <>
        {query && !error && <p className="muted source-result-count">{visibleTitles.length} {visibleTitles.length === 1 ? 'title' : 'titles'} available</p>}
        <div ref={grid} className="source-grid">{visibleTitles.map(title => <ZokajCatalogCard key={title.url} title={title} index={catalog.titles.indexOf(title)} adding={importing === title.url} disabled={!!importing} onAdd={() => void add(title.url)} />)}</div>
      </>}
    </div>
    <p className="sr-only" role="status">{addedNotice}</p>
    {metadataWarning && <div className="notice" role="status">{metadataWarning}</div>}
    {!query && !loading && !error && <>
      {loadingMore && <div className="source-load-more" role="status"><LoaderCircle size={17} className="animate-spin" />Loading more titles…</div>}
      {moreError && <div className="source-more-error" role="alert"><p>{moreError}</p><button type="button" className="secondary" disabled={!!importing} onClick={() => void loadMore()}><RefreshCw size={14} />Retry</button></div>}
      {catalog.nextUrl && <div ref={sentinel} className="source-scroll-sentinel" aria-hidden="true" />}
      {catalog.nextUrl && typeof IntersectionObserver === 'undefined' && <button type="button" className="secondary" disabled={loadingMore || !!importing} onClick={() => void loadMore()}>Load more titles</button>}
      {!catalog.nextUrl && catalog.titles.length > 0 && <p className="source-catalog-end muted" role="status">You’ve reached the end of the catalog.</p>}
    </>}
    <footer className="source-footer">{query ? <button className="text-button" disabled={!!importing} onClick={clearSearch}><ArrowLeft size={15} />Back to catalog</button> : <span className="muted small">{visibleTitles.length} {visibleTitles.length === 1 ? 'title' : 'titles'} available</span>}<button className="text-button" onClick={() => { backend?.OpenZokajPage('https://zokaj.com/super-sentai').catch(e => setError(String(e))) }}>Visit Zokaj<ExternalLink size={14} /></button></footer>
  </Modal>
}
