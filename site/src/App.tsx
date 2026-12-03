import { I18nProvider } from './i18n'
import { Backdrop } from './components/Backdrop'
import { Features } from './components/Features'
import { Footer } from './components/Footer'
import { Hero } from './components/Hero'
import { Nav } from './components/Nav'
import { QuickStart } from './components/QuickStart'
import { Showcase } from './components/Showcase'

export default function App() {
  return (
    <I18nProvider>
      <Backdrop />
      <Nav />
      <main>
        <Hero />
        <Features />
        <Showcase />
        <QuickStart />
      </main>
      <Footer />
    </I18nProvider>
  )
}
