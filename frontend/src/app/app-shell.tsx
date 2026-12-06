import type { PropsWithChildren, ReactElement } from 'react'
import type { AppBarLeadingGroup } from './app-bar-leading-context'
import { useCallback, useState } from 'react'
import { Toaster } from '@/components/ui/toast'
import { AppBar } from './app-bar'
import { AppBarLeadingContext } from './app-bar-leading-context'

export function AppShell({ children }: PropsWithChildren): ReactElement {
  const [groups, setGroups] = useState(() => new Map<string, AppBarLeadingGroup>())
  const update = useCallback((id: string, group: AppBarLeadingGroup | null) => {
    setGroups((current) => {
      const next = new Map(current)
      if (group === null) {
        next.delete(id)
      }
      else {
        next.set(id, group)
      }
      return next
    })
  }, [])
  const leading = Array.from(groups.values()).at(-1)?.children

  return (
    <div className="flex h-dvh min-h-0 flex-col">
      <AppBar leading={leading} />
      <main className="flex-1 overflow-auto">
        <AppBarLeadingContext value={update}>{children}</AppBarLeadingContext>
      </main>
      <Toaster />
    </div>
  )
}
