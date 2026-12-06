import type { LucideIcon } from 'lucide-react'
import type { PropsWithChildren, ReactElement } from 'react'
import { use, useId, useLayoutEffect } from 'react'
import { Button as IconButton } from '@/components/ui/button'
import { AppBarLeadingContext } from './app-bar-leading-context'

export function Container({ children }: PropsWithChildren): null {
  const update = use(AppBarLeadingContext)
  const id = useId()
  if (update === null) {
    throw new Error('AppBarLeading.Container must be inside AppShell')
  }

  // Keep the group registered while its children change so it retains its place in the stack.
  useLayoutEffect(() => {
    return () => {
      update(id, null)
    }
  }, [id, update])
  useLayoutEffect(() => {
    update(id, { children })
  }, [
    children,
    id,
    update,
  ])

  return null
}

type ButtonProps = {
  icon: LucideIcon
  label: string
  onClick: () => void
  disabled?: boolean
}

export function Button({ icon: Icon, label, onClick, disabled }: ButtonProps): ReactElement {
  return (
    <IconButton
      type="button"
      variant="ghost"
      size="icon"
      title={label}
      aria-label={label}
      onClick={onClick}
      disabled={disabled}
      className="focus-visible:ring-inset"
    >
      <Icon aria-hidden="true" className="size-4.5" strokeWidth={1.75} />
    </IconButton>
  )
}
