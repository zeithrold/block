import type { ReactElement } from 'react'
import { Outlet } from '@tanstack/react-router'
import { AppBar } from './app-bar'

export function AppShell(): ReactElement {
  return (
    <div className="flex h-dvh min-h-0 flex-col">
      <AppBar />
      <main className="flex-1 overflow-auto">
        <Outlet />
      </main>
    </div>
  )
}
