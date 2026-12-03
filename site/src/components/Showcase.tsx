import { useState } from 'react'
import { useI18n } from '../i18n'
import darkShot from '../assets/showcase/showcase-dark.jpg'
import lightShot from '../assets/showcase/showcase-light.jpg'
import mobileShot from '../assets/showcase/showcase-mobile.jpg'
import zhShot from '../assets/showcase/showcase-zh.jpg'
import { GalleryTabs } from './Md3e'
import { Reveal } from './Reveal'
import { SectionHeader } from './SectionHeader'

const shots = [
  { src: darkShot, mobile: false },
  { src: lightShot, mobile: false },
  { src: zhShot, mobile: false },
  { src: mobileShot, mobile: true },
]

export function Showcase() {
  const { t } = useI18n()
  const [active, setActive] = useState(0)
  const shot = shots[active]
  const meta = t.gallery.shots[active]

  return (
    <section id="showcase" className="relative mx-auto max-w-[1240px] px-4 py-24 sm:px-6 lg:px-8 lg:py-32">
      <Reveal>
        <SectionHeader eyebrow={t.gallery.eyebrow} title={t.gallery.title} body={t.gallery.body} />
      </Reveal>

      <Reveal delay={100}>
        <div className="showcase-stage mt-10 lg:mt-14">
          <div className="relative z-10 flex justify-center border-b border-white/[0.07] px-2 pb-1 sm:justify-start">
            <GalleryTabs
              labels={t.gallery.tabs}
              selected={active}
              onSelect={setActive}
              ariaLabel={t.gallery.eyebrow}
            />
          </div>

          <div className="relative flex justify-center overflow-hidden px-2 pb-2 pt-5 sm:px-5 sm:pb-5 sm:pt-7">
            <img
              src={shot.src}
              alt=""
              aria-hidden
              className="pointer-events-none absolute inset-0 h-full w-full scale-110 object-cover opacity-[0.14] blur-[50px] saturate-150"
            />
            <div className="pointer-events-none absolute inset-0 rounded-[26px] shadow-[inset_0_0_0_1px_rgba(255,255,255,.06)]" aria-hidden />

            <div
              className={`relative z-10 w-full transition-[max-width] duration-500 ${
                shot.mobile ? 'max-w-[336px]' : 'max-w-[1040px]'
              }`}
            >
              {shot.mobile ? (
                <div className="phone-shell">
                  <div className="phone-bar">
                    <span>9:41</span>
                    <span className="phone-island" />
                    <span className="flex items-center gap-1">
                      <i className="h-2 w-3 rounded-[2px] bg-current opacity-80" />
                      <i className="h-2 w-2 rounded-full bg-current opacity-60" />
                    </span>
                  </div>
                  <img
                    key={active}
                    src={shot.src}
                    alt={meta.alt}
                    className="shot-in block w-full rounded-[0_0_28px_28px]"
                  />
                </div>
              ) : (
                <div className="window-shell">
                  <div className="window-bar">
                    <span className="size-2.5 rounded-full bg-[#ff7ac8]/80" />
                    <span className="size-2.5 rounded-full bg-[#ffd479]/80" />
                    <span className="size-2.5 rounded-full bg-[#7df3d3]/80" />
                    <span className="ml-2 truncate text-[10px] font-medium uppercase tracking-[0.16em] text-white/50">
                      {meta.title} — Liquid Glass Lab
                    </span>
                    <span className="ml-auto hidden text-[9px] font-medium uppercase tracking-[0.14em] text-mint/80 sm:block">
                      MyGo · native
                    </span>
                  </div>
                  <img key={active} src={shot.src} alt={meta.alt} className="shot-in block w-full" />
                </div>
              )}
            </div>
          </div>

          <div className="relative z-10 flex flex-wrap items-center gap-x-4 gap-y-2 border-t border-white/[0.07] px-5 py-4">
            <p className="text-[13px] font-medium text-ink">{meta.title}</p>
            <span className="hidden h-3 w-px bg-white/15 sm:block" />
            <p className="text-[12px] text-muted">{meta.caption}</p>
            <p className="ml-auto text-[10px] uppercase tracking-[0.16em] text-muted/50">{t.gallery.note}</p>
          </div>
        </div>
      </Reveal>
    </section>
  )
}
