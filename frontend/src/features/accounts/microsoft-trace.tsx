import type { ReactElement } from 'react'
import { Loading03Icon, MultiplicationSignCircleIcon, Tick02Icon } from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import { useTranslation } from 'react-i18next'
import { Trace, TraceIcon, TraceLine, TraceTitle } from '@/components/ui/trace'

const steps = [
  'xbox',
  'java',
  'profile',
  'save',
] as const
const lineStatus = { done: undefined, running: 'running', failed: 'error' } as const
const icons = { done: Tick02Icon, running: Loading03Icon, failed: MultiplicationSignCircleIcon }

export function MicrosoftTrace({ step = steps.length, state = 'done' }: {
  step?: number
  state?: keyof typeof icons
}): ReactElement {
  const { t } = useTranslation()
  return (
    <Trace role="status">
      <TraceLine>
        <TraceIcon><HugeiconsIcon icon={Tick02Icon} /></TraceIcon>
        <TraceTitle>{t('account.microsoft.trace.authorized')}</TraceTitle>
      </TraceLine>
      {steps.slice(0, step).map((action, index) => {
        const status = index + 1 < step ? 'done' : state
        return (
          <TraceLine key={action} status={lineStatus[status]}>
            <TraceIcon>
              <HugeiconsIcon
                icon={icons[status]}
                className={status === 'running' ? 'motion-safe:animate-spin' : undefined}
              />
            </TraceIcon>
            <TraceTitle className="whitespace-normal">{t(`account.microsoft.trace.${action}.${status}`)}</TraceTitle>
          </TraceLine>
        )
      })}
    </Trace>
  )
}
