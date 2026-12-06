import type { ReactElement, ReactNode, Ref } from 'react'
import type { en } from '@/i18n/en'
import { Check } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Item, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@/components/ui/item'
import { WizardActions } from '@/components/wizard'
import { WizardStep } from '@/components/wizard-step'
import { useVisibleAuthlibAvatar } from './use-visible-authlib-avatar'

export function SignInSuccess({ provider, account, avatar, serverName, attemptId, onFinish }: {
  provider: keyof typeof en.account.provider
  account: string
  avatar: string
  serverName?: string
  attemptId: number | null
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
        media={provider === 'authlib' && attemptId !== null
          ? <AuthlibSavedAvatar name={account} avatar={avatar} attemptId={attemptId} />
          : <SkinAvatar name={account} avatar={avatar} />}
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

function AuthlibSavedAvatar({ name, avatar, attemptId }: {
  name: string
  avatar: string
  attemptId: number
}): ReactElement {
  const { targetRef, skin } = useVisibleAuthlibAvatar(attemptId, undefined, avatar === '')
  return <SkinAvatar name={name} avatar={avatar === '' ? skin : avatar} avatarRef={targetRef} />
}

function SkinAvatar({ name, avatar, avatarRef }: {
  name: string
  avatar: string
  avatarRef?: Ref<HTMLSpanElement>
}): ReactElement {
  return (
    <Avatar ref={avatarRef} size="lg" aria-hidden="true" className="overflow-hidden rounded-md after:rounded-md">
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
