import { useEffect, useState } from 'react'

const FRAMES = ['⡿', '⣟', '⣯', '⣷', '⣾', '⣽', '⣻', '⢿']
const FRAME_MS = 80

/** A retro braille spinner; decorative only, so assistive technology never hears the frames. */
export function Spinner() {
  const [frame, setFrame] = useState(0)

  useEffect(() => {
    if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return
    const id = window.setInterval(() => setFrame((n) => (n + 1) % FRAMES.length), FRAME_MS)
    return () => window.clearInterval(id)
  }, [])

  return (
    <span className="spinner" aria-hidden="true">
      {FRAMES[frame]}
    </span>
  )
}
