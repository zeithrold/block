import type { SignInRequest } from '@bindings/desktop'
import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { WizardActions } from '@/components/wizard-actions'
import { MicrosoftTrace } from './microsoft-trace'
import { SignInBusy } from './sign-in-busy'
import { SignInFailure } from './sign-in-failure'

export function MicrosoftStart({ busy, problem, step, request, start }: {
  busy: boolean
  problem: string
  step: number
  request: SignInRequest | null
  start: (deviceCode: boolean) => void
}): ReactElement {
  const { t } = useTranslation()
  if (busy || problem === '') {
    return <SignInBusy provider="microsoft" state="running" verifying={false} />
  }
  const device = request?.deviceCode === true
  return (
    <>
      {step > 0 ? <MicrosoftTrace step={step} state="failed" /> : null}
      <SignInFailure problem={problem} card />
      {problem === 'microsoft-config'
        ? null
        : (
            <WizardActions primary={(
              <Button type="button" onClick={() => { start(device) }}>{t('common.retry')}</Button>
            )}
            />
          )}
    </>
  )
}
