import type { PropsWithChildren, ReactElement, ReactNode } from 'react'
import { cn } from 'cn'
import { ArrowLeft } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import * as AppBarLeading from '@/app/app-bar-leading'

type WizardStepProps = PropsWithChildren<{
  title: string
  description?: string
  icon?: ReactNode
  onBack?: () => void
  backDisabled?: boolean
  focusTitle?: boolean
  scrollBody?: boolean
}>

const stepLayout = {
  page: {
    section: 'px-5 py-7',
    heading: undefined,
    body: 'mt-6 space-y-4',
    scrollMarker: undefined,
  },
  scroll: {
    section: 'flex h-full min-h-0 flex-col overflow-hidden pt-7',
    heading: 'shrink-0 px-5',
    body: 'mt-5 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto overscroll-contain px-5 pt-1 pb-7',
    scrollMarker: '',
  },
}

export function WizardStep(props: WizardStepProps): ReactElement {
  const { children, title, description, icon, onBack, backDisabled, focusTitle = false, scrollBody = false } = props
  const { t } = useTranslation()
  const layout = stepLayout[scrollBody ? 'scroll' : 'page']
  const headingRef = useRef<HTMLHeadingElement>(null)
  useEffect(() => {
    if (focusTitle) {
      headingRef.current?.focus({ preventScroll: true })
    }
  }, [focusTitle, title])

  return (
    <section className={cn('mx-auto w-full max-w-sm [overflow-wrap:anywhere]', layout.section)}>
      {onBack === undefined
        ? null
        : (
            <AppBarLeading.Container>
              <AppBarLeading.Button
                icon={ArrowLeft}
                label={t('common.back')}
                onClick={onBack}
                disabled={backDisabled}
              />
            </AppBarLeading.Container>
          )}
      <div className={layout.heading}>
        {icon === undefined
          ? null
          : (
              <div aria-hidden="true" className="mb-4 grid size-10 place-items-center rounded-xl border bg-muted/60">
                <span className="[&_svg]:size-5">{icon}</span>
              </div>
            )}
        <h1 ref={headingRef} tabIndex={-1} className="text-2xl leading-tight font-semibold tracking-tight outline-none">
          {title}
        </h1>
        {description === undefined ? null : <p className="mt-2 text-sm text-muted-foreground">{description}</p>}
      </div>
      {children === undefined
        ? null
        : (
            <div data-wizard-scroll={layout.scrollMarker} className={layout.body}>
              {children}
            </div>
          )}
    </section>
  )
}
