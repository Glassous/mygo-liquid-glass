import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'

export type Lang = 'en' | 'zh'

export type Dict = {
  meta: { title: string; description: string }
  nav: {
    features: string
    gallery: string
    start: string
    github: string
    language: string
  }
  hero: {
    eyebrow: string
    titleLead: string
    titleAccent: string
    body: string
    primary: string
    secondary: string
    meta: string
    caption: string
    live: string
    chips: string[]
    float: { blur: string; lens: string; dispersion: string }
  }
  features: {
    eyebrow: string
    title: string
    body: string
    items: { icon: FeatureIcon; title: string; body: string }[]
  }
  gallery: {
    eyebrow: string
    title: string
    body: string
    tabs: string[]
    note: string
    shots: { title: string; caption: string; alt: string }[]
  }
  code: {
    eyebrow: string
    title: string
    body: string
    install: string
    installLabel: string
    copy: string
    copied: string
    snippetLabel: string
    snippetNote: string
    docs: string
  }
  footer: {
    tagline: string
    product: string
    resources: string
    links: { features: string; gallery: string; start: string; github: string; readme: string; porting: string; license: string }
    credit: string
    copyright: string
  }
}

export type FeatureIcon = 'optics' | 'shader' | 'native' | 'layers' | 'controls' | 'tune'

const en: Dict = {
  meta: {
    title: 'mygo-liquid-glass — Native Liquid Glass for MyGo',
    description:
      'Reference-accurate liquid glass for MyGo: backdrop blur, circle-mapped refraction, chromatic dispersion and rim light. Pure Go, no cgo, no WebView.',
  },
  nav: {
    features: 'Features',
    gallery: 'Showcase',
    start: 'Quick start',
    github: 'GitHub',
    language: 'Language',
  },
  hero: {
    eyebrow: 'Native liquid glass · pure Go',
    titleLead: 'Glass that bends',
    titleAccent: 'the light behind it.',
    body:
      'A native MyGo port of AndroidLiquidGlass. Capture the backdrop, blur it, bend it at the rim, disperse the edges and light a hairline — on Metal, Direct3D 11, OpenGL, WebGL 2 and the CPU.',
    primary: 'Get the library',
    secondary: 'Explore the showcase',
    meta: 'Apache-2.0 · Go 1.27.3+ · No cgo · No WebView',
    caption: 'Liquid Glass Lab — the interactive showcase, rendered by MyGo.',
    live: 'Live capture',
    chips: ['Pure Go', 'Zero cgo', 'Zero WebView', 'One shader, five backends'],
    float: { blur: 'Blur', lens: 'Lens', dispersion: 'Dispersion' },
  },
  features: {
    eyebrow: 'Why native',
    title: 'Reference optics, without a\u00A0browser.',
    body:
      "The same backdrop-and-effects pipeline as Kyant's AndroidLiquidGlass, rebuilt in pure Go and tuned for MyGo's renderer.",
    items: [
      {
        icon: 'optics',
        title: 'Reference-accurate optics',
        body: 'Backdrop blur, circle-mapped refraction, optional depth and chromatic dispersion, matched to the reference implementation.',
      },
      {
        icon: 'shader',
        title: 'One shader, every backend',
        body: 'Kage shaders draw on Metal, Direct3D 11, OpenGL, WebGL 2 and the CPU fallback from one code path.',
      },
      {
        icon: 'native',
        title: 'Native by construction',
        body: 'Pure Go, no cgo, no WebView. One view tree for desktop windows and the browser.',
      },
      {
        icon: 'layers',
        title: 'Composable glass',
        body: 'Window, canvas and empty backdrops; tint, surface, rim highlights, drop shadows and inner shadows.',
      },
      {
        icon: 'controls',
        title: 'Ready-made controls',
        body: 'Buttons, toggles, sliders and bottom tabs with keyboard input, RTL mirroring and accessibility semantics.',
      },
      {
        icon: 'tune',
        title: 'Built to be tuned',
        body: 'The showcase exposes every parameter and copies the result as a ready-to-paste Go snippet.',
      },
    ],
  },
  gallery: {
    eyebrow: 'The showcase',
    title: 'Every parameter, live.',
    body:
      'Blur, lens reach, dispersion and rim light — tune them in the app and copy the result as Go. Switch language or theme without leaving the scene.',
    tabs: ['Dark', 'Light', '简体中文', 'Mobile'],
    note: 'Screenshots are captured from examples/showcase.',
    shots: [
      { title: 'Dark', caption: 'Aurora wallpaper · English UI', alt: 'Liquid Glass Lab in dark mode over an aurora wallpaper' },
      { title: 'Light', caption: 'Neon wallpaper · light theme', alt: 'Liquid Glass Lab in light theme over a neon retro wallpaper' },
      { title: '简体中文', caption: 'Ocean wallpaper · Chinese UI', alt: 'Liquid Glass Lab in Chinese over an ocean wallpaper' },
      { title: 'Mobile', caption: 'Retro wallpaper · narrow layout', alt: 'Liquid Glass Lab in a narrow mobile layout' },
    ],
  },
  code: {
    eyebrow: 'Quick start',
    title: 'Drop glass into any MyGo\u00A0view.',
    body:
      'A glass surface is a ui.Material: give an element a shape, a radius and the effects, and its children draw over the glass.',
    install: 'go get github.com/Glassous/mygo-liquid-glass',
    installLabel: 'Install',
    copy: 'Copy',
    copied: 'Copied',
    snippetLabel: 'glass.go',
    snippetNote: 'Requires Go 1.27.3+ and github.com/egoist/mygo.',
    docs: 'Read the porting notes',
  },
  footer: {
    tagline: 'Native liquid glass for MyGo. No cgo, no WebView, one shader everywhere.',
    product: 'Product',
    resources: 'Resources',
    links: {
      features: 'Features',
      gallery: 'Showcase',
      start: 'Quick start',
      github: 'GitHub',
      readme: 'README',
      porting: 'Porting notes',
      license: 'License',
    },
    credit:
      "Shader math and material composition are derived from Kyant's AndroidLiquidGlass (Apache-2.0). See the NOTICE file for details.",
    copyright: '© 2026 Glassous. Apache-2.0 licensed.',
  },
}

const zh: Dict = {
  meta: {
    title: 'mygo-liquid-glass — MyGo 原生液态玻璃',
    description:
      '为 MyGo 打造的原生液态玻璃：背景模糊、圆形映射折射、色散与边缘高光。纯 Go，无 cgo，无 WebView。',
  },
  nav: {
    features: '特性',
    gallery: '展示',
    start: '快速开始',
    github: 'GitHub',
    language: '语言',
  },
  hero: {
    eyebrow: '原生液态玻璃 · 纯 Go',
    titleLead: '让玻璃弯折',
    titleAccent: '背后的光。',
    body:
      'AndroidLiquidGlass 的原生 MyGo 移植。捕获背景、模糊、在边缘折射、让色散分开，再点亮一圈细线高光——运行在 Metal、Direct3D 11、OpenGL、WebGL 2 与 CPU 上。',
    primary: '获取组件库',
    secondary: '查看示范程序',
    meta: 'Apache-2.0 · Go 1.27.3+ · 无 cgo · 无 WebView',
    caption: '液态玻璃实验室——由 MyGo 渲染的交互式示范程序。',
    live: '实时截图',
    chips: ['纯 Go', '零 cgo', '零 WebView', '一套着色器，五种后端'],
    float: { blur: '模糊', lens: '折射', dispersion: '色散' },
  },
  features: {
    eyebrow: '为什么是原生',
    title: '参考级光学，无需浏览器。',
    body: '与 Kyant 的 AndroidLiquidGlass 相同的背景与效果管线，用纯 Go 重写，并为 MyGo 渲染器调校。',
    items: [
      {
        icon: 'optics',
        title: '精准复刻的光学',
        body: '背景模糊、圆形映射折射、可选深度与色散，参数与参考实现对齐。',
      },
      {
        icon: 'shader',
        title: '一套着色器，全部后端',
        body: 'Kage 着色器绘制在 Metal、Direct3D 11、OpenGL、WebGL 2 与 CPU 回退上，共享同一条代码路径。',
      },
      {
        icon: 'native',
        title: '生而原生',
        body: '纯 Go 实现，无 cgo、无 WebView；桌面窗口与浏览器共用同一套视图。',
      },
      {
        icon: 'layers',
        title: '可组合的玻璃',
        body: '窗口、画布与空背景；着色、表面、边缘高光、外阴影与内阴影。',
      },
      {
        icon: 'controls',
        title: '开箱即用的控件',
        body: '按钮、开关、滑杆与底部标签，支持键盘输入、RTL 镜像与无障碍语义。',
      },
      {
        icon: 'tune',
        title: '为调参而生',
        body: '示范程序开放全部参数，并把当前效果复制为可直接粘贴的 Go 代码。',
      },
    ],
  },
  gallery: {
    eyebrow: '示范程序',
    title: '每个参数，实时可见。',
    body: '在应用里调节模糊、折射范围、色散与边缘光，然后把结果复制为 Go 代码。无需离开场景即可切换语言与主题。',
    tabs: ['深色', '浅色', '简体中文', '移动端'],
    note: '截图来自 examples/showcase。',
    shots: [
      { title: '深色', caption: 'Aurora 壁纸 · 英文界面', alt: '深色模式下的液态玻璃实验室，Aurora 壁纸背景' },
      { title: '浅色', caption: 'Neon 壁纸 · 浅色主题', alt: '浅色主题下的液态玻璃实验室，Neon 复古壁纸背景' },
      { title: '简体中文', caption: 'Ocean 壁纸 · 中文界面', alt: '中文界面的液态玻璃实验室，海浪壁纸背景' },
      { title: '移动端', caption: 'Retro 壁纸 · 窄屏布局', alt: '窄屏移动端布局的液态玻璃实验室' },
    ],
  },
  code: {
    eyebrow: '快速开始',
    title: '把玻璃放进 MyGo 视图。',
    body: '玻璃表面就是一个 ui.Material：给元素一个形状、圆角与效果，子元素便绘制在玻璃之上。',
    install: 'go get github.com/Glassous/mygo-liquid-glass',
    installLabel: '安装',
    copy: '复制',
    copied: '已复制',
    snippetLabel: 'glass.go',
    snippetNote: '需要 Go 1.27.3+ 与 github.com/egoist/mygo。',
    docs: '阅读移植说明',
  },
  footer: {
    tagline: '为 MyGo 打造的原生液态玻璃。无 cgo、无 WebView，一套着色器运行在所有后端。',
    product: '产品',
    resources: '资源',
    links: {
      features: '特性',
      gallery: '展示',
      start: '快速开始',
      github: 'GitHub',
      readme: 'README',
      porting: '移植说明',
      license: '许可证',
    },
    credit: '着色器数学与材质组合源自 Kyant 的 AndroidLiquidGlass（Apache-2.0）。详见 NOTICE 文件。',
    copyright: '© 2026 Glassous。Apache-2.0 许可证。',
  },
}

const dictionaries: Record<Lang, Dict> = { en, zh }

type I18nValue = {
  lang: Lang
  t: Dict
  setLang: (lang: Lang) => void
}

const I18nContext = createContext<I18nValue | null>(null)

function initialLang(): Lang {
  const query = new URLSearchParams(window.location.search).get('lang')
  if (query === 'en' || query === 'zh') return query
  try {
    const saved = window.localStorage.getItem('lgg-lang')
    if (saved === 'en' || saved === 'zh') return saved
  } catch {
    // Storage can be unavailable; follow the browser instead.
  }
  return navigator.language.toLowerCase().startsWith('zh') ? 'zh' : 'en'
}

export function I18nProvider({ children }: { children: ReactNode }) {
  const [lang, setLang] = useState<Lang>(initialLang)
  const t = dictionaries[lang]

  useEffect(() => {
    document.documentElement.lang = lang === 'zh' ? 'zh-Hans' : 'en'
    document.title = t.meta.title
    const meta = document.querySelector<HTMLMetaElement>('meta[name="description"]')
    if (meta) meta.content = t.meta.description
    try {
      window.localStorage.setItem('lgg-lang', lang)
    } catch {
      // Keep the choice for this session when storage is unavailable.
    }
  }, [lang, t])

  const value = useMemo(() => ({ lang, t, setLang }), [lang, t])
  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}

export function useI18n(): I18nValue {
  const value = useContext(I18nContext)
  if (!value) throw new Error('useI18n must be used inside I18nProvider')
  return value
}
