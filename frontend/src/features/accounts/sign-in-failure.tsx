import type { ReactElement } from 'react'
import { CircleAlert } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { en } from '@/i18n/en'

function isFailureKind(value: string): value is keyof typeof en.failures {
  return Object.hasOwn(en.failures, value)
}

export function SignInFailure({ problem, card = false }: { problem: string, card?: boolean }): ReactElement {
  const { t } = useTranslation()
  const kind = isFailureKind(problem) ? problem : 'unknown'
  const reason = t(`failures.${kind}.reason`)
  const next = t(`failures.${kind}.next`)
  if (card) {
    return (
      <Alert variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertTitle>{t('account.failure')}</AlertTitle>
        <AlertDescription>
          <p>{reason}</p>
          <p>{next}</p>
        </AlertDescription>
      </Alert>
    )
  }
  return (
    <div role="alert" className="space-y-1.5 text-sm">
      <p className="font-medium text-destructive">{t('account.failure')}</p>
      <p>{reason}</p>
      <p className="text-muted-foreground">{next}</p>
    </div>
  )
}
