import type { ReactElement } from 'react'
import type { en } from '@/i18n/en'
import { Check } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Item, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@/components/ui/item'
import { WizardActions } from '@/components/wizard-actions'
import { WizardStep } from '@/components/wizard-step'

export function SignInSuccess({ provider, account, avatar, onFinish }: {
  provider: keyof typeof en.account.provider
  account: string
  avatar: string
  onFinish: () => void
}): ReactElement {
  const { t } = useTranslation()
  if (provider === 'microsoft') {
    return (
      <WizardStep
        title={t('account.microsoft.successTitle')}
        description={t('account.microsoft.successDescription')}
        focusTitle
      >
        <ItemGroup>
          <Item variant="muted" role="listitem">
            <Avatar size="lg" aria-hidden="true" className="overflow-hidden rounded-md after:rounded-md">
              {avatar !== '' && (
                <AvatarImage
                  src={`data:image/png;base64,${avatar}`}
                  alt=""
                  className="rounded-none [image-rendering:pixelated]"
                />
              )}
              <AvatarFallback className="rounded-none">{account.slice(0, 2).toUpperCase()}</AvatarFallback>
            </Avatar>
            <ItemContent>
              <ItemTitle>{account}</ItemTitle>
              <ItemDescription>{t('account.microsoft.accountLabel')}</ItemDescription>
            </ItemContent>
          </Item>
        </ItemGroup>
        <WizardActions primary={<Button type="button" onClick={onFinish}>{t('account.finish')}</Button>} />
      </WizardStep>
    )
  }
  return (
    <WizardStep
      title={t('account.success')}
      description={t('account.successAccount', { name: account, provider: t(`account.provider.${provider}`) })}
      icon={<Check />}
      focusTitle
    >
      <WizardActions primary={<Button type="button" onClick={onFinish}>{t('account.finish')}</Button>} />
    </WizardStep>
  )
}
