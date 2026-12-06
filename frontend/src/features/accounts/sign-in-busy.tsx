import type { ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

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
  let key = verifying ? message.verify : message.prepare
  if (state === 'committing') {
    key = 'account.saving'
  }
  if (state === 'cancelling') {
    return <p role="status" className="text-sm text-muted-foreground">{t('account.cancelling')}</p>
  }
  return <p role="status" className="text-sm text-muted-foreground">{t(key)}</p>
}
