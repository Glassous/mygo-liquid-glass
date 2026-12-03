import { useI18n } from '../i18n'
import { ArrowUpRight } from './Icons'
import { CopyButton } from './Md3e'
import { Reveal } from './Reveal'
import { SectionHeader } from './SectionHeader'

const snippet = `highlight := liquidglass.DefaultHighlight()
shadow := liquidglass.DefaultShadow()

el := ui.Row(c).
    Size(180, 48).
    Radius(24).
    Material(liquidglass.Glass{
        Shape:     liquidglass.CapsuleShape(),
        Effects:   liquidglass.DefaultEffects(),
        Highlight: &highlight,
        Shadow:    &shadow,
        Surface:   ui.RGBA(255, 255, 255, 0.18),
    })`

const porting = 'https://github.com/Glassous/mygo-liquid-glass/blob/main/docs/porting.md'

function escapeHtml(text: string) {
  return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

function highlightGo(code: string) {
  return escapeHtml(code)
    .replace(/\b(liquidglass|ui)\b/g, '<span class="tok-pkg">$1</span>')
    .replace(/\b(Glass|Highlight|Shadow|Effects|Shape|Surface)\b/g, '<span class="tok-type">$1</span>')
    .replace(
      /\b(DefaultHighlight|DefaultShadow|CapsuleShape|DefaultEffects|Row|Size|Radius|Material|RGBA)\b/g,
      '<span class="tok-fn">$1</span>',
    )
    .replace(/\b(\d+(?:\.\d+)?)\b/g, '<span class="tok-num">$1</span>')
    .replace(/(&amp;|:=)/g, '<span class="tok-op">$1</span>')
}

export function QuickStart() {
  const { t } = useI18n()
  const lines = snippet.split('\n')

  return (
    <section id="quickstart" className="relative mx-auto max-w-[1240px] px-4 py-24 sm:px-6 lg:px-8 lg:py-32">
      <Reveal>
        <SectionHeader eyebrow={t.code.eyebrow} title={t.code.title} body={t.code.body} />
      </Reveal>

      <div className="mt-12 grid gap-10 lg:mt-16 lg:grid-cols-[0.82fr_1.18fr] lg:items-start">
        <Reveal delay={80}>
          <div>
            <p className="eyebrow">{t.code.installLabel}</p>
            <div className="install-box mt-4">
              <code>{t.code.install}</code>
              <CopyButton
                text={t.code.install}
                label={t.code.copy}
                copiedLabel={t.code.copied}
                variant="text"
                className="shrink-0"
              />
            </div>
            <p className="mt-4 text-[12px] leading-5 text-muted/80">{t.code.snippetNote}</p>

            <div className="mt-8 flex flex-wrap items-center gap-3">
              <md-button variant="outlined" size="s" href={porting} target="_blank">
                <span className="inline-flex items-center gap-1.5">
                  {t.code.docs}
                  <ArrowUpRight className="size-3.5" />
                </span>
              </md-button>
              <span className="text-[11px] uppercase tracking-[0.14em] text-muted/60">Apache-2.0</span>
            </div>
          </div>
        </Reveal>

        <Reveal delay={150}>
          <div className="code-shell">
            <div className="code-head">
              <span className="flex items-center gap-2">
                <span className="size-2 rounded-full bg-mint/80" />
                <span className="font-mono text-[11px] text-muted">{t.code.snippetLabel}</span>
              </span>
              <CopyButton
                text={snippet}
                label={t.code.copy}
                copiedLabel={t.code.copied}
                variant="text"
                className="shrink-0"
              />
            </div>
            <div className="code-body">
              <div className="code-gutter" aria-hidden>
                {lines.map((_, i) => (
                  <span key={i}>{i + 1}</span>
                ))}
              </div>
              <pre className="code-pre">
                <code dangerouslySetInnerHTML={{ __html: highlightGo(snippet) }} />
              </pre>
            </div>
          </div>
        </Reveal>
      </div>
    </section>
  )
}
