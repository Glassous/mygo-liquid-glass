import type { FeatureIcon } from '../i18n'

type Props = { className?: string }

const base = {
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 1.6,
  strokeLinecap: 'round' as const,
  strokeLinejoin: 'round' as const,
  'aria-hidden': true,
}

export function FeatureGlyph({ name, className }: Props & { name: FeatureIcon }) {
  switch (name) {
    case 'optics':
      return (
        <svg {...base} className={className}>
          <circle cx="12" cy="12" r="3.4" />
          <path d="M4.6 8.2a8.4 8.4 0 0 0 0 7.6M19.4 8.2a8.4 8.4 0 0 1 0 7.6" />
          <path d="M2.4 10.4a11 11 0 0 0 0 3.2M21.6 10.4a11 11 0 0 1 0 3.2" />
          <path d="M12 4.5v2.2M12 17.3v2.2" />
        </svg>
      )
    case 'shader':
      return (
        <svg {...base} className={className}>
          <path d="M11 3.5l1.7 5.1 5.1 1.7-5.1 1.7L11 17.1l-1.7-5.1L4.2 10.3l5.1-1.7z" />
          <path d="M18 14.5l.8 2.4 2.4.8-2.4.8-.8 2.4-.8-2.4-2.4-.8 2.4-.8zM5.2 3.2l.5 1.5 1.5.5-1.5.5-.5 1.5-.5-1.5-1.5-.5 1.5-.5z" />
        </svg>
      )
    case 'native':
      return (
        <svg {...base} className={className}>
          <rect x="6.5" y="6.5" width="11" height="11" rx="2.4" />
          <rect x="9.6" y="9.6" width="4.8" height="4.8" rx="1" />
          <path d="M9 3.2v3.3M15 3.2v3.3M9 17.5v3.3M15 17.5v3.3M3.2 9h3.3M3.2 15h3.3M17.5 9h3.3M17.5 15h3.3" />
        </svg>
      )
    case 'layers':
      return (
        <svg {...base} className={className}>
          <path d="M12 3.2l8.6 4.4L12 12 3.4 7.6z" />
          <path d="M4.6 11.4l7.4 3.8 7.4-3.8M4.6 15.4l7.4 3.8 7.4-3.8" />
        </svg>
      )
    case 'controls':
      return (
        <svg {...base} className={className}>
          <path d="M4 7h10M18 7h2M4 12h4M12 12h8M4 17h7M15 17h5" />
          <circle cx="16" cy="7" r="2" />
          <circle cx="10" cy="12" r="2" />
          <circle cx="13" cy="17" r="2" />
        </svg>
      )
    case 'tune':
      return (
        <svg {...base} className={className}>
          <circle cx="12" cy="12" r="7.4" />
          <path d="M12 8.2V12l2.6 1.7" />
          <path d="M12 2.8v1.6M12 19.6v1.6M2.8 12h1.6M19.6 12h1.6" />
        </svg>
      )
  }
}

export function LogoMark({ className }: Props) {
  return (
    <svg viewBox="0 0 24 24" className={className} aria-hidden>
      <defs>
        <linearGradient id="lgg-logo" x1="3" y1="2" x2="21" y2="22" gradientUnits="userSpaceOnUse">
          <stop stopColor="#B9FFE9" />
          <stop offset=".52" stopColor="#7DF3D3" />
          <stop offset="1" stopColor="#8B7CFF" />
        </linearGradient>
      </defs>
      <rect x="1.5" y="1.5" width="21" height="21" rx="6" fill="url(#lgg-logo)" />
      <path
        d="M12 4.4c.5 4.3 3.3 7.1 7.6 7.6-4.3.5-7.1 3.3-7.6 7.6-.5-4.3-3.3-7.1-7.6-7.6 4.3-.5 7.1-3.3 7.6-7.6Z"
        fill="#07120F"
        fillOpacity=".82"
      />
    </svg>
  )
}

export function ArrowRight({ className }: Props) {
  return (
    <svg {...base} className={className} strokeWidth={1.8}>
      <path d="M4.5 12h15M13 5.5l6.5 6.5-6.5 6.5" />
    </svg>
  )
}

export function ArrowUpRight({ className }: Props) {
  return (
    <svg {...base} className={className} strokeWidth={1.8}>
      <path d="M7 17L17 7M9 7h8v8" />
    </svg>
  )
}

export function GitHubIcon({ className }: Props) {
  return (
    <svg viewBox="0 0 24 24" className={className} fill="currentColor" aria-hidden>
      <path d="M12 2C6.48 2 2 6.58 2 12.26c0 4.52 2.87 8.35 6.84 9.7.5.1.68-.22.68-.49 0-.24-.01-.87-.01-1.71-2.78.62-3.37-1.37-3.37-1.37-.45-1.18-1.11-1.5-1.11-1.5-.9-.63.07-.62.07-.62 1 .07 1.53 1.05 1.53 1.05.89 1.56 2.34 1.11 2.91.85.09-.66.35-1.11.63-1.36-2.22-.26-4.56-1.14-4.56-5.06 0-1.12.39-2.03 1.03-2.75-.1-.26-.45-1.3.1-2.71 0 0 .84-.28 2.75 1.05A9.38 9.38 0 0 1 12 6.84c.85 0 1.71.12 2.51.34 1.91-1.33 2.75-1.05 2.75-1.05.55 1.41.2 2.45.1 2.71.64.72 1.03 1.63 1.03 2.75 0 3.93-2.34 4.79-4.57 5.05.36.32.68.94.68 1.9 0 1.37-.01 2.47-.01 2.81 0 .27.18.6.69.49A10.28 10.28 0 0 0 22 12.26C22 6.58 17.52 2 12 2Z" />
    </svg>
  )
}

export function CopyIcon({ className }: Props) {
  return (
    <svg {...base} className={className}>
      <rect x="8.5" y="8.5" width="10" height="11" rx="2" />
      <path d="M15.5 5.5h-9a2 2 0 0 0-2 2v9" />
    </svg>
  )
}

export function CheckIcon({ className }: Props) {
  return (
    <svg {...base} className={className} strokeWidth={2}>
      <path d="M4.5 12.5l4.6 4.6L19.5 6.8" />
    </svg>
  )
}

export function PlayIcon({ className }: Props) {
  return (
    <svg viewBox="0 0 24 24" className={className} fill="currentColor" aria-hidden>
      <path d="M8.2 5.4a1 1 0 0 1 1.53-.85l9.2 6.6a1 1 0 0 1 0 1.7l-9.2 6.6a1 1 0 0 1-1.53-.85V5.4Z" />
    </svg>
  )
}

export function Sparkle({ className }: Props) {
  return (
    <svg viewBox="0 0 24 24" className={className} fill="currentColor" aria-hidden>
      <path d="M12 2.6c.55 5.1 4.3 8.85 9.4 9.4-5.1.55-8.85 4.3-9.4 9.4-.55-5.1-4.3-8.85-9.4-9.4 5.1-.55 8.85-4.3 9.4-9.4Z" />
    </svg>
  )
}
