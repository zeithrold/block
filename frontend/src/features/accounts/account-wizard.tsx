import type { TFunction } from 'i18next'
import type { ReactElement } from 'react'
import type {
  SignInRequest,
  SignInServer,
  SignInStatus,
} from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import type { AuthorizationPrompt } from './use-sign-in-status'
import { AppWindow, Check, Server, UserPlus, UserRound } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ActionMenuList } from '@/components/action-menu-list'
import { Button } from '@/components/ui/button'
import { WizardStep } from '@/components/wizard-step'
import { en } from '@/i18n/en'
import { Service } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import { AccountField, AuthlibCredentials } from './account-forms'
import { MicrosoftPrompt } from './microsoft-prompt'
import { useAccountAttempt } from './use-account-attempt'

const providers = [
  { id: 'microsoft', Icon: AppWindow },
  { id: 'authlib', Icon: Server },
  { id: 'offline', Icon: UserRound },
] as const
type Provider = (typeof providers)[number]['id']

function isFailureKind(value: string): value is keyof typeof en.failures {
  return Object.hasOwn(en.failures, value)
}

function SignInFailure({ problem }: { problem: string }): ReactElement {
  const { t } = useTranslation()
  const kind = isFailureKind(problem) ? problem : 'unknown'
  return (
    <div role="alert" className="space-y-1.5 text-sm">
      <p className="font-medium text-destructive">{t('account.failure')}</p>
      <p>{t(`failures.${kind}.reason`)}</p>
      <p className="text-muted-foreground">{t(`failures.${kind}.next`)}</p>
    </div>
  )
}

export function AccountWizard({ onExit }: { onExit: () => void }): ReactElement {
  const { t } = useTranslation()
  const [provider, setProvider] = useState<Provider | null>(null)
  if (provider !== null) {
    return (
      <ProviderWizard
        provider={provider}
        onBack={() => { setProvider(null) }}
        onFinish={onExit}
      />
    )
  }

  const rows = providers.map(({ id, Icon }) => ({
    id,
    title: t(`account.provider.${id}`),
    icon: <Icon />,
    onSelect: () => { setProvider(id) },
  }))
  return (
    <WizardStep title={t('account.title')} icon={<UserPlus />} onBack={onExit} focusTitle>
      <ActionMenuList rows={rows} />
    </WizardStep>
  )
}

function roundIsOver(state: string | undefined): boolean {
  return state === 'failed' || state === 'blocked' || state === 'cancelled'
}

function ProviderWizard({ provider, onBack, onFinish }: {
  provider: Provider
  onBack: () => void
  onFinish: () => void
}): ReactElement {
  const { t } = useTranslation()
  const attempt = useAccountAttempt(provider)
  const { id, status, busy, actionFailed, request, start } = attempt

  if (status.state === 'succeeded') {
    return <SignInSuccess provider={provider} account={status.account} onFinish={onFinish} />
  }
  if (id === null || roundIsOver(status.state)) {
    return (
      <WizardStep title={t(`account.${provider}.title`)} onBack={busy ? undefined : onBack} focusTitle>
        <SignInStart
          provider={provider}
          busy={busy}
          problem={signInProblem(actionFailed, status)}
          request={request}
          start={start}
        />
      </WizardStep>
    )
  }
  return (
    <SignInProgress
      id={id}
      provider={provider}
      status={status}
      authorization={attempt.authorization}
      busy={busy}
      actionFailed={actionFailed}
      readFailed={attempt.readFailed}
      run={attempt.run}
      refresh={attempt.refresh}
    />
  )
}

function signInProblem(actionFailed: boolean, status: SignInStatus): string {
  return actionFailed ? 'unknown' : status.problem
}

function SignInSuccess({ provider, account, onFinish }: {
  provider: Provider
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
      <Button type="button" onClick={onFinish}>{t('account.finish')}</Button>
    </WizardStep>
  )
}

function SignInStart({ provider, busy, problem, request, start }: {
  provider: Provider
  busy: boolean
  problem: string
  request: SignInRequest | null
  start: (options: Partial<SignInRequest>) => void
}): ReactElement {
  const { t } = useTranslation()
  if (provider === 'microsoft') {
    return (
      <>
        {problem === '' ? null : <SignInFailure problem={problem} />}
        <div className="flex flex-wrap gap-2">
          <Button type="button" disabled={busy} onClick={() => { start({}) }}>
            {t('account.microsoft.browser')}
          </Button>
          <Button type="button" variant="outline" disabled={busy} onClick={() => { start({ deviceCode: true }) }}>
            {t('account.microsoft.device')}
          </Button>
        </div>
      </>
    )
  }
  const value = (provider === 'offline' ? request?.name : request?.server) ?? ''
  return (
    <>
      {problem === '' ? null : <SignInFailure problem={problem} />}
      <AccountField
        provider={provider}
        busy={busy}
        value={value}
        onSubmit={(input) => { start(provider === 'offline' ? { name: input } : { server: input }) }}
      />
    </>
  )
}

type SignInProgressProps = {
  id: number
  provider: Provider
  status: SignInStatus
  authorization: AuthorizationPrompt | null
  busy: boolean
  actionFailed: boolean
  readFailed: boolean
  run: (operation: () => Promise<unknown>) => void
  refresh: () => void
}

function SignInProgress(props: SignInProgressProps): ReactElement {
  const { t } = useTranslation()
  const { id, provider, status, busy, actionFailed, readFailed, run, refresh } = props
  const { server, profiles } = status
  const title = signInHeading(t, provider, server, profiles)

  return (
    <WizardStep title={title} description={server?.url} focusTitle>
      <SignInStep {...props} />
      {actionFailed || readFailed ? <SignInFailure problem="unknown" /> : null}
      {readFailed
        ? <Button type="button" variant="outline" onClick={refresh}>{t('common.retry')}</Button>
        : null}
      {!status.canCancel
        ? null
        : (
            <Button
              type="button"
              variant="ghost"
              disabled={busy}
              onClick={() => {
                run(async () => await Service.CancelSignIn(id))
              }}
            >
              {t('common.cancel')}
            </Button>
          )}
    </WizardStep>
  )
}

function signInHeading(
  t: TFunction,
  provider: Provider,
  server: SignInServer | null,
  profiles: string[] | null,
): string {
  if (server !== null) {
    return t('account.authlib.serverTitle', { name: server.name })
  }
  if (profiles !== null) {
    return t('account.authlib.profiles')
  }
  return t(`account.${provider}.title`)
}

function SignInStep({ id, provider, status, authorization, busy, run }: SignInProgressProps): ReactElement {
  const { server, profiles, state, requestId, verifying } = status
  if (server !== null) {
    return (
      <AuthlibCredentials
        key={requestId}
        server={server}
        busy={busy}
        onSubmit={(username, password) => {
          run(async () => await Service.SubmitSignInCredentials(id, requestId, username, password))
        }}
      />
    )
  }
  if (profiles !== null) {
    const rows = profiles.map((profile, index) => ({
      id: String(index),
      title: profile,
      disabled: busy,
      onSelect: () => { run(async () => await Service.SelectSignInProfile(id, requestId, index)) },
    }))
    return <ActionMenuList rows={rows} />
  }
  if (authorization !== null && !verifying && (state === 'running' || state === 'waiting-for-input')) {
    return <MicrosoftPrompt key={id} id={id} prompt={authorization} />
  }
  return <SignInBusy provider={provider} state={state} verifying={verifying} />
}

const progress = {
  microsoft: { prepare: 'account.microsoft.preparing', verify: 'account.microsoft.verifying' },
  authlib: { prepare: 'account.authlib.discovering', verify: 'account.authlib.verifying' },
  offline: { prepare: 'account.saving', verify: 'account.saving' },
} as const

function SignInBusy({ provider, state, verifying }: {
  provider: Provider
  state: string | undefined
  verifying: boolean
}): ReactElement {
  const { t } = useTranslation()
  const message = progress[provider]
  let key = verifying ? message.verify : message.prepare
  if (state === 'committing') {
    key = 'account.saving'
  }
  if (state === 'cancelling') {
    return <p role="status" className="text-sm text-muted-foreground">{t('account.cancelling')}</p>
  }
  return <p role="status" className="text-sm text-muted-foreground">{t(key)}</p>
}
