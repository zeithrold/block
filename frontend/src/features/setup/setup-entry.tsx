import type { PropsWithChildren, ReactElement } from 'react'
import type { SetupStatus } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import { Boxes, Settings2, SkipForward, UserRound } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ActionMenuList } from '@/components/action-menu-list'
import { Button } from '@/components/ui/button'
import { WizardMotion } from '@/components/wizard-motion'
import { WizardStep } from '@/components/wizard-step'
import { AccountWizard } from '@/features/accounts/account-wizard'
import { Service } from '../../../bindings/github.com/zeithrold/block/internal/desktop'

export function SetupEntry({ initialSetup, onSkip }: {
  initialSetup: SetupStatus | null
  onSkip: () => Promise<void>
}): ReactElement {
  const [setup, setSetup] = useState(initialSetup)
  const [accounts, setAccounts] = useState<'closed' | 'open' | 'closing'>('closed')
  const [refresh, setRefresh] = useState<'idle' | 'pending' | 'failed'>('idle')
  const locked = accounts !== 'closed'
  const refreshSetup = () => {
    if (refresh === 'pending') {
      return
    }
    setRefresh('pending')
    void Service.Setup().then(async (status) => {
      if (status.skipped) {
        await onSkip()
        return
      }
      setSetup(status)
      setRefresh('idle')
    }).catch(() => { setRefresh('failed') })
  }

  return (
    <div className="relative isolate h-full overflow-hidden">
      <div className="h-full overflow-auto" inert={locked} aria-hidden={locked}>
        {setup === null
          ? <SetupUnavailable refreshing={refresh === 'pending'} onRefresh={refreshSetup} />
          : (
              <SetupMenu
                setup={setup}
                focusTitle={!locked}
                onAccounts={() => {
                  if (!locked) {
                    setAccounts('open')
                  }
                }}
                onSkip={onSkip}
              >
                {refresh === 'failed' ? <SetupReadError onRetry={refreshSetup} /> : null}
              </SetupMenu>
            )}
      </div>
      <WizardMotion
        axis="vertical"
        scene={accounts === 'open' ? 0 : null}
        onExitComplete={() => { setAccounts('closed') }}
      >
        {accounts === 'open'
          ? (
              <AccountWizard onExit={() => {
                setAccounts('closing')
                refreshSetup()
              }}
              />
            )
          : null}
      </WizardMotion>
    </div>
  )
}

function SetupUnavailable({ refreshing, onRefresh }: { refreshing: boolean, onRefresh: () => void }): ReactElement {
  const { t } = useTranslation()
  if (refreshing) {
    return <SetupPending />
  }
  return <WizardStep title={t('setup.title')}><SetupReadError onRetry={onRefresh} /></WizardStep>
}

function SetupReadError({ onRetry }: { onRetry: () => void }): ReactElement {
  const { t } = useTranslation()
  return (
    <>
      <p role="alert" className="text-sm text-destructive">{t('setup.readError')}</p>
      <Button type="button" onClick={onRetry}>{t('common.retry')}</Button>
    </>
  )
}

export function SetupPending(): ReactElement {
  const { t } = useTranslation()
  return (
    <WizardStep title={t('setup.title')}>
      <p role="status" className="text-sm text-muted-foreground">{t('setup.loading')}</p>
    </WizardStep>
  )
}

function SetupMenu({ setup, focusTitle, onAccounts, onSkip, children }: PropsWithChildren<{
  setup: SetupStatus
  focusTitle: boolean
  onAccounts: () => void
  onSkip: () => Promise<void>
}>): ReactElement {
  const { t } = useTranslation()
  const [skipping, setSkipping] = useState(false)
  const [skipError, setSkipError] = useState(false)
  const skip = () => {
    setSkipping(true)
    setSkipError(false)
    void Service.SkipSetup().then(onSkip).catch(() => {
      setSkipError(true)
      setSkipping(false)
    })
  }
  const accountDescription = setup.account === ''
    ? t(setup.accountError ? 'setup.accountError' : 'setup.accountDescription')
    : t('setup.accountReady', { name: setup.account })
  let gameDescription = t('setup.gameMissing')
  if (setup.gameReady) {
    gameDescription = t('setup.gameReady')
  }
  if (setup.gameError) {
    gameDescription = t('setup.gameError')
  }
  const rows = [
    {
      id: 'account',
      title: t('setup.account'),
      description: accountDescription,
      icon: <UserRound />,
      completed: setup.account !== '',
      onSelect: onAccounts,
      disabled: skipping,
    },
    { id: 'game', title: t('setup.game'), description: gameDescription, icon: <Boxes />, completed: setup.gameReady },
    {
      id: 'skip',
      title: t(skipping ? 'common.working' : 'setup.skip'),
      icon: <SkipForward />,
      onSelect: skip,
      disabled: skipping,
    },
  ]
  return (
    <WizardStep title={t('setup.title')} icon={<Settings2 />} focusTitle={focusTitle}>
      <ActionMenuList rows={rows} />
      {skipError ? <p role="alert" className="text-sm text-destructive">{t('setup.skipError')}</p> : null}
      {children}
    </WizardStep>
  )
}
