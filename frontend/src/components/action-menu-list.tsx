import type { ReactElement, ReactNode } from 'react'
import { ArrowRight01Icon, ArrowUpRight01Icon, Tick02Icon } from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import { Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemMedia, ItemTitle } from '@/components/ui/item'

type ActionMenuRow = {
  id: string
  title: string
  description?: string
  icon?: ReactNode
  completed?: boolean
  onSelect?: () => void
  disabled?: boolean
  external?: boolean
}

function ActionRow({ row }: { row: ActionMenuRow }): ReactElement {
  const destination = row.external === true ? ArrowUpRight01Icon : ArrowRight01Icon
  const indicator = row.completed === true ? Tick02Icon : destination
  const render = row.onSelect === undefined
    ? undefined
    : <button type="button" onClick={row.onSelect} disabled={row.disabled} />
  return (
    <Item
      variant="muted"
      render={render}
      className="flex-nowrap text-start enabled:hover:bg-muted disabled:opacity-50"
    >
      {row.icon === undefined
        ? null
        : <ItemMedia variant="icon" aria-hidden="true">{row.icon}</ItemMedia>}
      <ItemContent className="min-w-0 [overflow-wrap:anywhere]">
        <ItemTitle>{row.title}</ItemTitle>
        {row.description === undefined
          ? null
          : <ItemDescription className="line-clamp-none">{row.description}</ItemDescription>}
      </ItemContent>
      {row.completed === true || row.onSelect !== undefined
        ? (
            <ItemActions className="shrink-0 text-muted-foreground" aria-hidden="true">
              <HugeiconsIcon icon={indicator} size={16} />
            </ItemActions>
          )
        : null}
    </Item>
  )
}

export function ActionMenuList({ rows }: { rows: ActionMenuRow[] }): ReactElement {
  return (
    <ItemGroup>
      {rows.map(row => <div key={row.id} role="listitem"><ActionRow row={row} /></div>)}
    </ItemGroup>
  )
}
