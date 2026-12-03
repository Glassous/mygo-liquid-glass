import { useI18n } from '../i18n'
import { FeatureGlyph } from './Icons'
import { Reveal } from './Reveal'
import { SectionHeader } from './SectionHeader'

export function Features() {
  const { t } = useI18n()

  return (
    <section id="features" className="relative mx-auto max-w-[1240px] px-4 py-24 sm:px-6 lg:px-8 lg:py-32">
      <Reveal>
        <SectionHeader eyebrow={t.features.eyebrow} title={t.features.title} body={t.features.body} />
      </Reveal>

      <div className="mt-12 grid gap-4 sm:grid-cols-2 lg:mt-16 lg:grid-cols-3">
        {t.features.items.map((item, index) => (
          <Reveal key={item.title} delay={index * 70}>
            <md-card variant="outlined" className="feature-card h-full">
              <div className="feature-card-content flex h-full flex-col">
                <span className="feature-icon">
                  <FeatureGlyph name={item.icon} className="size-5" />
                </span>
                <h3 className="mt-5 text-[17px] font-semibold tracking-[-0.01em] text-ink">{item.title}</h3>
                <p className="mt-2.5 text-[13.5px] leading-6 text-muted">{item.body}</p>
              </div>
            </md-card>
          </Reveal>
        ))}
      </div>
    </section>
  )
}
