import { RouterProvider } from '@tanstack/react-router'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { router } from './app/router'
import { translationsReady } from './i18n/i18n'
import '@wailsio/runtime'
import './logging'
import './style.css'

const root = document.querySelector('#root')
if (root === null) {
  throw new Error('Missing application mount point')
}

void translationsReady.then(() => {
  createRoot(root).render(
    <StrictMode>
      <RouterProvider router={router} />
    </StrictMode>,
  )
}).catch(() => {
  // Bundled translations require no external service. Keep a visible fallback on startup failure.
  root.textContent = 'Block could not load its interface.'
})
