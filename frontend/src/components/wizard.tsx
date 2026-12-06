import type { PropsWithChildren, ReactElement, ReactNode } from 'react'
import { createContext, Fragment, use, useCallback, useId, useLayoutEffect, useState } from 'react'
import { WizardMotion } from './wizard-motion'

type Actions = {
  primary?: ReactNode
  secondary?: ReactNode
}

const WizardActionsContext = createContext<((id: string, actions: Actions | null) => void) | null>(null)

/** Animates and scrolls the step body independently of its bottom actions. */
export function Wizard({ children, scene }: PropsWithChildren<{ scene: number }>): ReactElement {
  const [groups, setGroups] = useState(() => new Map<string, Actions>())
  const update = useCallback((id: string, actions: Actions | null) => {
    setGroups((current) => {
      if (actions === null && !current.has(id)) {
        return current
      }
      const next = new Map(current)
      if (actions === null) {
        next.delete(id)
      }
      else {
        next.set(id, actions)
      }
      return next
    })
  }, [])
  const actions = Array.from(groups)

  return (
    <WizardActionsContext value={update}>
      <div className="flex h-full min-h-0 flex-col">
        <div className="min-h-0 flex-1">
          <WizardMotion axis="horizontal" scene={scene}>{children}</WizardMotion>
        </div>
        {actions.length > 0 && (
          <footer data-wizard-actions className="shrink-0 border-t bg-background">
            <div className="mx-auto flex max-w-sm flex-wrap items-center gap-2 px-5 py-3">
              <div className="flex flex-wrap gap-2">
                {actions.map(([id, group]) => <Fragment key={id}>{group.secondary}</Fragment>)}
              </div>
              <div className="ml-auto flex flex-wrap justify-end gap-2">
                {actions.map(([id, group]) => <Fragment key={id}>{group.primary}</Fragment>)}
              </div>
            </div>
          </footer>
        )}
      </div>
    </WizardActionsContext>
  )
}

export function WizardActions({ primary, secondary }: Actions): null {
  const update = use(WizardActionsContext)
  const id = useId()
  if (update === null) {
    throw new Error('WizardActions must be inside Wizard')
  }
  useLayoutEffect(() => {
    return () => {
      update(id, null)
    }
  }, [id, update])
  useLayoutEffect(() => {
    update(id, { primary, secondary })
  }, [
    id,
    primary,
    secondary,
    update,
  ])
  return null
}
