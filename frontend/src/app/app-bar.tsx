import type { ReactElement, ReactNode } from 'react'
import { getLogger } from '@logtape/logtape'
import { Window } from '@wailsio/runtime'
import { Minus, X } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import './app-bar.css'

const log = getLogger([
  'block',
  'frontend',
  'app-bar',
])

type AppBarProps = {
  leading?: ReactNode
}

export function AppBar({ leading }: AppBarProps): ReactElement {
  const { t } = useTranslation()

  return (
    <header className="app-bar">
      <div className="app-bar-leading">{leading}</div>
      <div className="app-bar-controls">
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
