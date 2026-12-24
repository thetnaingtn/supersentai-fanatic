import { useEffect, useState } from 'react'
import { ArrowLeft, ArrowRight, ExternalLink, Globe, LoaderCircle, Plus, RefreshCw, Search, Shield, X } from 'lucide-react'
import Modal from './Modal'
import { backend } from './library'
import type { Video, ZokajCatalog } from './library'

interface CatalogRequest {
  query: string
  pages: string[]
  refresh: boolean
}

export default function ZokajBrowser({ onClose, onImported }: {
  onClose: () => void
  onImported: (videos: Video[]) => void
}) {
  const [catalog, setCatalog] = useState<ZokajCatalog>({ titles: [], nextUrl: '' })
  const [request, setRequest] = useState<CatalogRequest>({ query: '', pages: [''], refresh: false })
  const [search, setSearch] = useState('')
  const [loading, setLoading] = useState(!!backend)
  const [importing, setImporting] = useState('')
  const [addingLink, setAddingLink] = useState(false)
  const [error, setError] = useState('')
  const [importError, setImportError] = useState('')
  const [url, setURL] = useState('')
  const { query, pages } = request

  useEffect(() => {
    if (!backend) return
    let cancelled = false
    const result = request.query
      ? backend.SearchZokaj(request.query, request.refresh)
      : backend.BrowseZokaj(request.pages[request.pages.length - 1])
    result.then(result => {
      if (!cancelled) setCatalog(result)
    }).catch(e => { if (!cancelled) setError(String(e)) }).finally(() => { if (!cancelled) setLoading(false) })
    return () => { cancelled = true }
  }, [request])

  function load(next: CatalogRequest) {
    setLoading(true)
    setError('')
    setImportError('')
    setCatalog({ titles: [], nextUrl: '' })
    setRequest(next)
  }

  function clearSearch() {
    setSearch('')
    load({ query: '', pages: [''], refresh: false })
  }

  async function add(address: string, fromLink = false) {
    const link = address.trim()
    if (!backend || importing || !link) return
    setImporting(link)
    setAddingLink(fromLink)
    setImportError('')
    try { onImported(await backend.ImportZokaj(link)) }
    catch (e) { setImportError(String(e)) }
    finally { setImporting(''); setAddingLink(false) }
  }

  return <Modal label="Browse Zokaj" wide onClose={() => { if (!importing) onClose() }}>
    <header className="source-heading"><div><p className="eyebrow">ONLINE SOURCE</p><h2><Globe size={23} />Discover on Zokaj</h2></div><button className="icon-button" aria-label="Close Zokaj browser" disabled={!!importing} onClick={onClose}><X size={22} /></button></header>
    <p className="muted">Find your next Super Sentai series and add it to your library.</p>
    <form className="source-search-form" role="search" aria-label="Search Zokaj" onSubmit={e => { e.preventDefault(); load({ query: search.trim(), pages: [''], refresh: false }) }}>
      <label htmlFor="zokaj-search">Search Super Sentai</label>
      <div className="source-search-controls"><div className="source-search-input"><Search size={18} /><input id="zokaj-search" type="search" value={search} onChange={e => setSearch(e.target.value)} placeholder="Search a title, e.g. Gokaiger…" maxLength={200} disabled={!!importing} /></div><button className="primary" disabled={!backend || loading || !!importing || !search.trim()}><Search size={16} />Search</button>{(search || query) && <button type="button" className="text-button" disabled={!!importing} onClick={clearSearch}>Clear</button>}</div>
    </form>
    <form className="source-url-form" onSubmit={e => { e.preventDefault(); void add(url, true) }}><label htmlFor="zokaj-url">Have a series or movie link?</label><div><input id="zokaj-url" type="url" value={url} onChange={e => setURL(e.target.value)} placeholder="https://zokaj.com/series-name.html" required disabled={!!importing} /><button type="submit" className="primary" aria-busy={addingLink} disabled={!backend || !!importing || !url.trim()}>{addingLink ? <LoaderCircle size={17} className="animate-spin" /> : <Plus size={17} />}{addingLink ? 'Adding…' : 'Add'}</button></div></form>
    <div className="section-heading"><h2>{query ? `Results for “${query}”` : 'Super Sentai catalog'}</h2><button className="text-button" disabled={loading || !!importing} onClick={() => load({ ...request, refresh: true })}><RefreshCw size={14} />Refresh</button></div>
    {error && <div role="alert" className="error-banner">{error}</div>}
    {importError && <div role="alert" className="error-banner">{importError}</div>}
    <div aria-live="polite" aria-busy={loading}>
      {loading ? <div className="source-loading">{query ? 'Searching the Super Sentai catalog…' : 'Loading Zokaj…'}</div> : !error && !catalog.titles.length ? <div className="source-loading"><h3>No titles found{query ? ` for “${query}”` : ''}.</h3><p className="muted">Try another name or a shorter part of the title.</p></div> : <>
        {query && !error && <p className="muted source-result-count">{catalog.titles.length} {catalog.titles.length === 1 ? 'title' : 'titles'} found</p>}
        <div className="source-grid">{catalog.titles.map(title => <article className="source-card" key={title.url}><Shield size={30} strokeWidth={1.3} /><h3>{title.title}</h3><button className="secondary" disabled={!!importing} onClick={() => void add(title.url)}><Plus size={16} />{importing === title.url ? 'Adding…' : 'Add to library'}</button></article>)}</div>
      </>}
    </div>
    <footer className="source-footer">{query ? <button className="text-button" disabled={!!importing} onClick={clearSearch}><ArrowLeft size={15} />Back to catalog</button> : <div><button className="text-button" disabled={pages.length < 2 || loading || !!importing} onClick={() => load({ query: '', pages: pages.slice(0, -1), refresh: false })}><ArrowLeft size={15} />Previous</button><button className="text-button" disabled={!catalog.nextUrl || loading || !!importing} onClick={() => load({ query: '', pages: [...pages, catalog.nextUrl], refresh: false })}>Next page<ArrowRight size={15} /></button></div>}<button className="text-button" onClick={() => { backend?.OpenZokajPage('https://zokaj.com/super-sentai').catch(e => setError(String(e))) }}>Visit Zokaj<ExternalLink size={14} /></button></footer>
  </Modal>
}
