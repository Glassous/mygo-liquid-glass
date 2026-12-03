import { useI18n } from '../i18n'
import { GitHubIcon, LogoMark } from './Icons'

const repo = 'https://github.com/Glassous/mygo-liquid-glass'

export function Footer() {
  const { t } = useI18n()

  return (
    <footer className="relative border-t border-white/[0.07]">
      <div className="pointer-events-none absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-mint/40 to-transparent" aria-hidden />
      <div className="mx-auto max-w-[1240px] px-4 py-16 sm:px-6 lg:px-8">
        <div className="grid gap-12 lg:grid-cols-[1.5fr_.7fr_.7fr]">
          <div>
            <a href="#top" className="inline-flex items-center gap-3">
              <LogoMark className="size-10 rounded-xl" />
              <span>
                <span className="block text-[15px] font-semibold tracking-[-0.01em]">mygo-liquid-glass</span>
                <span className="block text-[10px] uppercase tracking-[0.18em] text-muted">native for MyGo</span>
              </span>
            </a>
            <p className="mt-5 max-w-sm text-[13px] leading-6 text-muted">{t.footer.tagline}</p>
            <a
              className="mt-5 inline-flex items-center gap-2 text-[12px] text-muted transition hover:text-ink"
              href={repo}
              target="_blank"
              rel="noreferrer"
            >
              <GitHubIcon className="size-4" />
              {t.footer.links.github}
            </a>
          </div>

          <div>
            <p className="footer-heading">{t.footer.product}</p>
            <ul className="mt-4 space-y-3 text-[13px] text-muted">
              <li>
                <a className="footer-link" href="#features">
                  {t.footer.links.features}
                </a>
              </li>
              <li>
                <a className="footer-link" href="#showcase">
                  {t.footer.links.gallery}
                </a>
              </li>
              <li>
                <a className="footer-link" href="#quickstart">
                  {t.footer.links.start}
                </a>
              </li>
            </ul>
          </div>

          <div>
            <p className="footer-heading">{t.footer.resources}</p>
            <ul className="mt-4 space-y-3 text-[13px] text-muted">
              <li>
                <a className="footer-link" href={`${repo}#readme`} target="_blank" rel="noreferrer">
                  {t.footer.links.readme}
                </a>
              </li>
              <li>
                <a className="footer-link" href={`${repo}/blob/main/docs/porting.md`} target="_blank" rel="noreferrer">
                  {t.footer.links.porting}
                </a>
              </li>
              <li>
                <a className="footer-link" href={`${repo}/blob/main/LICENSE`} target="_blank" rel="noreferrer">
                  {t.footer.links.license}
                </a>
              </li>
            </ul>
          </div>
        </div>

        <div className="mt-14 flex flex-col gap-3 border-t border-white/[0.07] pt-6 text-[11px] leading-5 text-muted/60 sm:flex-row sm:items-center">
          <p>{t.footer.copyright}</p>
          <p className="sm:ml-auto sm:text-right">{t.footer.credit}</p>
        </div>
      </div>
    </footer>
  )
}
