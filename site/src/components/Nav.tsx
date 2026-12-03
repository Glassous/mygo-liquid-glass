import { useEffect, useState } from 'react'
import { useI18n } from '../i18n'
import { GitHubIcon, LogoMark } from './Icons'
import { LanguageSwitch } from './Md3e'

const repo = 'https://github.com/Glassous/mygo-liquid-glass'

export function Nav() {
  const { t } = useI18n()
  const [scrolled, setScrolled] = useState(false)

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 16)
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [])

  return (
    <header
      className={`fixed inset-x-0 top-0 z-50 transition-colors duration-300 ${
        scrolled ? 'border-b border-white/[0.07] bg-night/70 backdrop-blur-2xl' : 'border-b border-transparent'
      }`}
    >
      <div className="mx-auto flex h-16 max-w-[1240px] items-center gap-3 px-4 sm:px-6 lg:px-8">
        <a href="#top" className="group flex shrink-0 items-center gap-3" aria-label="mygo-liquid-glass">
          <LogoMark className="size-9 rounded-[11px] shadow-[0_0_30px_-8px_rgba(125,243,211,.7)] transition-transform duration-300 group-hover:rotate-3" />
          <span className="hidden leading-tight sm:block">
            <span className="block text-[14px] font-semibold tracking-[-0.01em] text-ink">mygo-liquid-glass</span>
            <span className="block text-[9px] font-medium uppercase tracking-[0.2em] text-muted">native for MyGo</span>
          </span>
        </a>

        <nav className="ml-6 hidden items-center gap-1 md:flex" aria-label="Primary">
          <a className="nav-link" href="#features">
            {t.nav.features}
          </a>
          <a className="nav-link" href="#showcase">
            {t.nav.gallery}
          </a>
          <a className="nav-link" href="#quickstart">
            {t.nav.start}
          </a>
        </nav>

        <div className="ml-auto flex items-center gap-2">
          <LanguageSwitch className="nav-lang" />
          <a
            className="grid size-10 place-items-center rounded-full border border-white/10 bg-white/[0.035] text-muted transition hover:border-white/20 hover:bg-white/[0.08] hover:text-ink"
            href={repo}
            target="_blank"
            rel="noreferrer"
            aria-label={t.nav.github}
          >
            <GitHubIcon className="size-4" />
          </a>
        </div>
      </div>
    </header>
  )
}
