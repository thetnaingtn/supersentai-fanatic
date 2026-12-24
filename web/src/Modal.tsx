import { useEffect, useRef } from 'react'
import type { ReactNode } from 'react'

export default function Modal({ children, label, onClose, player = false, wide = false }: {
  children: ReactNode
  label: string
  onClose: () => void
  player?: boolean
  wide?: boolean
}) {
  const root = useRef<HTMLElement>(null)
  useEffect(() => {
    const previous = document.activeElement as HTMLElement | null
    const bodyOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const target = root.current?.querySelector<HTMLElement>('input, button, video[controls]')
    target?.focus()
    return () => {
      document.body.style.overflow = bodyOverflow
      previous?.focus()
    }
  }, [])

  return <div className={`modal-backdrop ${player ? 'player-backdrop' : ''}`}>
    <section ref={root} className={player ? 'player-dialog' : wide ? 'dialog source-dialog' : 'dialog'} role="dialog" aria-modal="true" aria-label={label} onKeyDown={e => {
      if (e.key === 'Escape') {
        e.stopPropagation()
        const video = root.current?.querySelector('video') as (HTMLVideoElement & { webkitDisplayingFullscreen?: boolean }) | null
        // Let WebKit exit content fullscreen before Escape closes the dialog.
        if (document.fullscreenElement || video?.webkitDisplayingFullscreen) return
        onClose()
      }
      if (e.key !== 'Tab') return
      const controls = root.current?.querySelectorAll<HTMLElement>('button:not(:disabled), input:not(:disabled), select, video[controls], iframe, [tabindex="0"]')
      if (!controls?.length) return
      const first = controls[0]
      const last = controls[controls.length - 1]
      if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus() }
      else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus() }
    }}>{children}</section>
  </div>
}
