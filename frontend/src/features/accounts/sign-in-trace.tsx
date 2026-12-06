import type { ReactElement } from 'react'
import { Loading03Icon, MultiplicationSignCircleIcon, Tick02Icon } from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import { useTranslation } from 'react-i18next'
import { Trace, TraceIcon, TraceLine, TraceTitle } from '@/components/ui/trace'

const microsoftSteps = [
  'xbox',
  'java',
  'profile',
  'save',
] as const
const authlibSteps = [
  'server',
  'credentials',
  'profile',
  'save',
] as const
const lineStatus = { done: undefined, running: 'running', failed: 'error' } as const
const icons = { done: Tick02Icon, running: Loading03Icon, failed: MultiplicationSignCircleIcon }

type TraceState = keyof typeof icons
type SignInTraceProps = { step: number, state: 'running' | 'failed' }

export function MicrosoftTrace({ step, state }: SignInTraceProps): ReactElement {
  const { t } = useTranslation()
  return (
    <Trace role="status">
      <LoginTraceLine state="done" label={t('account.microsoft.trace.authorized')} />
      {microsoftSteps.slice(0, step).map((action, index) => {
        const status = index + 1 < step ? 'done' : state
        return <LoginTraceLine key={action} state={status} label={t(`account.microsoft.trace.${action}.${status}`)} />
      })}
    </Trace>
  )
}

export function AuthlibTrace({ step, state }: SignInTraceProps): ReactElement | null {
  const { t } = useTranslation()
  if (step < 1) {
    return null
  }
  return (
    <Trace role="status">
      {authlibSteps.slice(0, step).map((action, index) => {
        const status = index + 1 < step ? 'done' : state
        return <LoginTraceLine key={action} state={status} label={t(`account.authlib.trace.${action}.${status}`)} />
      })}
    </Trace>
  )
}

function LoginTraceLine({ state, label }: { state: TraceState, label: string }): ReactElement {
  return (
    <TraceLine status={lineStatus[state]}>
      <TraceIcon>
        <HugeiconsIcon icon={icons[state]} className={state === 'running' ? 'motion-safe:animate-spin' : undefined} />
      </TraceIcon>
      <TraceTitle className="whitespace-normal">{label}</TraceTitle>
    </TraceLine>
  )
}
