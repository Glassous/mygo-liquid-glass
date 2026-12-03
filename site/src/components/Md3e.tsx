import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { useI18n } from '../i18n'
import { CheckIcon, CopyIcon } from './Icons'

const languageItems = ['English', '简体中文']

export function LanguageSwitch({ className = '' }: { className?: string }) {
  const { lang, setLang, t } = useI18n()
  const ref = useRef<HTMLElement | null>(null)

  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    el.setAttribute('items', JSON.stringify(languageItems))
    el.setAttribute('selected-index', lang === 'zh' ? '1' : '0')
    el.setAttribute('aria-label', t.nav.language)
  }, [lang, t.nav.language])

  useEffect(() => {
    const el = ref.current
    if (!el) return
    const onChange = (event: Event) => {
      const detail = (event as CustomEvent<{ selectedIndex?: number }>).detail
      if (detail?.selectedIndex === 1) setLang('zh')
      if (detail?.selectedIndex === 0) setLang('en')
    }
    el.addEventListener('change', onChange)
    return () => el.removeEventListener('change', onChange)
  }, [setLang])

  return <md-segmented-button ref={ref} className={`lang-switch ${className}`} />
}

export function GalleryTabs({
  labels,
  selected,
  onSelect,
  ariaLabel,
}: {
  labels: string[]
  selected: number
  onSelect: (index: number) => void
  ariaLabel: string
}) {
  const ref = useRef<HTMLElement | null>(null)

  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    el.setAttribute('tabs', JSON.stringify(labels.map((label) => ({ label }))))
    el.setAttribute('selected', String(selected))
    el.setAttribute('aria-label', ariaLabel)
    el.setAttribute('min-tab-width', '80')
    el.setAttribute('edge-padding', '8')
  }, [labels, selected, ariaLabel])

  useEffect(() => {
    const el = ref.current
    if (!el) return
    const onChange = (event: Event) => {
      const detail = (event as CustomEvent<{ index?: number }>).detail
      if (typeof detail?.index === 'number') onSelect(detail.index)
    }
    el.addEventListener('change', onChange)
    return () => el.removeEventListener('change', onChange)
  }, [onSelect])

  return <md-tabs ref={ref} variant="secondary" scrollable className="gallery-tabs" />
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    const area = document.createElement('textarea')
    area.value = text
    area.style.position = 'fixed'
    area.style.opacity = '0'
    document.body.appendChild(area)
    area.select()
    const ok = document.execCommand('copy')
    area.remove()
    return ok
  }
}

export function CopyButton({
  text,
  label,
  copiedLabel,
  className = '',
  variant = 'tonal',
}: {
  text: string
  label: string
  copiedLabel: string
  className?: string
  variant?: 'filled' | 'tonal' | 'outlined' | 'text'
}) {
  const ref = useRef<HTMLElement | null>(null)
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    const el = ref.current
    if (!el) return
    let timer = 0
    const onClick = async () => {
      const ok = await copyText(text)
      if (!ok) return
      setCopied(true)
      window.clearTimeout(timer)
      timer = window.setTimeout(() => setCopied(false), 1800)
    }
    el.addEventListener('click', onClick)
    return () => {
      el.removeEventListener('click', onClick)
      window.clearTimeout(timer)
    }
  }, [text])

  return (
    <md-button ref={ref} variant={variant} size="s" className={`copy-button ${className}`}>
      <span className="inline-flex items-center gap-1.5">
        {copied ? <CheckIcon className="size-3.5" /> : <CopyIcon className="size-3.5" />}
        {copied ? copiedLabel : label}
      </span>
    </md-button>
  )
}
