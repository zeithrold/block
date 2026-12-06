import type {
  SignInRequest,
  SignInStatus,
} from '@bindings/desktop'
import type { TFunction } from 'i18next'
import type { ReactElement } from 'react'
import type { AuthlibStep, AuthorizationPrompt } from './use-sign-in-status'
import { Service } from '@bindings/desktop'
import { AppWindow, Server, UserPlus, UserRound } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ActionMenuList } from '@/components/action-menu-list'
import { Button } from '@/components/ui/button'
import { WizardActions, WizardLayout } from '@/components/wizard-actions'
import { WizardMotion } from '@/components/wizard-motion'
import { WizardStep } from '@/components/wizard-step'
import { AccountField, AuthlibCredentials } from './account-forms'
import { MicrosoftPrompt } from './microsoft-prompt'
import { MicrosoftStart } from './microsoft-start'
import { MicrosoftTrace } from './microsoft-trace'
import { SignInBusy } from './sign-in-busy'
import { SignInFailure } from './sign-in-failure'
import { SignInSuccess } from './sign-in-success'
import { useAccountAttempt } from './use-account-attempt'

const providers = [
  { id: 'microsoft', Icon: AppWindow },
  { id: 'authlib', Icon: Server },
  { id: 'offline', Icon: UserRound },
] as const
type Provider = (typeof providers)[number]['id']
type AccountAttempt = ReturnType<typeof useAccountAttempt>

const scenes = { choose: 0, signIn: 1, credentials: 2, profiles: 3, complete: 4 } as const

export function AccountWizard({ onExit }: { onExit: () => void }): ReactElement {
  const [provider, setProvider] = useState<Provider | null>(null)
  const attempt = useAccountAttempt()
  const cancelled = provider === 'microsoft' && attempt.status.state === 'cancelled' && !attempt.busy
  const selected = cancelled ? null : provider
  return (
    <WizardLayout>
      <WizardMotion axis="horizontal" scene={accountScene(selected, attempt)}>
        {selected === null
          ? (
              <ProviderPicker
                onExit={onExit}
                onSelect={(choice) => {
                  attempt.reset()
                  setProvider(choice)
                  if (choice === 'microsoft') {
                    attempt.start(choice, {})
                  }
                }}
              />
            )
          : (
              <ProviderWizard
                provider={selected}
                attempt={attempt}
                onBack={() => {
                  attempt.reset()
                  setProvider(null)
                }}
                onFinish={onExit}
              />
            )}
      </WizardMotion>
    </WizardLayout>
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
    return <SignInSuccess provider={provider} account={status.account} avatar={status.avatar} onFinish={onFinish} />
  }

  const activeId = roundIsOver(status.state) ? null : id
  const authorization = provider === 'microsoft' && activeId !== null ? attempt.authorization : null
  const heading = providerHeading(t, provider, authlibStep, authorization)
  const back = activeId === null
    ? onBack
    : () => {
        attempt.run(async () => await Service.CancelSignIn(activeId))
      }
  return (
    <WizardStep
      {...heading}
      onBack={activeId === null || status.canCancel ? back : undefined}
      backDisabled={busy}
      focusTitle
    >
      <ProviderBody provider={provider} attempt={attempt} activeId={activeId} />
    </WizardStep>
  )
}

function providerHeading(
  t: TFunction,
  provider: Provider,
  authlibStep: AuthlibStep | null,
  authorization: AuthorizationPrompt | null,
) {
  if (authorization !== null) {
    return authorization.userCode === ''
      ? { title: t('account.microsoft.browserTitle'), description: t('account.microsoft.browserInstructions') }
      : { title: t('account.microsoft.deviceTitle'), description: t('account.microsoft.deviceInstructions') }
  }
  return {
    title: authlibStep === null ? t(`account.${provider}.title`) : authlibHeading(t, authlibStep),
    description: authlibStep?.kind === 'credentials' ? authlibStep.server?.url : undefined,
  }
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
  const problem = actionFailed ? 'unknown' : status.problem
  if (provider === 'microsoft') {
    return (
      <MicrosoftStart
        busy={busy}
        problem={problem}
        step={status.microsoftStep}
        request={request}
        start={(deviceCode) => { start(provider, { deviceCode }) }}
      />
    )
  }
  if (authlibStep !== null) {
    return <AuthlibRetry attempt={attempt} step={authlibStep} />
  }
  return (
    <SignInStart
      provider={provider}
      busy={busy}
      problem={problem}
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
            <WizardActions primary={(
              <Button
                type="button"
                onClick={() => {
                  start('authlib', { server: request.server }, { kind: 'credentials', server: step.server })
                }}
              >
                {t('common.retry')}
              </Button>
            )}
            />
          )}
    </>
  )
}

function SignInStart({ provider, busy, problem, request, start }: {
  provider: 'authlib' | 'offline'
  busy: boolean
  problem: string
  request: SignInRequest | null
  start: (options: Partial<SignInRequest>) => void
}): ReactElement {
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
  switchMicrosoftMethod: (deviceCode: boolean) => void
  run: (operation: () => Promise<unknown>) => void
  refresh: () => void
}

function SignInProgress(props: SignInProgressProps): ReactElement {
  const { t } = useTranslation()
  const { actionFailed, readFailed, refresh } = props

  return (
    <>
      <SignInStep {...props} />
      {actionFailed || readFailed ? <SignInFailure problem="unknown" card={props.provider === 'microsoft'} /> : null}
      {readFailed
        ? <WizardActions primary={<Button type="button" onClick={refresh}>{t('common.retry')}</Button>} />
        : null}
    </>
  )
}

function SignInStep(props: SignInProgressProps): ReactElement {
  const { id, provider, status, authorization, busy, run, switchMicrosoftMethod } = props
  const { server, profiles, state, requestId, verifying } = status
  if (status.microsoftStep > 0 && state !== 'cancelling') {
    return <MicrosoftTrace step={status.microsoftStep} state="running" />
  }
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
    return (
      <MicrosoftPrompt
        key={`${id}:${authorization.requestId}`}
        id={id}
        prompt={authorization}
        busy={busy}
        switchMethod={switchMicrosoftMethod}
      />
    )
  }
  return <SignInBusy provider={provider} state={state} verifying={verifying} />
}
