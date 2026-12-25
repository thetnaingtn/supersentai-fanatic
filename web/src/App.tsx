import { useEffect, useMemo, useRef, useState } from 'react'
import { ArrowLeft, ArrowRight, Check, ChevronRight, ExternalLink, Film, Globe, Heart, Library, LoaderCircle, Search, Shield, Trash2, X } from 'lucide-react'
import { backend, videoOrder, sortedCollections } from './library'
import type { Video, CollectionSort } from './library'
import Modal from './Modal'
import ZokajBrowser from './ZokajBrowser'
import CollectionCard from './CollectionCard'
import EpisodeRow from './EpisodeRow'
import ContinueWatchingCard from './ContinueWatchingCard'
import appIcon from './assets/sentai-fanatic-icon.png'

type View = 'library' | 'series' | 'favorites' | 'movies'

export default function App() {
  const [videos, setVideos] = useState<Video[]>([])
  const [view, setView] = useState<View>('library')
  const [sort, setSort] = useState<CollectionSort>('name-asc')
  const [fetchingYears, setFetchingYears] = useState(false)
  const [search, setSearch] = useState('')
  const [series, setSeries] = useState<string | null>(null)
  const [browsing, setBrowsing] = useState(false)
  const [pendingDelete, setPendingDelete] = useState<string | null>(null)
  const [deleting, setDeleting] = useState(false)
  const [deleteError, setDeleteError] = useState('')
  const [error, setError] = useState('')
  const [metadataNotice, setMetadataNotice] = useState('')
  const [loading, setLoading] = useState(!!backend)
  const [active, setActive] = useState<Video | null>(null)
  const [source, setSource] = useState('')
  const [playerError, setPlayerError] = useState('')
  const [resolving, setResolving] = useState(false)
  const player = useRef<HTMLVideoElement>(null)
  const writeQueue = useRef(Promise.resolve())
  const lastSaved = useRef(0)
  const request = useRef(0)
  const deleteInFlight = useRef(false)

  function askDelete(name: string) {
    setDeleteError('')
    setPendingDelete(name)
  }

  async function confirmDelete() {
    if (!backend || pendingDelete === null || deleteInFlight.current) return
    const name = pendingDelete
    deleteInFlight.current = true
    setDeleting(true)
    setDeleteError('')
    try {
      await writeQueue.current
      await backend.DeleteCollection(name)
      setVideos(items => items.filter(v => v.series !== name))
      if (series === name) setSeries(null)
      setPendingDelete(null)
    } catch (e) { setDeleteError(String(e)) }
    finally { deleteInFlight.current = false; setDeleting(false) }
  }

  useEffect(() => {
    if (!backend) return
    backend.ListVideos().then(setVideos).catch(e => setError(String(e))).finally(() => setLoading(false))
  }, [])

  function save(video: Video, position: number, duration: number, completed = false) {
    const api = backend
    if (!api || !Number.isFinite(duration) || duration <= 0) return
    const update = { position, duration, lastPlayed: Date.now() }
    setVideos(items => items.map(v => v.id === video.id ? { ...v, ...update, watched: completed || v.watched } : v))
    writeQueue.current = writeQueue.current.then(() => api.SaveProgress(video.id, position, duration, completed)).catch(e => setError(`Could not save progress: ${String(e)}`))
  }

  function flush() {
    const element = player.current
    if (active && active.source !== 'zokaj' && element && element.readyState >= 1) save(active, element.currentTime, element.duration, element.ended)
  }

  async function openVideo(video: Video) {
    if (!backend) return
    flush()
    const ticket = ++request.current
    setPlayerError('')
    if (video.source === 'zokaj') {
      setActive(video)
      setSource('')
      setResolving(true)
      try {
        const playback = await backend.ZokajPlayback(video.id)
        if (ticket !== request.current) return
        setSource(playback.embedUrl)
        setVideos(items => items.map(v => v.id === video.id ? { ...v, lastPlayed: Date.now(), thumbnailUrl: playback.thumbnailUrl || v.thumbnailUrl } : v))
        if (!playback.embedUrl) setPlayerError('No published player link was found. Open this episode on Zokaj to watch it there.')
      } catch (e) { if (ticket === request.current) setPlayerError(String(e)) }
      finally { if (ticket === request.current) setResolving(false) }
      return
    }
    setResolving(false)
    try {
      const url = await backend.MediaURL(video.id)
      if (ticket !== request.current) return
      setSource(url)
      setActive(video)
      lastSaved.current = Date.now()
    } catch (e) { setError(String(e)) }
  }

  function closePlayer() { flush(); request.current++; setActive(null); setSource(''); setPlayerError(''); setResolving(false) }

  async function favorite(video: Video) {
    if (!backend) return
    try {
      await backend.SetFavorite(video.id, !video.favorite)
      setVideos(items => items.map(v => v.id === video.id ? { ...v, favorite: !video.favorite } : v))
    } catch (e) { setError(String(e)) }
  }

  async function watched(video: Video) {
    if (!backend) return
    try {
      await writeQueue.current
      await backend.SetWatched(video.id, !video.watched)
      setVideos(items => items.map(v => v.id === video.id ? { ...v, watched: !video.watched, position: 0 } : v))
    } catch (e) { setError(String(e)) }
  }

  const ordered = useMemo(() => [...videos].sort(videoOrder), [videos])
  const filtered = ordered.filter(v =>
    (view !== 'favorites' || v.favorite) && (view !== 'movies' || v.kind === 'movie') && (view !== 'series' || v.kind === 'episode') &&
    (!series || v.series === series) && `${v.title} ${v.series}`.toLowerCase().includes(search.toLowerCase()))
  const collections = sortedCollections(filtered, sort)
  const seriesCount = new Set(videos.filter(v => v.kind === 'episode').map(v => v.series)).size
  const movieCount = new Set(videos.filter(v => v.kind === 'movie').map(v => v.series)).size
  const missingYears = videos.some(v => v.source === 'zokaj' && !v.releaseYear)

  function navigate(nextView: View) { setView(nextView); setSeries(null); setSearch('') }

  async function fetchMissingYears() {
    if (!backend || fetchingYears) return
    setFetchingYears(true)
    try { setVideos(await backend.FetchMissingReleaseYears()) }
    catch (e) {
      setError(String(e))
      try { setVideos(await backend.ListVideos()) } catch { /* Keep the current library if reload fails. */ }
    } finally { setFetchingYears(false) }
  }
  const recent = [...videos].filter(v => !v.watched && (v.position > 0 || v.source === 'zokaj' && v.lastPlayed > 0)).sort((a, b) => b.lastPlayed - a.lastPlayed)[0]
  const queue = active ? ordered.filter(v => v.series === active.series && v.kind === active.kind) : []
  const currentIndex = queue.findIndex(v => v.id === active?.id)
  const next = currentIndex >= 0 ? queue[currentIndex + 1] : undefined
  const deleteCount = videos.filter(v => v.series === pendingDelete).length
  const playerSummary = active?.summary || ''

  return <div className="app-shell">
    <aside className="sidebar" inert={browsing || !!active || pendingDelete !== null}>
      <a className="brand" href="#" onClick={e => { e.preventDefault(); setView('library'); setSeries(null) }}><img className="brand-icon" src={appIcon} alt="" width={43} height={43} /><span>SENTAI<span className="brand-sub">FANATIC</span></span></a>
      <p className="nav-label">YOUR SPACE</p>
      <nav aria-label="Main navigation">
        <button className={`nav-item ${view === 'library' ? 'selected' : ''}`} aria-current={view === 'library' ? 'page' : undefined} onClick={() => navigate('library')}><Library size={19} />My library<span>{new Set(videos.map(v => v.series)).size}</span></button>
        <div className="library-children" role="group" aria-label="My library">
          <button className={`nav-item ${view === 'series' ? 'selected' : ''}`} aria-current={view === 'series' ? 'page' : undefined} onClick={() => navigate('series')}><Library size={17} />Series<span>{seriesCount}</span></button>
          <button className={`nav-item ${view === 'movies' ? 'selected' : ''}`} aria-current={view === 'movies' ? 'page' : undefined} onClick={() => navigate('movies')}><Film size={17} />Movies<span>{movieCount}</span></button>
        </div>
        <button className={`nav-item ${view === 'favorites' ? 'selected' : ''}`} aria-current={view === 'favorites' ? 'page' : undefined} onClick={() => navigate('favorites')}><Heart size={19} />Favorites<span>{videos.filter(v => v.favorite).length}</span></button>
      </nav>
      <button className="nav-item source-nav" disabled={!backend} onClick={() => setBrowsing(true)}><Globe size={19} />Browse Zokaj</button>
      <div className="sidebar-bottom"><span className="status-dot" />Personal library<p>Your stories. Your pace.</p></div>
    </aside>
    <main className="main-content" inert={browsing || !!active || pendingDelete !== null}>
      <header className="topbar"><div className="breadcrumb">Your space <ChevronRight size={14} /><strong>{view === 'library' ? 'My library' : view === 'series' ? 'My library / Series' : view === 'movies' ? 'My library / Movies' : 'Favorites'}</strong></div><div className="search-box"><Search size={17} /><input aria-label="Search library" placeholder="Search your library…" value={search} onChange={e => setSearch(e.target.value)} /></div><span className="avatar">SF</span></header>
      <div className="page-content">
        {!backend && <div className="notice">Browser preview · Open the desktop app to browse Zokaj and watch your collections.</div>}
        {metadataNotice && <div role="status" className="notice metadata-notice">{metadataNotice}<button className="icon-button" aria-label="Dismiss metadata notice" onClick={() => setMetadataNotice('')}><X size={16} /></button></div>}
        {error && <div role="alert" className="error-banner">{error}<button aria-label="Dismiss error" onClick={() => setError('')}><X size={16} /></button></div>}
        <div className="page-heading"><div><p className="eyebrow">THE NEXT EPISODE IS WAITING</p><h1>{series || (view === 'library' ? 'Your Sentai universe.' : view === 'favorites' ? 'The ones you love.' : view === 'series' ? 'Your Sentai series.' : 'Make it a movie night.')}</h1><p className="muted">{videos.length ? `${seriesCount} series · ${movieCount} ${movieCount === 1 ? 'movie' : 'movies'} · All at your own pace.` : 'A home for your favorite teams, stories, and heroic moments.'}</p></div><div className="heading-actions"><button className="primary" disabled={!backend} onClick={() => setBrowsing(true)}><Globe size={17} />Browse Zokaj</button></div></div>
        {recent && view === 'library' && !series && !search && <ContinueWatchingCard key={recent.id} video={recent} collectionCover={videos.find(v => v.series === recent.series && v.coverUrl)?.coverUrl || ''} onPlay={() => void openVideo(recent)} />}
        <div className="section-heading"><h2>{series ? 'Episodes & movies' : view === 'favorites' ? 'Saved favorites' : view === 'series' ? 'Your series' : view === 'movies' ? 'Your movies' : 'Your collection'}<span className="count">{series ? filtered.length : collections.length}</span></h2>{series ? <span className="muted small">Episodes in order</span> : <div className="collection-controls">
          {missingYears && <button className="text-button" disabled={!backend || fetchingYears} onClick={() => void fetchMissingYears()}>{fetchingYears && <LoaderCircle size={14} className="animate-spin" />}{fetchingYears ? 'Fetching years…' : 'Fetch missing years'}</button>}
          <label className="collection-sort">Sort by<select value={sort} onChange={e => setSort(e.target.value as CollectionSort)}><option value="name-asc">Name: A–Z</option><option value="name-desc">Name: Z–A</option><option value="year-desc">Release year: newest</option><option value="year-asc">Release year: oldest</option></select></label>
        </div>}</div>
        {!series && sort.startsWith('year-') && <p className="muted small sort-note">Collections without a release year appear last.</p>}
        {series && <button className="text-button back" onClick={() => setSeries(null)}><ArrowLeft size={15} />All collections</button>}
        {loading ? <div className="empty-state"><p>Loading your library…</p></div> : !filtered.length ? <section className="empty-state"><div className="empty-art"><Film size={46} strokeWidth={1.2} /><span className="spark s1">✦</span><span className="spark s2">✦</span></div><h2>{search ? 'No matching videos' : view === 'favorites' ? 'Keep your favorites close.' : view === 'movies' ? 'Your movie nights start here.' : 'Every great team starts somewhere.'}</h2><p>{search ? 'Try another title or collection name.' : view === 'favorites' ? 'Tap the heart beside a video to find it here.' : 'Find a series on Zokaj, add it to your library, and start watching in order.'}</p>{!search && view !== 'favorites' && <button className="primary" disabled={!backend} onClick={() => setBrowsing(true)}><Globe size={18} />Browse Zokaj</button>}<span className="small muted">{view === 'favorites' ? 'Favorites stay in your library.' : 'Watch online without downloading video files.'}</span></section> : !series ? <div className="collection-grid">{collections.map((name, index) => <CollectionCard key={name} name={name} videos={filtered.filter(v => v.series === name)} index={index} onOpen={() => setSeries(name)} onDelete={() => askDelete(name)} />)}</div> : <div className="episode-list">{filtered.map((v, index) => <EpisodeRow key={v.id} video={v} index={index} onPlay={() => void openVideo(v)} onFavorite={() => void favorite(v)} onWatched={() => void watched(v)} onSource={() => { backend?.OpenFandomPage(v.metadataUrl).catch(e => setError(String(e))) }} />)}</div>}

        <footer className="page-footer"><Shield size={14} /><span>Made for your next adventure.</span><span>Sentai Fanatic · Personal edition</span></footer>
      </div>
    </main>
    {pendingDelete !== null && <Modal label="Delete collection?" onClose={() => { if (!deleteInFlight.current) setPendingDelete(null) }}>
      <Trash2 className="dialog-icon" size={30} />
      <h2>Delete collection?</h2>
      <p className="muted">Remove <strong className="delete-collection-name">{pendingDelete}</strong> and its {deleteCount} {deleteCount === 1 ? 'video' : 'videos'} from your library?</p>
      <p className="muted delete-explanation">Its favorites and watched status will also be removed. You can add the collection again from Zokaj.</p>
      {deleteError && <p role="alert" className="error-banner">{deleteError}</p>}
      <div className="confirmation-actions">
        <button type="button" className="secondary" disabled={deleting} onClick={() => setPendingDelete(null)}>Cancel</button>
        <button type="button" className="danger-button" disabled={deleting || !backend} aria-busy={deleting} onClick={() => void confirmDelete()}>{deleting ? <LoaderCircle size={16} className="animate-spin" /> : <Trash2 size={16} />}{deleting ? 'Deleting…' : 'Delete collection'}</button>
      </div>
    </Modal>}
    {browsing && <ZokajBrowser videos={videos} onClose={() => setBrowsing(false)} onImported={(items, warning) => { setVideos(items); setMetadataNotice(warning) }} />}

    {active && <Modal label="Video player" player onClose={closePlayer}>
      <header><div><p className="eyebrow">{active.series} · {active.source === 'zokaj' ? 'ZOKAJ' : 'LOCAL VIDEO'}</p><h2>{active.title}</h2></div><button className="icon-button" aria-label="Close player" onClick={closePlayer}><X size={24} /></button></header>
      {active.source === 'zokaj' ? <>
        {resolving && <div className="source-loading">Finding the published player…</div>}
        {source && <iframe key={active.id} className="online-player" src={source} title={`${active.series} — ${active.title}`} allow="autoplay; fullscreen; picture-in-picture" allowFullScreen sandbox="allow-scripts allow-same-origin allow-presentation" referrerPolicy="strict-origin-when-cross-origin" />}
        {playerError && <p role="alert" className="player-error">{playerError}</p>}
        <div className="online-player-tools"><button className="text-button" onClick={() => { backend?.OpenZokajPage(active.sourceUrl).catch(e => setPlayerError(String(e))) }}>Open on Zokaj<ExternalLink size={15} /></button><button className="secondary" onClick={() => void watched(videos.find(v => v.id === active.id) || active)}><Check size={16} />{videos.find(v => v.id === active.id)?.watched ? 'Mark unwatched' : 'Mark watched'}</button></div>
        <section className="player-summary" aria-label="Episode summary">
          <h3>Summary</h3>
          {playerSummary ? <p>{playerSummary}</p> : <p className="muted" role="status">No summary is saved for this episode. Re-add the collection to refresh its metadata.</p>}
          {active.metadataUrl && <button className="text-button episode-source" onClick={() => { backend?.OpenFandomPage(active.metadataUrl).catch(() => setPlayerError('The Fandom page could not be opened.')) }}>RangerWiki · Fandom<ExternalLink size={12} /></button>}
        </section>
      </> : <>
        <video key={active.id} ref={player} src={source} controls autoPlay playsInline onLoadedMetadata={e => { if (!active.watched) e.currentTarget.currentTime = Math.min(active.position, Math.max(0, e.currentTarget.duration - 1)) }} onTimeUpdate={e => { if (Date.now() - lastSaved.current >= 5000) { lastSaved.current = Date.now(); save(active, e.currentTarget.currentTime, e.currentTarget.duration) } }} onPause={flush} onSeeked={flush} onEnded={e => save(active, e.currentTarget.duration, e.currentTarget.duration, true)} onError={() => setPlayerError('This video could not be played. Check that the file still exists. For unsupported codecs, try an MP4 with H.264 video and AAC audio.')} />
        {playerError && <p role="alert" className="player-error">{playerError}</p>}
      </>}
      <footer><span className="muted small">{active.source === 'zokaj' ? 'The source player controls playback and may show ads. Mark episodes watched yourself; playback time cannot be read.' : 'Progress saves as you watch. Use the player menu for playback speed.'}</span>{next && <button className="secondary" onClick={() => void openVideo(next)}>Next {active.kind === 'movie' ? 'video' : 'episode'}<ArrowRight size={17} /></button>}</footer>
    </Modal>}

  </div>
}
