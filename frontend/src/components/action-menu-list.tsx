import type { ReactElement, ReactNode } from 'react'
import { Check, ChevronRight } from 'lucide-react'
import { Item, ItemGroup } from '@/components/ui/item'

type ActionMenuRow = {
  id: string
  title: string
  description?: string
  icon?: ReactNode
  completed?: boolean
  onSelect?: () => void
  disabled?: boolean
}

const rowStyle = 'min-h-12 flex-nowrap gap-3 border-0 px-3.5 text-start'
const buttonStyle = `${rowStyle} hover:bg-muted disabled:opacity-50 focus-visible:ring-inset`

function ActionRow({ row }: { row: ActionMenuRow }): ReactElement {
  const showChevron = row.onSelect !== undefined && row.completed !== true
  const contents = (
    <>
      {row.icon === undefined
        ? null
        : <span aria-hidden="true" className="text-muted-foreground [&_svg]:size-[18px]">{row.icon}</span>}
      <span className="flex min-w-0 flex-1 flex-col gap-0.5 [overflow-wrap:anywhere]">
        <span className="font-medium">{row.title}</span>
        {row.description === undefined
          ? null
          : <span className="text-xs leading-relaxed text-muted-foreground">{row.description}</span>}
      </span>
      {row.completed === true ? <Check aria-hidden="true" className="size-4 shrink-0 text-emerald-700" /> : null}
      {showChevron ? <ChevronRight aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" /> : null}
    </>
  )

  if (row.onSelect === undefined) {
    return <Item className={rowStyle}>{contents}</Item>
  }
  return (
    <Item asChild className={buttonStyle}>
      <button type="button" onClick={row.onSelect} disabled={row.disabled}>{contents}</button>
    </Item>
  )
}

export function ActionMenuList({ rows }: { rows: ActionMenuRow[] }): ReactElement {
  return (
    <ItemGroup className="gap-0 divide-y divide-border rounded-xl border border-border">
      {rows.map(row => <div key={row.id} role="listitem"><ActionRow row={row} /></div>)}
    </ItemGroup>
  )
}
