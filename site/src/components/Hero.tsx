import { useI18n } from '../i18n'
import darkShot from '../assets/showcase/showcase-dark.jpg'
import { ArrowRight, PlayIcon, Sparkle } from './Icons'

const repo = 'https://github.com/Glassous/mygo-liquid-glass'

export function Hero() {
  const { t } = useI18n()

  return (
    <section id="top" className="relative overflow-hidden pb-20 pt-28 sm:pt-32 lg:pb-28 lg:pt-40">
      <div className="pointer-events-none absolute inset-0 -z-10" aria-hidden>
        <img
          src={darkShot}
          alt=""
          className="absolute left-1/2 top-[-12%] h-[820px] w-[1280px] max-w-none -translate-x-1/2 object-cover opacity-[0.2] blur-[90px] saturate-150"
        />
        <div className="absolute inset-0 bg-[radial-gradient(ellipse_70%_60%_at_50%_-10%,rgba(139,124,255,.22),transparent_70%)]" />
        <div className="absolute inset-0 bg-[radial-gradient(ellipse_40%_40%_at_85%_20%,rgba(125,243,211,.10),transparent_70%)]" />
        <div className="absolute inset-0 bg-[radial-gradient(ellipse_46%_46%_at_10%_48%,rgba(139,124,255,.12),transparent_72%)]" />
        <div className="site-bg-grid opacity-60" />
        <div className="absolute inset-x-0 bottom-0 h-40 bg-gradient-to-b from-transparent to-night" />
      </div>

      <div className="mx-auto grid max-w-[1240px] items-center gap-14 px-4 sm:px-6 lg:grid-cols-[1.02fr_1.18fr] lg:gap-10 lg:px-8">
        <div className="hero-copy">
          <p className="eyebrow hero-rise" style={{ animationDelay: '40ms' }}>
            <span className="relative flex size-2">
              <span className="absolute inline-flex size-full animate-ping rounded-full bg-mint opacity-60" />
              <span className="relative inline-flex size-2 rounded-full bg-mint" />
            </span>
            {t.hero.eyebrow}
          </p>

          <h1
            className="display hero-rise mt-6 text-[clamp(2.7rem,4.4vw,4.4rem)] font-semibold leading-[0.96] tracking-[-0.05em]"
            style={{ animationDelay: '110ms' }}
          >
            {t.hero.titleLead}
            <br />
            <span className="hero-gradient-text">{t.hero.titleAccent}</span>
          </h1>

          <p
            className="hero-rise mt-7 max-w-[36rem] text-[15px] leading-[1.75] text-muted sm:text-base sm:leading-8"
            style={{ animationDelay: '180ms' }}
          >
            {t.hero.body}
          </p>

          <div className="hero-rise mt-8 flex flex-wrap items-center gap-3" style={{ animationDelay: '250ms' }}>
            <md-button variant="filled" size="m" href={repo} target="_blank" className="hero-cta">
              <span className="inline-flex items-center gap-2">
                {t.hero.primary}
                <ArrowRight className="size-4" />
              </span>
            </md-button>
            <a className="btn-secondary" href="#showcase">
              <PlayIcon className="size-3.5 text-mint" />
              {t.hero.secondary}
            </a>
          </div>

          <p className="hero-rise mt-6 text-[11px] font-medium uppercase tracking-[0.14em] text-muted/80" style={{ animationDelay: '310ms' }}>
            {t.hero.meta}
          </p>

          <div className="hero-rise mt-7 flex flex-wrap gap-2" style={{ animationDelay: '370ms' }}>
            {t.hero.chips.map((chip) => (
              <span key={chip} className="tech-pill">
                <Sparkle className="size-2.5 text-mint/80" />
                {chip}
              </span>
            ))}
          </div>
        </div>

        <div className="hero-shot hero-rise" style={{ animationDelay: '220ms' }}>
          <div className="hero-shot-glow" aria-hidden />
          <div className="shot-shell">
            <div className="flex items-center gap-2 px-3 py-2.5">
              <span className="size-2.5 rounded-full bg-[#ff7ac8]/80" />
              <span className="size-2.5 rounded-full bg-[#ffd479]/80" />
              <span className="size-2.5 rounded-full bg-[#7df3d3]/80" />
              <span className="ml-2 text-[10px] font-medium uppercase tracking-[0.18em] text-muted/80">
                Liquid Glass Lab
              </span>
              <span className="ml-auto inline-flex items-center gap-1.5 rounded-full border border-mint/20 bg-mint/[0.07] px-2 py-1 text-[9px] font-medium uppercase tracking-[0.12em] text-mint">
                <span className="size-1.5 rounded-full bg-mint shadow-[0_0_10px_rgba(125,243,211,.9)]" />
                {t.hero.live}
              </span>
            </div>
            <div className="px-2 pb-2">
              <img
                src={darkShot}
                width={1400}
                height={900}
                alt={t.gallery.shots[0].alt}
                className="block w-full rounded-[18px] border border-white/10 shadow-[0_20px_60px_-24px_rgba(0,0,0,.9)]"
              />
            </div>
          </div>

          <div className="float-chip right-[-10px] top-[24%] hidden xl:flex" style={{ animationDelay: '0ms' }}>
            <span>{t.hero.float.blur}</span>
            <b>2.0 dp</b>
          </div>
          <div className="float-chip left-[-18px] top-[58%] hidden xl:flex" style={{ animationDelay: '900ms' }}>
            <span>{t.hero.float.lens}</span>
            <b>24 dp</b>
          </div>
          <div className="float-chip bottom-[-16px] right-[16%] hidden lg:flex" style={{ animationDelay: '1800ms' }}>
            <span>{t.hero.float.dispersion}</span>
            <b>ON</b>
          </div>

          <p className="mt-4 px-1 text-[11px] leading-5 text-muted/70">{t.hero.caption}</p>
        </div>
      </div>
    </section>
  )
}
