export interface Video {
  id: string
  title: string
  series: string
  kind: 'episode' | 'movie'
  path: string
  position: number
  duration: number
  favorite: boolean
  watched: boolean
  lastPlayed: number
  source: 'local' | 'zokaj'
  sourceUrl: string
  coverUrl: string
  summary: string
  metadataUrl: string
  releaseYear: number
  thumbnailUrl: string
}

export interface ZokajTitle { title: string; url: string; coverUrl: string }
export interface ZokajCatalog { titles: ZokajTitle[]; nextUrl: string }
export interface ZokajPlayback { pageUrl: string; embedUrl: string; thumbnailUrl: string }
export interface ImportResult { videos: Video[]; metadataWarning: string }

interface Backend {
  FetchMissingReleaseYears(): Promise<Video[]>
  ListVideos(): Promise<Video[]>
  DeleteCollection(series: string): Promise<void>
  SaveProgress(id: string, position: number, duration: number, completed: boolean): Promise<void>
  SetFavorite(id: string, value: boolean): Promise<void>
  SetWatched(id: string, value: boolean): Promise<void>
  MediaURL(id: string): Promise<string>
  BrowseZokaj(page: string): Promise<ZokajCatalog>
  SearchZokaj(query: string, refresh: boolean): Promise<ZokajCatalog>
  CollectionArtwork(series: string): Promise<string>
  ImportZokaj(page: string): Promise<ImportResult>
  OpenFandomPage(page: string): Promise<void>
  ZokajPlayback(id: string): Promise<ZokajPlayback>
  OpenZokajPage(page: string): Promise<void>
}

declare global {
  interface Window { go?: { main?: { App?: Backend } } }
}

export const backend = window.go?.main?.App
export const videoOrder = (a: Video, b: Video) =>
  a.series.localeCompare(b.series) || a.title.localeCompare(b.title, undefined, { numeric: true })
export const clock = (seconds: number) => {
  const value = Math.max(0, Math.floor(seconds))
  return `${Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`
}

export type CollectionSort = 'name-asc' | 'name-desc' | 'year-desc' | 'year-asc'
export function collectionYear(videos: Video[]): number {
  return videos.find(video => video.releaseYear > 0)?.releaseYear || 0
}
export function sortedCollections(videos: Video[], sort: CollectionSort): string[] {
  const years = new Map<string, number>()
  for (const video of videos) {
    if (!years.has(video.series) || video.releaseYear > 0) years.set(video.series, video.releaseYear || 0)
  }
  const byName = (a: string, b: string) => a.localeCompare(b, undefined, { numeric: true, sensitivity: 'base' })
  return [...years.keys()].sort((a, b) => {
    if (sort === 'name-asc') return byName(a, b)
    if (sort === 'name-desc') return byName(b, a)
    const first = years.get(a) || 0, second = years.get(b) || 0
    if (!first || !second) return (first ? -1 : second ? 1 : 0) || byName(a, b)
    return (sort === 'year-asc' ? first - second : second - first) || byName(a, b)
  })
}
