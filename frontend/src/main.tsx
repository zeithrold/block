import { RouterProvider } from '@tanstack/react-router'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { router } from './app/router'
import '@wailsio/runtime'
import './logging'
import './style.css'

const root = document.querySelector('#root')
if (root === null) {
  throw new Error('Missing application mount point')
}

createRoot(root).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>,
)
