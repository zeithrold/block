import type { ReactElement } from 'react'
import type { en } from '@/i18n/en'
import { Check } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { WizardStep } from '@/components/wizard-step'

import { MicrosoftTrace } from './microsoft-trace'

export function SignInSuccess({ provider, account, onFinish }: {
  provider: keyof typeof en.account.provider
  account: string
  onFinish: () => void
}): ReactElement {
  const { t } = useTranslation()
  return (
    <WizardStep
      title={t('account.success')}
      description={t('account.successAccount', { name: account, provider: t(`account.provider.${provider}`) })}
      icon={<Check />}
      focusTitle
    >
      {provider === 'microsoft' ? <MicrosoftTrace /> : null}
      <Button type="button" onClick={onFinish}>{t('account.finish')}</Button>
    </WizardStep>
  )
}
