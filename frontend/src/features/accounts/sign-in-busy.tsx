import type { ReactElement } from 'react'
import { CirclePause, LoaderCircle } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Trace, TraceIcon, TraceLine, TraceTitle } from '@/components/ui/trace'

export function SignInStatusLine({ label, status = 'running' }: {
  label: string
  status?: 'running' | 'pending'
}): ReactElement {
  return (
    <Trace role="status">
      <TraceLine status={status}>
        <TraceIcon>
          {status === 'running' ? <LoaderCircle className="motion-safe:animate-spin" /> : <CirclePause />}
        </TraceIcon>
        <TraceTitle className="whitespace-normal">{label}</TraceTitle>
      </TraceLine>
    </Trace>
  )
}

const progress = {
  microsoft: { prepare: 'account.microsoft.preparing', verify: 'account.microsoft.verifying' },
  authlib: { prepare: 'account.authlib.discovering', verify: 'account.authlib.verifying' },
  offline: { prepare: 'account.saving', verify: 'account.saving' },
} as const

export function SignInBusy({ provider, state, verifying }: {
  provider: keyof typeof progress
  state: string | undefined
  verifying: boolean
}): ReactElement {
  const { t } = useTranslation()
  const message = progress[provider]
  let key: typeof message.prepare | typeof message.verify | 'account.saving' | 'account.cancelling'
    = verifying ? message.verify : message.prepare
  if (state === 'committing') {
    key = 'account.saving'
  }
  if (state === 'cancelling') {
    key = 'account.cancelling'
  }
  return provider === 'microsoft'
    ? <SignInStatusLine label={t(key)} />
    : <p role="status" className="text-sm text-muted-foreground">{t(key)}</p>
}
