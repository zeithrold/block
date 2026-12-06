import type { ReactElement, ReactNode } from 'react'
import { getLogger } from '@logtape/logtape'
import { Window } from '@wailsio/runtime'
import { Minus, X } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'

const log = getLogger([
  'block',
  'frontend',
  'app-bar',
])

type AppBarProps = {
  leading: ReactNode
}

export function AppBar({ leading }: AppBarProps): ReactElement {
  const { t } = useTranslation()

  return (
    <header
      className="relative grid h-14 shrink-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-2
        bg-background px-4 text-foreground select-none [--wails-draggable:drag]
        after:absolute after:inset-x-4 after:bottom-0 after:h-px after:bg-border"
    >
      <div className="flex max-w-full gap-2 justify-self-start overflow-x-auto
        [--wails-draggable:no-drag] [scrollbar-width:none]"
      >
        {leading}
      </div>
      <div className="flex gap-2 justify-self-end text-muted-foreground [--wails-draggable:no-drag]">
        <Button
          type="button"
          variant="ghost"
          size="icon"
          title={t('window.minimize')}
          aria-label={t('window.minimize')}
          onClick={() => {
            void Window.Minimise().catch(() => {
              log.error('Could not minimize the window', { event: 'window_minimize_failed' })
            })
          }}
        >
          <Minus className="size-4.5" strokeWidth={1.75} aria-hidden="true" />
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          title={t('window.close')}
          aria-label={t('window.close')}
          onClick={() => {
            void Window.Close().catch(() => {
              log.error('Could not close the window', { event: 'window_close_failed' })
            })
          }}
        >
          <X className="size-4.5" strokeWidth={1.75} aria-hidden="true" />
        </Button>
      </div>
    </header>
  )
}
