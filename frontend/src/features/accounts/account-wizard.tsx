import type { TFunction } from 'i18next'
import type { ReactElement } from 'react'
import type {
  SignInRequest,
  SignInStatus,
} from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import type { AuthlibStep, AuthorizationPrompt } from './use-sign-in-status'
import { AppWindow, Check, Server, UserPlus, UserRound } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ActionMenuList } from '@/components/action-menu-list'
import { Button } from '@/components/ui/button'
import { WizardMotion } from '@/components/wizard-motion'
import { WizardStep } from '@/components/wizard-step'
import { en } from '@/i18n/en'
import { Service } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import { AccountField, AuthlibCredentials } from './account-forms'
import { MicrosoftPrompt } from './microsoft-prompt'
import { SignInBusy } from './sign-in-busy'
import { useAccountAttempt } from './use-account-attempt'

const providers = [
  { id: 'microsoft', Icon: AppWindow },
  { id: 'authlib', Icon: Server },
  { id: 'offline', Icon: UserRound },
] as const
type Provider = (typeof providers)[number]['id']
type AccountAttempt = ReturnType<typeof useAccountAttempt>

const scenes = { choose: 0, signIn: 1, credentials: 2, profiles: 3, complete: 4 } as const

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
  const [provider, setProvider] = useState<Provider | null>(null)
  const attempt = useAccountAttempt()
  return (
    <WizardMotion axis="horizontal" scene={accountScene(provider, attempt)}>
      {provider === null
        ? <ProviderPicker onExit={onExit} onSelect={setProvider} />
        : (
            <ProviderWizard
              provider={provider}
              attempt={attempt}
              onBack={() => {
                attempt.reset()
                setProvider(null)
              }}
              onFinish={onExit}
            />
          )}
    </WizardMotion>
  )
}

function accountScene(provider: Provider | null, attempt: AccountAttempt): number {
  if (provider === null) {
    return scenes.choose
  }
  if (attempt.status.state === 'succeeded') {
    return scenes.complete
  }
  const kind = attempt.authlibStep?.kind
  return kind === undefined ? scenes.signIn : scenes[kind]
}

function ProviderPicker({ onExit, onSelect }: {
  onExit: () => void
  onSelect: (provider: Provider) => void
}): ReactElement {
  const { t } = useTranslation()
  const rows = providers.map(({ id, Icon }) => ({
    id,
    title: t(`account.provider.${id}`),
    icon: <Icon />,
    onSelect: () => { onSelect(id) },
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

function ProviderWizard({ provider, attempt, onBack, onFinish }: {
  provider: Provider
  attempt: AccountAttempt
  onBack: () => void
  onFinish: () => void
}): ReactElement {
  const { t } = useTranslation()
  const { id, status, busy, authlibStep } = attempt
  if (status.state === 'succeeded') {
    return <SignInSuccess provider={provider} account={status.account} onFinish={onFinish} />
  }

  const activeId = roundIsOver(status.state) ? null : id
  const title = authlibStep === null ? t(`account.${provider}.title`) : authlibHeading(t, authlibStep)
  const description = authlibStep?.kind === 'credentials' ? authlibStep.server?.url : undefined
  return (
    <WizardStep
      title={title}
      description={description}
      onBack={activeId === null && !busy ? onBack : undefined}
      focusTitle
    >
      <ProviderBody provider={provider} attempt={attempt} activeId={activeId} />
    </WizardStep>
  )
}

function ProviderBody({ provider, attempt, activeId }: {
  provider: Provider
  attempt: AccountAttempt
  activeId: number | null
}): ReactElement {
  const { authlibStep, status, busy, actionFailed, request, start } = attempt
  if (activeId !== null) {
    return <SignInProgress {...attempt} id={activeId} provider={provider} />
  }
  if (authlibStep !== null) {
    return <AuthlibRetry attempt={attempt} step={authlibStep} />
  }
  return (
    <SignInStart
      provider={provider}
      busy={busy}
      problem={actionFailed ? 'unknown' : status.problem}
      request={request}
      start={(options) => { start(provider, options) }}
    />
  )
}

function authlibHeading(t: TFunction, step: AuthlibStep): string {
  if (step.kind === 'profiles') {
    return t('account.authlib.profiles')
  }
  return step.server === null
    ? t('account.authlib.title')
    : t('account.authlib.serverTitle', { name: step.server.name })
}

function AuthlibRetry({ attempt, step }: { attempt: AccountAttempt, step: AuthlibStep }): ReactElement {
  const { t } = useTranslation()
  const { busy, request, start, status } = attempt
  if (busy) {
    return <SignInBusy provider="authlib" state={status.state} verifying={false} />
  }
  return (
    <>
      <SignInFailure problem={status.problem === '' ? 'unknown' : status.problem} />
      {request === null
        ? null
        : (
            <Button
              type="button"
              onClick={() => {
                start('authlib', { server: request.server }, { kind: 'credentials', server: step.server })
              }}
            >
              {t('common.retry')}
            </Button>
          )}
    </>
  )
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
  const { id, status, busy, actionFailed, readFailed, run, refresh } = props

  return (
    <>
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
    </>
  )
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
