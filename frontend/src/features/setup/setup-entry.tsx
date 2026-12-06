import type { ReactElement } from 'react'
import type { SetupStatus } from '../../../bindings/github.com/zeithrold/block/internal/desktop'
import { Boxes, Settings2, SkipForward, UserRound } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ActionMenuList } from '@/components/action-menu-list'
import { Button } from '@/components/ui/button'
import { WizardStep } from '@/components/wizard-step'
import { AccountWizard } from '@/features/accounts/account-wizard'
import { Service } from '../../../bindings/github.com/zeithrold/block/internal/desktop'

type SetupState = SetupStatus | 'loading' | 'failed' | 'skipped'

export function SetupEntry(): ReactElement {
  const { t } = useTranslation()
  const [setup, setSetup] = useState<SetupState>('loading')
  const [showAccounts, setShowAccounts] = useState(false)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    if (showAccounts) {
      return
    }
    let current = true
    void Service.Setup().then((status) => {
      if (current) {
        setSetup(status)
      }
    }, () => {
      if (current) {
        setSetup('failed')
      }
    })
    return () => {
      current = false
    }
  }, [attempt, showAccounts])

  if (showAccounts) {
    return (
      <AccountWizard onExit={() => {
        setSetup('loading')
        setShowAccounts(false)
      }}
      />
    )
  }
  if (setup === 'skipped' || (typeof setup === 'object' && setup.skipped)) {
    return <WizardStep title={t('home.title')} focusTitle />
  }
  if (typeof setup !== 'object') {
    return (
      <SetupLoading
        failed={setup === 'failed'}
        onRetry={() => {
          setSetup('loading')
          setAttempt(value => value + 1)
        }}
      />
    )
  }
  return (
    <SetupMenu
      setup={setup}
      onAccounts={() => { setShowAccounts(true) }}
      onSkip={() => { setSetup('skipped') }}
    />
  )
}

function SetupLoading({ failed, onRetry }: { failed: boolean, onRetry: () => void }): ReactElement {
  const { t } = useTranslation()
  return (
    <WizardStep title={t('setup.title')}>
      {failed
        ? (
            <>
              <p role="alert" className="text-sm text-destructive">{t('setup.readError')}</p>
              <Button type="button" onClick={onRetry}>{t('common.retry')}</Button>
            </>
          )
        : <p role="status" className="text-sm text-muted-foreground">{t('setup.loading')}</p>}
    </WizardStep>
  )
}

function SetupMenu({ setup, onAccounts, onSkip }: {
  setup: SetupStatus
  onAccounts: () => void
  onSkip: () => void
}): ReactElement {
  const { t } = useTranslation()
  const [skipping, setSkipping] = useState(false)
  const [skipError, setSkipError] = useState(false)
  const skip = () => {
    setSkipping(true)
    setSkipError(false)
    void Service.SkipSetup().then(onSkip, () => {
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
    <WizardStep title={t('setup.title')} icon={<Settings2 />} focusTitle>
      <ActionMenuList rows={rows} />
      {skipError ? <p role="alert" className="text-sm text-destructive">{t('setup.skipError')}</p> : null}
    </WizardStep>
  )
}
