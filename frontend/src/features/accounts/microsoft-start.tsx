import type { SignInRequest } from '@bindings/desktop'
import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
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
  if (busy) {
    return <SignInBusy provider="microsoft" state="running" verifying={false} />
  }
  if (problem !== '') {
    const device = request?.deviceCode === true
    const switchFirst = problem === 'browser-callback' && !device
    const switchLabel = t(device ? 'account.microsoft.switchToBrowser' : 'account.microsoft.switchToDevice')
    return (
      <>
        {step > 0 ? <MicrosoftTrace step={step} state="failed" /> : null}
        <SignInFailure problem={problem} card />
        {problem === 'microsoft-config'
          ? null
          : (
              <div className="flex flex-wrap gap-2">
                <Button type="button" onClick={() => { start(switchFirst ? !device : device) }}>
                  {switchFirst ? switchLabel : t('common.retry')}
                </Button>
                <Button type="button" variant="outline" onClick={() => { start(switchFirst ? device : !device) }}>
                  {switchFirst ? t('common.retry') : switchLabel}
                </Button>
              </div>
            )}
      </>
    )
  }
  return (
    <div className="flex flex-wrap gap-2">
      <Button type="button" onClick={() => { start(false) }}>{t('account.microsoft.browser')}</Button>
      <Button type="button" variant="outline" onClick={() => { start(true) }}>{t('account.microsoft.device')}</Button>
    </div>
  )
}
