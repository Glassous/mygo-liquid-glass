import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import '@materialwebunofficial/md3e-web/components/md-button.js'
import '@materialwebunofficial/md3e-web/components/md-card.js'
import '@materialwebunofficial/md3e-web/components/md-segmented-button.js'
import '@materialwebunofficial/md3e-web/components/md-tabs.js'
import { bridgeMd3eForReact } from './lib/md3e-react'
import './index.css'
import App from './App'

bridgeMd3eForReact()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
