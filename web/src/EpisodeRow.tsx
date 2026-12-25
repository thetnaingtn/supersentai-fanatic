import { Check, ExternalLink, Heart, Play } from 'lucide-react'
import { clock } from './library'
import type { Video } from './library'

export default function EpisodeRow({ video, index, onPlay, onFavorite, onWatched, onSource }: {
  video: Video
  index: number
  onPlay: () => void
  onFavorite: () => void
  onWatched: () => void
  onSource: () => void
}) {
  return <div className="episode-row">
    <span className="episode-number">{String(index + 1).padStart(2, '0')}</span>
    <div className="episode-info">
      <button className="episode-title" onClick={onPlay}><span>{video.title}</span><small>{video.kind === 'movie' ? 'Movie' : 'Episode'} · {video.watched ? 'Watched' : video.position ? `Resume at ${clock(video.position)}` : video.source === 'zokaj' ? 'Watch on Zokaj' : 'Ready to watch'}</small></button>
      {video.metadataUrl && <button className="text-button episode-source" aria-label={`Open Fandom source for ${video.title}`} onClick={onSource}>RangerWiki · Fandom<ExternalLink size={11} /></button>}
    </div>
    <button className={`icon-button ${video.favorite ? 'is-favorite' : ''}`} aria-label={video.favorite ? `Unfavorite ${video.title}` : `Favorite ${video.title}`} onClick={onFavorite}><Heart size={18} fill={video.favorite ? 'currentColor' : 'none'} /></button>
    <button className={`icon-button ${video.watched ? 'is-watched' : ''}`} aria-label={video.watched ? `Mark ${video.title} unwatched` : `Mark ${video.title} watched`} onClick={onWatched}><Check size={19} /></button>
    <button className="play-button" aria-label={`Play ${video.title}`} onClick={onPlay}><Play size={15} fill="currentColor" /></button>
  </div>
}
