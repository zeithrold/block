import type { PropsWithChildren, ReactElement, ReactNode } from 'react'
import { ArrowLeft } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'

type WizardStepProps = PropsWithChildren<{
  title: string
  description?: string
  icon?: ReactNode
  onBack?: () => void
  focusTitle?: boolean
}>

export function WizardStep(props: WizardStepProps): ReactElement {
  const { children, title, description, icon, onBack, focusTitle = false } = props
  const { t } = useTranslation()
  const headingRef = useRef<HTMLHeadingElement>(null)
  useEffect(() => {
    if (focusTitle) {
      headingRef.current?.focus()
    }
  }, [focusTitle, title])

  return (
    <section className="mx-auto w-full max-w-sm px-5 py-7 [overflow-wrap:anywhere]">
      {onBack === undefined
        ? null
        : (
            <Button type="button" variant="ghost" size="sm" onClick={onBack} className="-ms-2 mb-4">
              <ArrowLeft aria-hidden="true" />
              {t('common.back')}
            </Button>
          )}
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
      {children === undefined ? null : <div className="mt-6 space-y-4">{children}</div>}
    </section>
  )
}
