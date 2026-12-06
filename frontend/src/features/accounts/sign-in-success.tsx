import type { ReactElement, ReactNode } from 'react'
import type { en } from '@/i18n/en'
import { Check, Server } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Item, ItemContent, ItemDescription, ItemGroup, ItemMedia, ItemTitle } from '@/components/ui/item'
import { WizardActions } from '@/components/wizard'
import { WizardStep } from '@/components/wizard-step'

export function SignInSuccess({ provider, account, avatar, serverName, onFinish }: {
  provider: keyof typeof en.account.provider
  account: string
  avatar: string
  serverName?: string
  onFinish: () => void
}): ReactElement {
  const { t } = useTranslation()
  const actions = <WizardActions primary={<Button type="button" onClick={onFinish}>{t('account.finish')}</Button>} />
  if (provider === 'offline') {
    return (
      <WizardStep
        title={t('account.success')}
        description={t('account.successAccount', { name: account, provider: t('account.provider.offline') })}
        icon={<Check />}
        focusTitle
      >
        {actions}
      </WizardStep>
    )
  }

  const microsoft = provider === 'microsoft'
  const authlibLabel = serverName === undefined || serverName === '' ? t('account.provider.authlib') : serverName
  return (
    <WizardStep title={t('account.readyTitle')} description={t('account.readyDescription')} focusTitle>
      <AccountSummary
        name={account}
        description={microsoft ? t('account.microsoft.accountLabel') : authlibLabel}
        media={microsoft
          ? <SkinAvatar name={account} avatar={avatar} />
          : <ItemMedia variant="icon" aria-hidden="true"><Server /></ItemMedia>}
      />
      {actions}
    </WizardStep>
  )
}

function AccountSummary({ name, description, media }: {
  name: string
  description: string
  media: ReactNode
}): ReactElement {
  return (
    <ItemGroup>
      <Item variant="muted" role="listitem" className="flex-nowrap">
        {media}
        <ItemContent className="min-w-0">
          <ItemTitle>{name}</ItemTitle>
          <ItemDescription className="line-clamp-none">{description}</ItemDescription>
        </ItemContent>
      </Item>
    </ItemGroup>
  )
}

function SkinAvatar({ name, avatar }: { name: string, avatar: string }): ReactElement {
  return (
    <Avatar size="lg" aria-hidden="true" className="overflow-hidden rounded-md after:rounded-md">
      {avatar !== '' && (
        <AvatarImage
          src={`data:image/png;base64,${avatar}`}
          alt=""
          className="rounded-none [image-rendering:pixelated]"
        />
      )}
      <AvatarFallback className="rounded-none">{name.slice(0, 2).toUpperCase()}</AvatarFallback>
    </Avatar>
  )
}
